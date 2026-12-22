//go:build gpu

package wayland

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"slices"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/bankai-tensei/gowaku/platform"
)

// ownedBy runs a second Platform, another client of the compositor, that puts
// c on the clipboard and serves it on its own goroutine until the test ends.
// Like the tests above, it needs a compositor that gives new windows the
// keyboard.
func ownedBy(t *testing.T, c platform.ClipboardContent) {
	t.Helper()
	ready := make(chan bool, 1)
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		owner, err := New()
		if err != nil {
			ready <- false
			return
		}
		defer owner.Destroy()
		w, err := owner.CreateWindow(platform.WindowOptions{})
		if err != nil {
			ready <- false
			return
		}
		defer mapOwned(t, w)()
		if !drain(owner, func(ev *platform.Event) bool { return ev.Kind == platform.EventFocus }) {
			ready <- false
			return
		}
		w.WriteClipboard(c)
		owner.WaitEvent(50 * time.Millisecond)
		ready <- true
		for {
			select {
			case <-done:
				return
			default:
				owner.WaitEvent(5 * time.Millisecond)
			}
		}
	}()
	if !<-ready {
		close(done)
		<-finished
		t.Skip("no compositor, or it gives no keyboard focus (a headless one needs a keyboard)")
	}
	t.Cleanup(func() {
		close(done)
		<-finished
	})
}

// readerFor returns the ClipboardReader of a focused window of a new Platform.
func readerFor(t *testing.T, mime string, limit int) func() ([]byte, error) {
	t.Helper()
	p := newTestPlatform(t)
	w, err := p.CreateWindow(platform.WindowOptions{})
	if err != nil {
		t.Fatal(err)
	}
	mapWindow(t, w)
	drain(p, func(ev *platform.Event) bool { return ev.Kind == platform.EventFocus })
	return w.(*Window).ClipboardReader(mime, limit)
}

func wayNoise() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 400, 300))
	for i := range img.Pix {
		img.Pix[i] = byte(i * 7919 >> 3)
	}
	return img
}

// The reading platform runs no event loop after the reader is made: the data
// comes through a pipe, which the owner fills.
func TestClipboardReader_AnImageComesWholeThroughThePipe(t *testing.T) {
	in := platform.ClipboardContent{Text: "x", Image: wayNoise()}
	ownedBy(t, in)
	data, err := readerFor(t, "image/png", 8<<20)()
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if nrgba, ok := img.(*image.NRGBA); !ok || !slices.Equal(nrgba.Pix, in.Image.Pix) {
		t.Error("the image must cross whole")
	}
}

func TestClipboardReader_AnImageOverTheLimitFailsAndKeepsNothing(t *testing.T) {
	ownedBy(t, platform.ClipboardContent{Image: wayNoise()})
	data, err := readerFor(t, "image/png", 1000)()
	if !errors.Is(err, platform.ErrClipboardTooLarge) || data != nil {
		t.Errorf("got %d bytes and %v, want ErrClipboardTooLarge", len(data), err)
	}
}

func TestClipboardReader_ATypeTheOwnerDoesNotOfferIsEmpty(t *testing.T) {
	ownedBy(t, platform.ClipboardContent{Text: "only text"})
	data, err := readerFor(t, "image/png", 8<<20)()
	if !errors.Is(err, platform.ErrClipboardEmpty) || data != nil {
		t.Errorf("got %d bytes and %v, want ErrClipboardEmpty", len(data), err)
	}
}

func TestClipboardReader_OurOwnSelectionIsReturnedAsItIs(t *testing.T) {
	p := newTestPlatform(t)
	w, err := p.CreateWindow(platform.WindowOptions{})
	if err != nil {
		t.Fatal(err)
	}
	mapWindow(t, w)
	drain(p, func(ev *platform.Event) bool { return ev.Kind == platform.EventFocus })
	w.WriteClipboard(platform.ClipboardContent{Text: "和文"})
	data, err := w.(*Window).ClipboardReader("text/plain;charset=utf-8", 100)()
	if err != nil || string(data) != "和文" {
		t.Errorf("got %q and %v", data, err)
	}
}

// mapOwned maps w as mapWindow does, and returns what frees its buffer, for the
// goroutine of an owner that ends before the test does.
func mapOwned(t *testing.T, w platform.Window) (release func()) {
	t.Helper()
	ww := w.(*Window)
	c := ww.p.c
	width, height := w.PhysicalSize()
	size := width * height * 4
	fd, err := unix.MemfdCreate("gowaku-test", unix.MFD_CLOEXEC)
	if err != nil {
		t.Error(err)
		return func() {}
	}
	defer unix.Close(fd)
	if err := unix.Ftruncate(fd, int64(size)); err != nil {
		t.Error(err)
		return func() {}
	}
	pool := ww.p.shm.createPool(c, int32(fd), int32(size))
	buffer := pool.createBuffer(c, 0, int32(width), int32(height), int32(width*4), wlShmFormatXrgb8888)
	pool.destroy(c)
	ww.surface.attach(c, buffer, 0, 0)
	ww.surface.commit(c)
	return func() { c.destroy(proxy(buffer)) }
}
