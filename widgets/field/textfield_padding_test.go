package field

import (
	"strings"
	"testing"

	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/text"
	"github.com/bankai-tensei/gowaku/widgets/internal/kit"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

// expectClip checks that the text, the selection and the caret of the field are
// cut at want, and that the caret is whole.
func (h *fieldHarness) expectClip(what string, want geom.Rect, caret, selection bool) {
	h.t.Helper()
	var glyphs, bars, grounds int
	look := h.field().look
	ops := wtest.Ops(h.tree, h.size)
	for i := range ops {
		op := &ops[i]
		switch {
		case op.Kind == paint.OpGlyphs:
			glyphs++
		case op.Kind == paint.OpRRect && op.Color == look.caret && (op.RRect.Rect.W == kit.CaretWidth || op.RRect.Rect.H == kit.CaretWidth):
			bars++
			if in := op.RRect.Rect.Intersect(want); !wtest.NearRect(in, op.RRect.Rect) {
				h.t.Errorf("%s: the caret %v is cut by %v", what, op.RRect.Rect, want)
			}
		case op.Kind == paint.OpRRect && op.Color == look.selection:
			grounds++
		default:
			continue
		}
		if !op.Clipped || op.Clip != want {
			h.t.Errorf("%s: %v is cut at %v, want %v", what, op.Kind, op.Clip, want)
		}
	}
	if glyphs == 0 || (bars > 0) != caret || (grounds > 0) != selection {
		h.t.Errorf("%s: painted %d runs, %d carets, %d selections", what, glyphs, bars, grounds)
	}
}

func TestTextField_PaddingCutsASingleLine(t *testing.T) {
	const w, height = 400, fieldHeight
	long := strings.Repeat("a long path/", 20)
	pad := geom.Insets{Left: 33, Top: 4, Right: 74, Bottom: 4}
	inside := geom.Rect{X: 2, Y: 2, W: w - 4, H: height - 4}
	for _, tt := range []struct {
		name string
		f    Input
		want geom.Rect
	}{
		{"padding", Input{Padding: pad}, geom.Rect{X: 33, Y: 2, W: w - 33 - 74, H: height - 4}},
		{"obscured", Input{Padding: pad, Obscure: true}, geom.Rect{X: 33, Y: 2, W: w - 33 - 74, H: height - 4}},
		{"padding inside the border", Input{Padding: geom.Insets{Top: 4, Right: 74, Bottom: 4}}, geom.Rect{X: 2, Y: 2, W: w - 2 - 74, H: height - 4}},
		{"no padding", Input{}, inside},
		{"bare", Input{Bare: true, Padding: pad}, geom.Rect{W: w, H: height}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.f.Value = long
			h := newField(t, tt.f)
			if got := h.field().Size(); got.W != w {
				t.Fatalf("the field is %v", got)
			}
			// A frame places the field in the middle of the window.
			at := h.field()
			tt.want = tt.want.Translate(geom.Offset{Y: (h.size.H - at.Size().H) / 2})
			if tt.f.Bare {
				tt.want.H = at.Size().H
			}
			h.Key(input.KeyHome, 0)
			h.expectClip("caret at the start", tt.want, true, false)
			h.Key(input.KeyEnd, 0)
			h.expectClip("caret at the end", tt.want, true, false)
			h.Key(input.KeyA, input.ModControl)
			h.expectClip("all selected", tt.want, true, true)
		})
	}
}

func TestTextField_PaddingCutsAVerticalLineAtItsEnds(t *testing.T) {
	h := newField(t, Input{Value: strings.Repeat("縦書き", 40), Padding: geom.Insets{Left: 6, Top: 20, Right: 6, Bottom: 50}, Style: text.Style{Orientation: text.Vertical}})
	sz := h.field().Size()
	if got, want := h.field().clip(), (geom.Rect{X: 2, Y: 20, W: sz.W - 4, H: sz.H - 70}); got != want {
		t.Errorf("cut at %v, want %v", got, want)
	}
}

func TestTextField_PaddingOfSeveralLinesIsNotCut(t *testing.T) {
	h := newField(t, Input{Value: "one\ntwo", Multiline: true, Padding: geom.All(12)})
	sz := h.field().Size()
	if got, want := h.field().clip(), (geom.Rect{X: 2, Y: 2, W: sz.W - 4, H: sz.H - 4}); got != want {
		t.Errorf("cut at %v, want %v", got, want)
	}
}
