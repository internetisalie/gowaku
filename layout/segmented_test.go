package layout

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/paint"
)

type segmentTestLabel struct {
	core.RenderBase
	width float32
}

func (l *segmentTestLabel) Layout(c Constraints) geom.Size {
	return c.Constrain(geom.Size{W: l.width, H: 12})
}

func (*segmentTestLabel) Paint(*paint.Canvas, geom.Offset) {}

func TestRenderSegmented_SharesWidthWithoutShrinkingLabels(t *testing.T) {
	for _, tc := range []struct {
		name        string
		minW, maxW  float32
		track, step float32
	}{
		{name: "natural", maxW: geom.Inf, track: 202, step: 66},
		{name: "stretched", minW: 244, maxW: 244, track: 244, step: 80},
		{name: "narrow", maxW: 148, track: 148, step: 48},
		{name: "below label minimum", maxW: 100, track: 100, step: 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &RenderSegmented{}
			widths := []float32{30, 42, 24}
			for _, width := range widths {
				r.children = append(r.children, &segmentTestLabel{width: width})
			}
			size := core.LayoutChild(r, Constraints{MinW: tc.minW, MaxW: tc.maxW, MaxH: geom.Inf})
			if size.W != tc.track {
				t.Fatalf("track width = %v, want %v", size.W, tc.track)
			}
			picked := -1
			r.OnSelect = func(i int) { picked = i }
			for i, child := range r.children {
				if child.Size().W != widths[i] {
					t.Errorf("label %d width = %v, want %v", i, child.Size().W, widths[i])
				}
				center := float32(2) + (float32(i)+0.5)*tc.step
				if got := child.Offset().X + child.Size().W/2; got != center {
					t.Errorf("label %d centered at %v, want %v", i, got, center)
				}
				if center < size.W {
					r.HandlePointer(&core.PointerEvent{Kind: core.PointerDown, Button: input.ButtonPrimary, Pos: geom.Offset{X: center}})
					if picked != i {
						t.Errorf("press at %v picked %d, want %d", center, picked, i)
					}
				}
			}
		})
	}
}

// The underline look lets the segments fill the height a parent gives, with
// their labels centered inside.
func TestRenderSegmented_UnderlineFillsHeight(t *testing.T) {
	r := &RenderSegmented{Underline: true}
	label := &segmentTestLabel{width: 30}
	r.children = []core.RenderObject{label}
	size := core.LayoutChild(r, Constraints{MinW: 100, MaxW: 100, MinH: 80, MaxH: 80})
	if size != (geom.Size{W: 100, H: 80}) {
		t.Fatalf("size = %+v, want 100 by 80", size)
	}
	if got := label.Size(); got != (geom.Size{W: 30, H: 80}) {
		t.Errorf("label size = %+v, want 30 by 80", got)
	}
	wantX := float32(segmentInset) + (96-30)/2
	if got := label.Offset(); got != (geom.Offset{X: wantX}) {
		t.Errorf("label offset = %+v, want x %v and y 0", got, wantX)
	}
}
