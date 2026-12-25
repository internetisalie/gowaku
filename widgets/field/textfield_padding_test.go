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
func (h *fieldHarness) expectClip(what string, want geom.Rect, selection bool) {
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
	if glyphs == 0 || bars == 0 || (grounds > 0) != selection {
		h.t.Errorf("%s: painted %d runs, %d carets, %d selections", what, glyphs, bars, grounds)
	}
}

func TestTextField_PaddingCutsASingleLine(t *testing.T) {
	const w = 400
	long := strings.Repeat("a long path/", 20)
	pad := geom.Insets{Left: 33, Top: 4, Right: 74, Bottom: 4}
	for _, tt := range []struct {
		name                string
		f                   Input
		left, across, right float32
	}{
		{"padding", Input{Padding: pad}, 33, 2, 74},
		{"obscured", Input{Padding: pad, Obscure: true}, 33, 2, 74},
		{"no padding", Input{}, 2, 2, 2},
		{"bare", Input{Bare: true, Padding: pad}, 0, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.f.Value = long
			h := newField(t, tt.f)
			sz := h.field().Size()
			if sz.W != w {
				t.Fatalf("the field is %v", sz)
			}
			want := geom.Rect{X: tt.left, Y: tt.across, W: w - tt.left - tt.right, H: sz.H - 2*tt.across}
			h.Key(input.KeyHome, 0)
			h.expectClip("caret at the start", want, false)
			h.Key(input.KeyEnd, 0)
			h.expectClip("caret at the end", want, false)
			h.Key(input.KeyA, input.ModControl)
			h.expectClip("all selected", want, true)
		})
	}
}

func TestTextField_PaddingInsideTheBorderIsCutAtTheBorder(t *testing.T) {
	h := newField(t, Input{Value: "text", Padding: geom.Insets{Top: 4, Right: 74, Bottom: 4}})
	sz := h.field().Size()
	if got, want := h.field().clip(), (geom.Rect{X: 2, Y: 2, W: sz.W - 76, H: sz.H - 4}); got != want {
		t.Errorf("cut at %v, want %v", got, want)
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
