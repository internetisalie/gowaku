package overlay

import (
	"testing"

	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

// A toast that was shown before a dialog opened, and one shown while it is
// open, both stand over it and take their own presses: the action runs and the
// dialog stays. A press elsewhere still goes to the scrim of the dialog.
func TestToast_OverADialogTakesItsOwnPresses(t *testing.T) {
	for _, order := range []string{"toast first", "dialog first"} {
		r := newSheetRig(t, basic.MediaQueryData{Scale: 1})
		pressed := 0
		showToast := func() {
			ShowToast(r.ctx, Toast{Message: "Reloaded", Action: "Details", OnAction: func() { pressed++ }})
			wtest.Ops(r.tree, wtest.Screen)
			wtest.Settled(t, r.tree, wtest.Screen, &r.now)
		}
		if order == "toast first" {
			showToast()
		}
		r.openDialog(nil)
		if order == "dialog first" {
			showToast()
		}
		root, _ := r.tree.SemanticsTree()
		details := wtest.ByLabel(t, root, "Details")
		wtest.Tap(r.tree, wtest.Center(details.Rect))
		wtest.Settled(t, r.tree, wtest.Screen, &r.now)
		if pressed != 1 {
			t.Errorf("%s: the toast's action ran %d times, want 1", order, pressed)
		}
		if r.sheet() == nil {
			t.Errorf("%s: pressing the toast closed the dialog", order)
		}
		wtest.Tap(r.tree, geom.Offset{X: 10, Y: 10})
		wtest.Settled(t, r.tree, wtest.Screen, &r.now)
		if r.sheet() != nil {
			t.Errorf("%s: a press beside the dialog left it open", order)
		}
	}
}
