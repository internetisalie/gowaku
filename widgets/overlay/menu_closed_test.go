package overlay

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/interact"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

// A menu tells its opener that it closed, however it closed: by a choice, by
// Escape, or by a press beside it. The report comes once.
func TestMenu_ReportsClosingByChoiceEscapeAndPressBeside(t *testing.T) {
	for _, how := range []string{"choice", "escape", "beside"} {
		r := newSheetRig(t, basic.MediaQueryData{Scale: 1})
		closed, ran := 0, 0
		items := []MenuItem{{Action: interact.Action{Label: "Copy", OnInvoke: func() { ran++ }}}}
		ShowPopupMenuClosed(r.ctx, geom.Offset{X: 100, Y: 100}, items, func() { closed++ })
		wtest.Ops(r.tree, wtest.Screen)
		wtest.Settled(t, r.tree, wtest.Screen, &r.now)
		if closed != 0 {
			t.Fatalf("%s: reported closing while open", how)
		}
		switch how {
		case "choice":
			root, _ := r.tree.SemanticsTree()
			wtest.Tap(r.tree, wtest.Center(wtest.ByLabel(t, root, "Copy").Rect))
		case "escape":
			r.tree.DispatchKey(core.KeyEvent{Key: input.KeyEscape})
		case "beside":
			wtest.Tap(r.tree, geom.Offset{X: 5, Y: 5})
		}
		wtest.Settled(t, r.tree, wtest.Screen, &r.now)
		if closed != 1 {
			t.Errorf("%s: reported closing %d times, want 1", how, closed)
		}
		if want := map[bool]int{true: 1}[how == "choice"]; ran != want {
			t.Errorf("%s: the item ran %d times, want %d", how, ran, want)
		}
	}
}

// ShowMenuBelowClosed reports the same.
func TestMenu_BelowReportsClosing(t *testing.T) {
	r := newSheetRig(t, basic.MediaQueryData{Scale: 1})
	closed := 0
	items := []MenuItem{{Action: interact.Action{Label: "Copy", OnInvoke: func() {}}}}
	ShowMenuBelowClosed(r.ctx, r.ctx.RenderObject(), items, false, func() { closed++ })
	wtest.Ops(r.tree, wtest.Screen)
	wtest.Settled(t, r.tree, wtest.Screen, &r.now)
	r.tree.DispatchKey(core.KeyEvent{Key: input.KeyEscape})
	wtest.Settled(t, r.tree, wtest.Screen, &r.now)
	if closed != 1 {
		t.Errorf("reported closing %d times, want 1", closed)
	}
}
