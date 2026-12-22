package overlay

import (
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"

	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/semantics"
)

// besideRig shows the tooltip of a button put at align and returns the button
// and the tooltip.
func besideRig(t *testing.T, align layout.Alignment, beside bool) (button, tip geom.Rect) {
	t.Helper()
	now := time.Second
	tree := wtest.TextTree(t, Overlay{Child: basic.Align{Alignment: align, Child: Tooltip{
		Message: "横", Beside: beside, Child: control.Button{Label: "b", OnPress: func() {}},
	}}})
	wtest.Ops(tree, wtest.Screen)
	root, _ := tree.SemanticsTree()
	button = wtest.ByLabel(t, root, "b").Rect
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: wtest.Center(button)})
	wtest.Advance(tree, wtest.Screen, &now, 600*time.Millisecond)
	wtest.Ops(tree, wtest.Screen)
	root, _ = tree.SemanticsTree()
	n := wtest.FindRole(root, semantics.RoleTooltip)
	if n == nil {
		t.Fatal("no tooltip")
	}
	return button, n.Rect
}

func TestTooltip_BesideSitsRightOfTheControl(t *testing.T) {
	button, tip := besideRig(t, layout.AlignCenterLeft, true)
	if got := tip.X - (button.X + button.W); geom.Abs32(got-tooltipGap) > 0.5 {
		t.Errorf("gap %v, want %v: %v beside %v", got, tooltipGap, tip, button)
	}
	if mid := tip.Y + tip.H/2; geom.Abs32(mid-(button.Y+button.H/2)) > 0.5 {
		t.Errorf("the tooltip %v must center on the height of %v", tip, button)
	}
}

func TestTooltip_BesideFlipsLeftAtTheRightEdge(t *testing.T) {
	button, tip := besideRig(t, layout.AlignCenterRight, true)
	if got := button.X - (tip.X + tip.W); geom.Abs32(got-tooltipGap) > 0.5 {
		t.Errorf("gap %v, want %v: %v beside %v", got, tooltipGap, tip, button)
	}
	if mid := tip.Y + tip.H/2; geom.Abs32(mid-(button.Y+button.H/2)) > 0.5 {
		t.Errorf("the tooltip %v must center on the height of %v", tip, button)
	}
}

func TestTooltip_BesideStaysInsideAtTheTopAndBottom(t *testing.T) {
	for _, align := range []layout.Alignment{layout.AlignTopLeft, layout.AlignBottomLeft} {
		button, tip := besideRig(t, align, true)
		if tip.X < button.X+button.W {
			t.Errorf("%v: the tooltip %v must stay right of %v", align, tip, button)
		}
		if tip.Y < tooltipEdge || tip.Y+tip.H > wtest.Screen.H-tooltipEdge {
			t.Errorf("%v: the tooltip %v must stay inside the window", align, tip)
		}
	}
}

func TestTooltip_DefaultStaysBelow(t *testing.T) {
	button, tip := besideRig(t, layout.AlignCenterLeft, false)
	if tip.Y < button.Y+button.H {
		t.Errorf("the tooltip %v must sit below %v", tip, button)
	}
}
