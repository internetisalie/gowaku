//go:build gpu

package x11

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"slices"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/platform"
)

// readerOf returns the ClipboardReader of a window of a new Platform.
func readerOf(t *testing.T, mime string, limit int) func() ([]byte, error) {
	t.Helper()
	p := newTestPlatform(t)
	w, err := p.CreateWindow(platform.WindowOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return w.(*Window).ClipboardReader(mime, limit)
}

// The reading platform runs no event loop in these tests: the read has a
// connection of its own, so it does not wait for the UI goroutine.
func TestClipboardReader_AnINCRImageCrossesWithoutTheUIGoroutine(t *testing.T) {
	in := platform.ClipboardContent{Text: "x", Image: noise()}
	owned(t, in)
	data, err := readerOf(t, "image/png", 8<<20)()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) <= incrThreshold {
		t.Fatalf("the image is %d bytes, the test needs INCR", len(data))
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	nrgba, ok := img.(*image.NRGBA)
	if !ok || !slices.Equal(nrgba.Pix, in.Image.Pix) {
		t.Error("the image must cross whole")
	}
}

func TestClipboardReader_AnImageOverTheLimitFailsAndKeepsNothing(t *testing.T) {
	owned(t, platform.ClipboardContent{Image: noise()})
	data, err := readerOf(t, "image/png", 100<<10)()
	if !errors.Is(err, platform.ErrClipboardTooLarge) || data != nil {
		t.Errorf("got %d bytes and %v, want ErrClipboardTooLarge", len(data), err)
	}
}

func TestClipboardReader_ATypeTheOwnerDoesNotOfferIsEmpty(t *testing.T) {
	owned(t, platform.ClipboardContent{Text: "only text"})
	data, err := readerOf(t, "image/png", 8<<20)()
	if !errors.Is(err, platform.ErrClipboardEmpty) || data != nil {
		t.Errorf("got %d bytes and %v, want ErrClipboardEmpty", len(data), err)
	}
}

func TestClipboardReader_SmallDataComesWhole(t *testing.T) {
	owned(t, platform.ClipboardContent{Text: "和文"})
	data, err := readerOf(t, "text/plain;charset=utf-8", 100)()
	if err != nil || string(data) != "和文" {
		t.Errorf("got %q and %v", data, err)
	}
}

// Our own selection is answered by the UI goroutine, so the read, which asks
// as another client, completes only while the loop of the window runs.
func TestClipboardReader_OurOwnSelectionIsServedByTheLoop(t *testing.T) {
	p := newTestPlatform(t)
	w, err := p.CreateWindow(platform.WindowOptions{})
	if err != nil {
		t.Fatal(err)
	}
	in := platform.ClipboardContent{Image: noise()}
	w.WriteClipboard(in)
	read := w.(*Window).ClipboardReader("image/png", 8<<20)
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		d, err := read()
		done <- result{d, err}
	}()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case r := <-done:
			if r.err != nil {
				t.Fatal(r.err)
			}
			img, err := png.Decode(bytes.NewReader(r.data))
			if err != nil {
				t.Fatal(err)
			}
			if nrgba, ok := img.(*image.NRGBA); !ok || !slices.Equal(nrgba.Pix, in.Image.Pix) {
				t.Error("the image must cross whole")
			}
			return
		case <-deadline:
			t.Fatal("the read did not end")
		default:
			p.WaitEvent(5 * time.Millisecond)
		}
	}
}

func TestClipboardReader_SmallDataOverTheLimitFails(t *testing.T) {
	owned(t, platform.ClipboardContent{Text: "和文和文和文"})
	data, err := readerOf(t, "text/plain;charset=utf-8", 5)()
	if !errors.Is(err, platform.ErrClipboardTooLarge) || data != nil {
		t.Errorf("got %q and %v, want ErrClipboardTooLarge", data, err)
	}
}
