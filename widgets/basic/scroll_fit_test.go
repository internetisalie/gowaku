package basic

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/internal/testutil"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

func TestScrollFit_IsAsLongAsItsChildUpToTheRoom(t *testing.T) {
	size := geom.Size{W: 200, H: 300}
	for _, tc := range []struct {
		name string
		w    Scroll
		want geom.Size
	}{
		{"vertical, short", Scroll{Fit: true, Child: tallChild(100)}, geom.Size{W: 200, H: 100}},
		{"vertical, tall", Scroll{Fit: true, Child: tallChild(1000)}, geom.Size{W: 200, H: 300}},
		{"vertical, short, without Fit", Scroll{Child: tallChild(100)}, size},
		{"horizontal, short", Scroll{Fit: true, Horizontal: true, Child: wideChild(120)}, geom.Size{W: 120, H: 300}},
		{"horizontal, wide", Scroll{Fit: true, Horizontal: true, Child: wideChild(1000)}, geom.Size{W: 200, H: 300}},
		{"reversed, short", Scroll{Fit: true, Reverse: true, Child: tallChild(100)}, geom.Size{W: 200, H: 100}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := wtest.TextTree(t, Align{Alignment: layout.AlignTopLeft, Child: tc.w})
			testutil.RenderTree(tree, size)
			v := viewportOf(t, tree)
			if got := v.Size(); got != tc.want {
				t.Errorf("the view is %v, want %v", got, tc.want)
			}
			if tc.w.Reverse && childAt(v) != 0 {
				t.Errorf("the child starts at %v, want 0", childAt(v))
			}
		})
	}
}

func TestScrollFit_WithoutAChildTakesNoRoom(t *testing.T) {
	r := &layout.RenderViewport{Axis: layout.Vertical, Fit: true, Position: &layout.ScrollOffset{}}
	r.Attach()
	if got, want := core.LayoutChild(r, layout.Constraints{MaxW: 200, MaxH: 300}), (geom.Size{W: 200}); got != want {
		t.Errorf("the view is %v, want %v", got, want)
	}
}

func TestScrollFit_ScrollsAChildThatOutgrowsTheRoom(t *testing.T) {
	size := geom.Size{W: 200, H: 300}
	var c ScrollController
	tree := wtest.TextTree(t, Align{Alignment: layout.AlignTopLeft, Child: Scroll{Fit: true, Controller: &c, Child: tallChild(1000)}})
	testutil.RenderTree(tree, size)
	wtest.Wheel(tree, -2)
	wtest.RunUntilIdle(t, tree, size, nil)
	if c.Offset() <= 0 {
		t.Errorf("offset %v after the wheel, want it to move", c.Offset())
	}
}

func TestScrollFit_AllowsAnUnboundedLength(t *testing.T) {
	size := geom.Size{W: 200, H: 300}
	for _, tc := range []struct {
		name string
		w    core.Widget
		want geom.Size
	}{
		{"vertical in a Column", Column{Cross: layout.CrossStretch, Children: []core.Widget{Scroll{Fit: true, Child: tallChild(100)}}}, geom.Size{W: 200, H: 100}},
		{"horizontal in a Row", Row{Cross: layout.CrossStretch, Children: []core.Widget{Scroll{Fit: true, Horizontal: true, Child: wideChild(120)}}}, geom.Size{W: 120, H: 300}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree := wtest.TextTree(t, tc.w)
			testutil.RenderTree(tree, size)
			if got := viewportOf(t, tree).Size(); got != tc.want {
				t.Errorf("the view is %v, want %v", got, tc.want)
			}
		})
	}
}

func TestScrollFit_StillNeedsTheOtherLengthBounded(t *testing.T) {
	for name, w := range map[string]core.Widget{
		"vertical in a Row":      Row{Children: []core.Widget{Scroll{Fit: true, Child: tallChild(100)}}},
		"horizontal in a Column": Column{Children: []core.Widget{Scroll{Fit: true, Horizontal: true, Child: wideChild(120)}}},
	} {
		t.Run(name, func(t *testing.T) {
			tree := wtest.TextTree(t, w)
			defer func() {
				if recover() == nil {
					t.Error("no panic, want the one that names the length to bound")
				}
			}()
			testutil.RenderTree(tree, geom.Size{W: 200, H: 300})
		})
	}
}

func TestScrollFit_CanChange(t *testing.T) {
	size := geom.Size{W: 200, H: 300}
	scroll := func(fit bool) core.Widget {
		return Align{Alignment: layout.AlignTopLeft, Child: Scroll{Fit: fit, Child: tallChild(100)}}
	}
	tree, show := wtest.SwapTree(t, scroll(false))
	testutil.RenderTree(tree, size)
	for _, c := range []struct {
		fit  bool
		want float32
	}{{true, 100}, {false, 300}} {
		show(scroll(c.fit))
		testutil.RenderTree(tree, size)
		if got := viewportOf(t, tree).Size().H; got != c.want {
			t.Errorf("Fit %v: the view is %v high, want %v", c.fit, got, c.want)
		}
	}
}
