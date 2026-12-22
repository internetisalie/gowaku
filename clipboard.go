package gowaku

import (
	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/platform"
)

// The clipboard beyond the text that field.Input copies and pastes. See
// docs/ADR/0049-clipboard.md.
type (
	// ClipboardContent is what the clipboard holds: text, an HTML fragment,
	// an image and a list of files, each there or not.
	ClipboardContent = core.ClipboardContent
	// ClipboardKinds is a set of the kinds of clipboard data.
	ClipboardKinds = core.ClipboardKinds
)

// The kinds of clipboard data.
const (
	ClipboardText  = core.ClipboardText
	ClipboardHTML  = core.ClipboardHTML
	ClipboardImage = core.ClipboardImage
	// ClipboardFiles is a list of files, as a file manager copies them.
	ClipboardFiles = core.ClipboardFiles
)

// The content crosses to the platform by conversion, so that a field added to
// one struct and not the other fails to build; the kinds share their bits,
// which TestClipboardKinds_MatchThePlatform checks.

// ClipboardHas reports what kinds the clipboard holds, without reading them:
// whether a Paste can be enabled. It must be called on the UI goroutine, outside
// a Build.
//
// The clipboard functions go through the core.Host of the tree of ctx, the
// one that RenderBase.Host and BuildContext.Host return, as the copy and paste
// of field.Input do. In a window of Run that is the clipboard of the OS; a
// host that implements platform.Clipboard, as that of a gowakutest.Tester,
// takes every kind, and any other host only the text.
func ClipboardHas(ctx BuildContext) ClipboardKinds {
	h := ctx.Host()
	if c, ok := h.(platform.Clipboard); ok {
		return ClipboardKinds(c.ClipboardKinds())
	}
	if h.ClipboardText() != "" {
		return ClipboardText
	}
	return 0
}

// ReadClipboard reads the kinds asked for, of those that the clipboard holds.
// Another program owns the data, so this waits for it, up to a fraction of a
// second on Linux. It must be called on the UI goroutine, outside a Build.
//
//	c := gowaku.ReadClipboard(ctx, gowaku.ClipboardImage|gowaku.ClipboardFiles)
//	if c.Image != nil { ... }
func ReadClipboard(ctx BuildContext, kinds ClipboardKinds) ClipboardContent {
	h := ctx.Host()
	if c, ok := h.(platform.Clipboard); ok {
		return ClipboardContent(c.ReadClipboard(platform.ClipboardKinds(kinds)))
	}
	if kinds&ClipboardText != 0 {
		return ClipboardContent{Text: h.ClipboardText()}
	}
	return ClipboardContent{}
}

// WriteClipboard replaces the clipboard with every kind that c holds, so that
// each program takes the form it understands: an image goes as PNG and as a
// bitmap, files as a list that Explorer, Nautilus and Dolphin paste. It must be
// called on the UI goroutine, outside a Build.
func WriteClipboard(ctx BuildContext, c ClipboardContent) {
	h := ctx.Host()
	if clip, ok := h.(platform.Clipboard); ok {
		clip.WriteClipboard(platform.ClipboardContent(c))
		return
	}
	h.SetClipboardText(c.Text)
}

// The ways ReadClipboardBytes fails, for errors.Is.
var (
	// ErrClipboardEmpty: the clipboard holds no data of the type, or its owner
	// refused to hand it over.
	ErrClipboardEmpty = platform.ErrClipboardEmpty
	// ErrClipboardTooLarge: the data is larger than the limit. Nothing past
	// the limit is kept.
	ErrClipboardTooLarge = platform.ErrClipboardTooLarge
	// ErrClipboardTimeout: the owner stopped answering.
	ErrClipboardTimeout = platform.ErrClipboardTimeout
	// ErrClipboardUnavailable: this window has no way to read the clipboard.
	ErrClipboardUnavailable = platform.ErrClipboardUnavailable
)

// ReadClipboardBytes reads the data of one type of the clipboard, as the bytes
// that its owner hands over, and calls done with them on the UI goroutine. The
// UI goroutine is not held while the owner answers, so a slow owner or a large
// image does not freeze the window. At most limit bytes are kept: more ends
// the read with ErrClipboardTooLarge. A type that is not there gives
// ErrClipboardEmpty. mime is a MIME type such as "image/png"; for text,
// "text/plain;charset=utf-8". It must be called on the UI goroutine, outside a
// Build, and done runs after it returns, never inside it.
//
// On Wayland and X11 the wait is off the UI goroutine: Wayland reads a pipe
// and X11 asks the owner over a connection of its own, as xclip does, and an
// owner that stops answering for two seconds ends the read with
// ErrClipboardTimeout. On macOS and Windows the system hands the data over
// synchronously, so it is read before this returns, with no limit on the wait;
// done still runs after the return, with the data. A host that does not
// implement the read, as a window of another toolkit, gives
// ErrClipboardUnavailable.
//
//	gowaku.ReadClipboardBytes(ctx, "image/png", 8<<20, func(data []byte, err error) { ... })
func ReadClipboardBytes(ctx BuildContext, mime string, limit int, done func(data []byte, err error)) {
	var read func() ([]byte, error)
	if c, ok := ctx.Host().(platform.ClipboardBytes); ok {
		read = c.ClipboardReader(mime, limit)
	} else {
		read = func() ([]byte, error) { return nil, ErrClipboardUnavailable }
	}
	post := Post
	if h, ok := ctx.Host().(interface{ PostUI(func()) }); ok {
		// A test host runs it at the next frame, which Post does not outside Run.
		post = h.PostUI
	}
	go func() {
		data, err := read()
		post(func() { done(data, err) })
	}()
}
