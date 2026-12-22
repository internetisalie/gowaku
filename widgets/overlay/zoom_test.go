package overlay

import (
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/interact"
	"github.com/bankai-tensei/gowaku/widgets/internal/kit"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

const zoomFactor = 2

// zoomRig is a button in the middle of an Overlay inside a Zoom.
type zoomRig struct {
	tree *core.Tree
	ctx  core.BuildContext
	now  time.Duration
}

func newZoomRig(t *testing.T, content func(button core.Widget) core.Widget) *zoomRig {
	t.Helper()
	r := &zoomRig{now: time.Second}
	button := control.Button{Label: "b", OnPress: func() {}}
	r.tree = wtest.TextTree(t, basic.MediaQuery{
		Data: basic.MediaQueryData{Scale: 1, Size: wtest.Screen},
		Child: basic.Zoom{Factor: zoomFactor, Child: Overlay{Child: basic.Align{
			Alignment: layout.AlignCenter, Child: wtest.Capture{Got: &r.ctx, Child: content(button)},
		}}},
	})
	wtest.Ops(r.tree, wtest.Screen)
	return r
}

func (r *zoomRig) node(t *testing.T, label string) geom.Rect {
	t.Helper()
	wtest.Ops(r.tree, wtest.Screen)
	root, _ := r.tree.SemanticsTree()
	return wtest.ByLabel(t, root, label).Rect
}

// A tooltip in a scaled Overlay sits the gap from its control, drawn at the
// scale, which holds only if the control's box is turned into the Overlay's own
// coordinates.
func TestTooltip_InsideAZoomSitsAtTheScaledGap(t *testing.T) {
	r := newZoomRig(t, func(b core.Widget) core.Widget { return Tooltip{Message: "横", Child: b} })
	button := r.node(t, "b")
	r.tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: wtest.Center(button)})
	wtest.Advance(r.tree, wtest.Screen, &r.now, 600*time.Millisecond)
	wtest.Ops(r.tree, wtest.Screen)
	root, _ := r.tree.SemanticsTree()
	n := wtest.FindRole(root, semantics.RoleTooltip)
	if n == nil {
		t.Fatal("no tooltip")
	}
	tip := n.Rect
	if got, want := tip.Y-(button.Y+button.H), float32(tooltipGap*zoomFactor); geom.Abs32(got-want) > 1 {
		t.Errorf("the gap is %v on screen, want %v: %v below %v", got, want, tip, button)
	}
	if mid := tip.X + tip.W/2; geom.Abs32(mid-(button.X+button.W/2)) > 1 {
		t.Errorf("the tooltip %v must center on %v", tip, button)
	}
}

// A menu opened from a control in a scaled Overlay opens below it, at the
// scale.
func TestMenu_InsideAZoomOpensBelowItsAnchor(t *testing.T) {
	r := newZoomRig(t, func(b core.Widget) core.Widget { return b })
	button := r.node(t, "b")
	items := []MenuItem{{Action: interact.Action{Label: "Copy", OnInvoke: func() {}}}}
	ShowMenuBelow(r.ctx, r.ctx.RenderObject(), items, false)
	wtest.Ops(r.tree, wtest.Screen)
	wtest.Settled(t, r.tree, wtest.Screen, &r.now)
	item := r.node(t, "Copy")
	if item.Y < button.Y+button.H {
		t.Errorf("the menu item %v must lie below the button %v", item, button)
	}
	if room := float32(zoomFactor * (kit.MenuGap + kit.MenuInset + 4)); item.Y-(button.Y+button.H) > room {
		t.Errorf("the menu item %v is too far below the button %v (room %v)", item, button, room)
	}
	if item.X < 0 || item.X+item.W > wtest.Screen.W {
		t.Errorf("the menu item %v must stay inside the window, as it does beside the button %v", item, button)
	}
}

// A dialog too large for a scaled window keeps its margin in the scaled space, so it stays inside
// the window the same room on screen as the scale says.
func TestDialog_InsideAZoomKeepsItsMarginAtTheScale(t *testing.T) {
	r := newZoomRig(t, func(b core.Widget) core.Widget { return b })
	ShowDialog(r.ctx, func(func()) core.Widget { return Dialog{Title: "Worlds", Width: 760, Wide: true} })
	wtest.Settled(t, r.tree, wtest.Screen, &r.now)
	d := r.node(t, "Worlds")
	if want := float32(dialogMargin * zoomFactor); d.X < want-1 || wtest.Screen.W-(d.X+d.W) < want-1 {
		t.Errorf("the dialog %v keeps less than %v from the sides of the window", d, want)
	}
}
