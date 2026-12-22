package basic

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/internal/testutil"
	"github.com/bankai-tensei/gowaku/layout"
)

var zoomPage = geom.Size{W: 400, H: 300}

func zoomed(factor float32, child core.Widget) core.Widget {
	return MediaQuery{
		Data:  MediaQueryData{Scale: 1, Size: zoomPage},
		Child: Zoom{Factor: factor, Child: child},
	}
}

func TestZoom_ChildSeesTheSmallerWindow(t *testing.T) {
	for _, tt := range []struct {
		factor float32
		want   geom.Size
	}{
		{2, geom.Size{W: 200, H: 150}},
		{0.5, geom.Size{W: 800, H: 600}},
		{0, zoomPage},
		{1, zoomPage},
	} {
		var size geom.Size
		builds := 0
		tree := core.NewTree(zoomed(tt.factor, mediaReader{builds: &builds, read: func(ctx core.BuildContext) { size = WindowSizeOf(ctx) }}))
		testutil.RenderTree(tree, zoomPage)
		tree.Dispose()
		if size != tt.want {
			t.Errorf("factor %v: the child sees a window of %v, want %v", tt.factor, size, tt.want)
		}
	}
}

func TestZoom_PointerLandsOnTheScaledChild(t *testing.T) {
	// A 50x50 box at the top left, zoomed to 100x100 on screen.
	tree := core.NewTree(zoomed(2, Align{Alignment: layout.AlignTopLeft, Child: SizedBox{Width: 50, Height: 50, Child: Container{Color: geom.Hex(0x2f5fd0)}}}))
	defer tree.Dispose()
	testutil.RenderTree(tree, zoomPage)
	hits := func(p geom.Offset) bool {
		for _, ro := range tree.HitTest(p).Path {
			if ro.Size() == (geom.Size{W: 50, H: 50}) {
				return true
			}
		}
		return false
	}
	if !hits(geom.Offset{X: 90, Y: 90}) {
		t.Error("the pointer at 90,90 must reach the box, which covers 0..100 on screen")
	}
	if hits(geom.Offset{X: 110, Y: 110}) {
		t.Error("the pointer at 110,110 is outside the zoomed box")
	}
}

func TestZoom_BelowOneTheChildHasMoreRoom(t *testing.T) {
	tree := core.NewTree(zoomed(0.5, Align{Alignment: layout.AlignTopLeft, Child: SizedBox{Width: 100, Height: 100, Child: Container{Color: geom.Hex(0x2f5fd0)}}}))
	defer tree.Dispose()
	testutil.RenderTree(tree, zoomPage)
	hit := func(p geom.Offset) bool {
		for _, ro := range tree.HitTest(p).Path {
			if ro.Size() == (geom.Size{W: 100, H: 100}) {
				return true
			}
		}
		return false
	}
	if !hit(geom.Offset{X: 40, Y: 40}) || hit(geom.Offset{X: 60, Y: 60}) {
		t.Error("a 100x100 box at 50 percent covers 0..50 on screen")
	}
}
