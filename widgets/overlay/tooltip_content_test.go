package overlay

import (
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

// contentRig shows a Tooltip on a button put at the top left, so that there is
// room all round, and returns the box of the button.
func contentRig(t *testing.T, tip Tooltip) (*core.Tree, *time.Duration, geom.Rect) {
	t.Helper()
	now := time.Second
	tip.Child = control.Button{Label: "b", OnPress: func() {}}
	tree := wtest.TextTree(t, Overlay{Child: basic.Align{Alignment: layout.AlignTopLeft, Child: basic.Padding{
		Insets: geom.All(40), Child: tip,
	}}})
	wtest.Ops(tree, wtest.Screen)
	root, _ := tree.SemanticsTree()
	return tree, &now, wtest.ByLabel(t, root, "b").Rect
}

func tipNode(tree *core.Tree) *semantics.Node {
	wtest.Ops(tree, wtest.Screen)
	root, _ := tree.SemanticsTree()
	return wtest.FindRole(root, semantics.RoleTooltip)
}

func hoverAt(tree *core.Tree, now *time.Duration, p geom.Offset) {
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: p})
	wtest.Advance(tree, wtest.Screen, now, 600*time.Millisecond)
}

func TestTooltip_ContentFillsTheLabelWithoutAMessage(t *testing.T) {
	tree, now, button := contentRig(t, Tooltip{Content: basic.SizedBox{Width: 120, Height: 50}})
	hoverAt(tree, now, wtest.Center(button))
	n := tipNode(tree)
	if n == nil {
		t.Fatal("a Tooltip with Content and no Message must show")
	}
	if n.Rect.W < 120 || n.Rect.H < 50 || n.Rect.W > 124 || n.Rect.H > 54 {
		t.Errorf("the label %v must fit its 120x50 content in its frame, without padding of its own", n.Rect)
	}
}

func TestTooltip_ContentKeepsTheMessageAsItsDescription(t *testing.T) {
	tree, now, button := contentRig(t, Tooltip{Message: "詳細", Content: basic.SizedBox{Width: 120, Height: 50}})
	hoverAt(tree, now, wtest.Center(button))
	n := tipNode(tree)
	if n == nil || n.Label != "詳細" {
		t.Fatalf("got %+v, want the tooltip node labeled 詳細", n)
	}
}

func TestTooltip_MaxWidthLimitsTheContent(t *testing.T) {
	tree, now, button := contentRig(t, Tooltip{MaxWidth: 150, Content: basic.SizedBox{Width: 600, Height: 20}})
	hoverAt(tree, now, wtest.Center(button))
	n := tipNode(tree)
	if n == nil {
		t.Fatal("no tooltip")
	}
	if n.Rect.W > 152 {
		t.Errorf("the label %v is wider than MaxWidth 150", n.Rect)
	}
}

func TestTooltip_AtPointerOpensWhereThePointerWas(t *testing.T) {
	tree, now, button := contentRig(t, Tooltip{AtPointer: true, Message: "詳細", Content: basic.SizedBox{Width: 100, Height: 40}})
	first := geom.Offset{X: button.X + 5, Y: button.Y + 5}
	last := geom.Offset{X: button.X + 15, Y: button.Y + 10}
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: first})
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: last})
	wtest.Advance(tree, wtest.Screen, now, 600*time.Millisecond)
	n := tipNode(tree)
	if n == nil {
		t.Fatal("no tooltip")
	}
	if geom.Abs32(n.Rect.X-last.X) > 1 {
		t.Errorf("the label %v must start at the pointer's x, %v", n.Rect, last.X)
	}
	if got := n.Rect.Y - last.Y; geom.Abs32(got-tooltipPointerBelow) > 1 {
		t.Errorf("the label %v must sit %v below the pointer, got %v", n.Rect, float32(tooltipPointerBelow), got)
	}
}

func TestTooltip_AtPointerFlipsAboveNearTheBottom(t *testing.T) {
	now := time.Second
	tree := wtest.TextTree(t, Overlay{Child: basic.Align{Alignment: layout.AlignBottomLeft, Child: Tooltip{
		AtPointer: true, Content: basic.SizedBox{Width: 100, Height: 40}, Child: control.Button{Label: "b", OnPress: func() {}},
	}}})
	wtest.Ops(tree, wtest.Screen)
	root, _ := tree.SemanticsTree()
	p := wtest.Center(wtest.ByLabel(t, root, "b").Rect)
	hoverAt(tree, &now, p)
	n := tipNode(tree)
	if n == nil {
		t.Fatal("no tooltip")
	}
	if n.Rect.Y+n.Rect.H > p.Y {
		t.Errorf("the label %v must sit above the pointer at %v where there is no room below", n.Rect, p)
	}
}

func TestTooltip_AtPointerAnswersToThePointerOnly(t *testing.T) {
	tree, now, _ := contentRig(t, Tooltip{AtPointer: true, Message: "詳細", Content: basic.SizedBox{Width: 100, Height: 40}})
	tree.DispatchKey(core.KeyEvent{Key: input.KeyTab})
	wtest.Advance(tree, wtest.Screen, now, 600*time.Millisecond)
	if n := tipNode(tree); n != nil {
		t.Errorf("the keyboard reaching the control showed %+v", n)
	}
}

func TestTooltip_ContentIsReadableInTheTree(t *testing.T) {
	tree, now, button := contentRig(t, Tooltip{Content: basic.Text{Content: "本文"}})
	hoverAt(tree, now, wtest.Center(button))
	wtest.Ops(tree, wtest.Screen)
	root, _ := tree.SemanticsTree()
	if n := tipNode(tree); n == nil {
		t.Fatal("no tooltip")
	}
	wtest.ByLabel(t, root, "本文")
}

// The warm start is for a row of buttons: a tooltip at the pointer, which can
// be large, waits the whole delay at every row of a list, also just after
// another one.
func TestTooltip_AtPointerWaitsTheFullDelayAfterAnother(t *testing.T) {
	now := time.Second
	row := func(label string) core.Widget {
		return Tooltip{AtPointer: true, Content: basic.SizedBox{Width: 80, Height: 30}, Child: control.Button{Label: label, OnPress: func() {}}}
	}
	tree := wtest.TextTree(t, Overlay{Child: basic.Align{Alignment: layout.AlignTopLeft, Child: basic.Padding{
		Insets: geom.All(40), Child: basic.Column{Spacing: 40, Children: []core.Widget{row("one"), row("two")}},
	}}})
	wtest.Ops(tree, wtest.Screen)
	root, _ := tree.SemanticsTree()
	one, two := wtest.ByLabel(t, root, "one").Rect, wtest.ByLabel(t, root, "two").Rect
	hoverAt(tree, &now, wtest.Center(one))
	if tipNode(tree) == nil {
		t.Fatal("the first card does not show")
	}
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: wtest.Center(two)})
	wtest.Advance(tree, wtest.Screen, &now, 100*time.Millisecond)
	if tipNode(tree) != nil {
		t.Error("the second card shows at once, as after a toolbar button")
	}
	wtest.Advance(tree, wtest.Screen, &now, 600*time.Millisecond)
	if tipNode(tree) == nil {
		t.Error("the second card does not show after the delay")
	}
}
