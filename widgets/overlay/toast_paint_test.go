package overlay

import (
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/interact"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

// retained runs frames the way a window does: one canvas that lives from frame
// to frame, which Repaint records again only where something changed.
type retained struct {
	tree *core.Tree
	cv   paint.Canvas
	now  time.Duration
}

func (r *retained) frame() {
	r.tree.Build()
	r.tree.Layout(geom.Tight(wtest.Screen))
	for r.tree.NeedsBuild() {
		r.tree.Build()
		r.tree.Layout(geom.Tight(wtest.Screen))
	}
	r.tree.Repaint(&r.cv)
}

func (r *retained) advance(d time.Duration) {
	for end := r.now + d; r.now < end; r.now += 8 * time.Millisecond {
		r.tree.Tick(r.now)
		r.frame()
	}
}

// ops returns the commands of the canvas the window shows, with layers
// flattened.
func (r *retained) ops() []paint.Op { return wtest.Flatten(nil, r.cv.DisplayList(), geom.Offset{}) }

// fresh returns what recording the whole tree again draws.
func (r *retained) fresh() []paint.Op {
	var cv paint.Canvas
	cv.Reset()
	r.tree.Paint(&cv)
	return wtest.Flatten(nil, cv.DisplayList(), geom.Offset{})
}

// A toast that an item of a menu shows is on the canvas of the window, not
// only in the tree: the menu leaves in the build that adds the toast.
func TestToast_FromAMenuItemIsOnTheCanvasOfTheWindow(t *testing.T) {
	var ctx core.BuildContext
	var shown bool
	items := []MenuItem{{Action: interact.Action{Label: "Copy", OnInvoke: func() {
		shown = true
		ShowToast(ctx, Toast{Message: "Copied"})
	}}}}
	tree := wtest.TextTree(t, Overlay{Child: wtest.Capture{Got: &ctx, Child: basic.Align{
		Alignment: layout.AlignTopLeft,
		Child:     basic.SizedBox{Width: 10, Height: 10},
	}}})
	r := &retained{tree: tree, now: time.Second}
	r.cv.Reset()
	tree.Paint(&r.cv)

	ShowPopupMenu(ctx, geom.Offset{X: 20, Y: 20}, items)
	r.advance(300 * time.Millisecond)
	root, _ := tree.SemanticsTree()
	item := wtest.ByLabel(t, root, "Copy")
	wtest.Tap(tree, wtest.Center(item.Rect))
	r.advance(600 * time.Millisecond)
	if !shown {
		t.Fatal("the menu item did not run")
	}

	want, got := len(r.fresh()), len(r.ops())
	if got != want {
		t.Errorf("the canvas of the window holds %d commands, drawing the tree again gives %d: the toast is missing from what the window shows", got, want)
	}
}

// A toast shown by no menu is on the canvas, which is what the test above is
// measured against.
func TestToast_ShownDirectlyIsOnTheCanvasOfTheWindow(t *testing.T) {
	var ctx core.BuildContext
	tree := wtest.TextTree(t, Overlay{Child: wtest.Capture{Got: &ctx, Child: basic.Align{
		Alignment: layout.AlignTopLeft,
		Child:     basic.SizedBox{Width: 10, Height: 10},
	}}})
	r := &retained{tree: tree, now: time.Second}
	r.cv.Reset()
	tree.Paint(&r.cv)

	ShowToast(ctx, Toast{Message: "Copied"})
	r.advance(600 * time.Millisecond)

	want, got := len(r.fresh()), len(r.ops())
	if want == 0 || got != want {
		t.Errorf("the canvas of the window holds %d commands, drawing the tree again gives %d", got, want)
	}
}

// An entry that takes the place of another in one build is on the canvas.
func TestHost_EntryThatReplacesAnotherIsOnTheCanvasOfTheWindow(t *testing.T) {
	var ctx core.BuildContext
	tree := wtest.TextTree(t, Overlay{Child: wtest.Capture{Got: &ctx, Child: basic.Align{
		Alignment: layout.AlignTopLeft,
		Child:     basic.SizedBox{Width: 10, Height: 10},
	}}})
	r := &retained{tree: tree, now: time.Second}
	r.cv.Reset()
	tree.Paint(&r.cv)

	one := Of(ctx).Insert(func() core.Widget { return control.Button{Label: "one"} })
	r.advance(50 * time.Millisecond)
	one.Remove()
	Of(ctx).Insert(func() core.Widget { return control.Button{Label: "two"} })
	r.advance(50 * time.Millisecond)

	want, got := len(r.fresh()), len(r.ops())
	if want == 0 || got != want {
		t.Errorf("the canvas of the window holds %d commands, drawing the tree again gives %d", got, want)
	}
}
