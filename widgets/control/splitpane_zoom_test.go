package control

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

// In a scaled space the divider goes as far as the pointer did on screen, which
// is the distance divided by the scale in the space of the panes.
func TestSplitPane_DragInsideAZoomFollowsThePointer(t *testing.T) {
	var first float32
	screen := geom.Size{W: 802, H: 600}
	tree := wtest.TextTree(t, basic.MediaQuery{
		Data: basic.MediaQueryData{Scale: 1, Size: screen},
		Child: basic.Zoom{Factor: 2, Child: SplitPane{
			Position: 100, Pixels: true,
			First:    basic.Text{Content: "left"},
			Second:   Button{Label: "right", OnPress: func() {}},
			OnChange: func(v float32) { first = v },
		}},
	})
	wtest.Ops(tree, screen)
	at := geom.Offset{X: 200, Y: 100}
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: at})
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: at, Time: 1})
	for _, x := range []float32{230, 260} {
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: geom.Offset{X: x, Y: 100}})
		wtest.Ops(tree, screen)
	}
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: geom.Offset{X: 260, Y: 100}})
	wtest.Ops(tree, screen)
	if first != 130 {
		t.Errorf("60 pixels on screen at twice the size move the divider to %v, want 130", first)
	}
}
