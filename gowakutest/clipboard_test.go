package gowakutest_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/field"
)

// notes is a field labeled Notes that keeps its text in *value.
type notes struct {
	gowaku.StatefulBase
	value *string
}

type notesState struct{ gowaku.StateBase }

func (notes) CreateState() gowaku.State { return &notesState{} }

func (s *notesState) Build(gowaku.BuildContext) gowaku.Widget {
	w := s.Widget().(notes)
	return basic.Column{Children: []gowaku.Widget{field.Input{
		Label: "Notes", Value: *w.value,
		OnChange: func(v string) { s.SetState(func() { *w.value = v }) },
	}}}
}

func TestClipboard_CopyAndPasteOfAField(t *testing.T) {
	value := "hello"
	tt := gowakutest.New(t, notes{value: &value}, goFonts)
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("a new Tester's clipboard holds %q, want nothing", got)
	}
	tt.Tap("Notes")
	tt.Key(input.KeyA, input.ModControl)
	tt.Key(input.KeyC, input.ModControl)
	if got := tt.Clipboard(); got != "hello" {
		t.Errorf("the clipboard holds %q after a copy, want %q", got, "hello")
	}

	tt.SetClipboard("pasted")
	tt.Key(input.KeyA, input.ModControl)
	tt.Key(input.KeyV, input.ModControl)
	if value != "pasted" {
		t.Errorf("the field holds %q after a paste, want %q", value, "pasted")
	}
}

// copier writes rich content with gowaku.WriteClipboard on a press, and reads
// it back with gowaku.ReadClipboard on another.
type copier struct {
	gowaku.StatelessBase
	read *gowaku.ClipboardContent
}

func (c copier) Build(ctx gowaku.BuildContext) gowaku.Widget {
	return basic.VStack(
		control.Button{Label: "Copy", OnPress: func() {
			gowaku.WriteClipboard(ctx, gowaku.ClipboardContent{Text: "gowaku", HTML: "<b>gowaku</b>", Files: []string{"/tmp/a.txt"}})
		}},
		control.Button{Label: "Paste", OnPress: func() {
			if gowaku.ClipboardHas(ctx)&gowaku.ClipboardFiles != 0 {
				*c.read = gowaku.ReadClipboard(ctx, gowaku.ClipboardText|gowaku.ClipboardFiles)
			}
		}},
	)
}

func TestClipboard_WriteClipboardReachesTheTester(t *testing.T) {
	var read gowaku.ClipboardContent
	tt := gowakutest.New(t, copier{read: &read}, goFonts)
	tt.Tap("Copy")
	if got := tt.ClipboardContent(); got.Text != "gowaku" || got.HTML != "<b>gowaku</b>" || !slices.Equal(got.Files, []string{"/tmp/a.txt"}) {
		t.Errorf("the clipboard holds %+v", got)
	}
	if got := tt.Clipboard(); got != "gowaku" {
		t.Errorf("Clipboard is %q, want the text of the copy", got)
	}

	tt.SetClipboardContent(gowaku.ClipboardContent{Text: "list", HTML: "<i>no</i>", Files: []string{"/tmp/b.txt"}})
	tt.Tap("Paste")
	if read.Text != "list" || read.HTML != "" || !slices.Equal(read.Files, []string{"/tmp/b.txt"}) {
		t.Errorf("ReadClipboard of text and files got %+v", read)
	}

	tt.SetClipboard("plain")
	if got := tt.ClipboardContent(); got.HTML != "" || got.Files != nil {
		t.Errorf("SetClipboard must replace every kind, got %+v", got)
	}
}

// bytesReader reads the clipboard as bytes on a press, and keeps what the
// callback was given.
type bytesReader struct {
	gowaku.StatelessBase
	mime  string
	limit int
	got   *[]byte
	err   *error
	calls *int
	// early is how many times the callback had run when ReadClipboardBytes returned.
	early *int
}

func (b bytesReader) Build(ctx gowaku.BuildContext) gowaku.Widget {
	return control.Button{Label: "Read", OnPress: func() {
		gowaku.ReadClipboardBytes(ctx, b.mime, b.limit, func(data []byte, err error) {
			*b.got, *b.err = data, err
			*b.calls++
		})
		*b.early = *b.calls
	}}
}

// readBytes presses Read and pumps frames until the callback ran.
func readBytes(t *testing.T, mime string, limit int, set func(tt *gowakutest.Tester)) ([]byte, int, error) {
	t.Helper()
	var got []byte
	var err error
	var calls, early int
	tt := gowakutest.New(t, bytesReader{mime: mime, limit: limit, got: &got, err: &err, calls: &calls, early: &early}, goFonts)
	set(tt)
	tt.Tap("Read")
	if early != 0 {
		t.Fatal("the callback ran inside ReadClipboardBytes, not later on the UI goroutine")
	}
	for i := 0; i < 500 && calls == 0; i++ {
		time.Sleep(2 * time.Millisecond)
		tt.Pump()
	}
	return got, calls, err
}

func TestClipboard_ReadBytesAnswersOnTheUIGoroutineWithTheBytes(t *testing.T) {
	got, calls, err := readBytes(t, "text/plain;charset=utf-8", 100, func(tt *gowakutest.Tester) { tt.SetClipboard("hello") })
	if calls != 1 || err != nil || string(got) != "hello" {
		t.Errorf("got %q, %v after %d calls, want hello, nil, 1", got, err, calls)
	}
}

func TestClipboard_ReadBytesOverTheLimitFailsAndKeepsNothing(t *testing.T) {
	got, calls, err := readBytes(t, "text/plain;charset=utf-8", 3, func(tt *gowakutest.Tester) { tt.SetClipboard("hello") })
	if calls != 1 || !errors.Is(err, gowaku.ErrClipboardTooLarge) || got != nil {
		t.Errorf("got %q, %v after %d calls, want nothing and ErrClipboardTooLarge", got, err, calls)
	}
}

func TestClipboard_ReadBytesOfATypeThatIsNotThereIsEmpty(t *testing.T) {
	_, calls, err := readBytes(t, "image/png", 100, func(tt *gowakutest.Tester) { tt.SetClipboard("hello") })
	if calls != 1 || !errors.Is(err, gowaku.ErrClipboardEmpty) {
		t.Errorf("got %v after %d calls, want ErrClipboardEmpty", err, calls)
	}
}
