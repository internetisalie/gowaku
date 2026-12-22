package collection

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
	"github.com/bankai-tensei/gowaku/widgets/overlay"
)

// A filter opened from a column header in a scaled space hangs under that
// header on screen, as wide as the column is on screen.
func TestDataTable_FilterInsideAZoomHangsUnderItsHeader(t *testing.T) {
	screen := geom.Size{W: 1200, H: 800}
	tree := wtest.TextTree(t, basic.MediaQuery{
		Data: basic.MediaQueryData{Scale: 1, Size: screen},
		Child: basic.Zoom{Factor: 2, Child: overlay.Overlay{Child: basic.Align{
			Alignment: layout.AlignTopLeft,
			Child:     basic.SizedBox{Width: tableScreen.W / 2, Height: tableTestHeight, Child: Table[track]{Rows: tracks(10), Columns: trackColumns(), OnFilter: func(int, TableFilter) {}}},
		}}},
	})
	wtest.Ops(tree, screen)
	for _, k := range []struct {
		key input.KeyCode
		mod input.Modifiers
	}{{input.KeyTab, 0}, {input.KeyRight, 0}, {input.KeyDown, input.ModAlt}} {
		tree.DispatchKey(core.KeyEvent{Key: k.key, Modifiers: k.mod})
		wtest.Ops(tree, screen)
	}
	root := tree.Semantics()
	d := wtest.FindRole(root, semantics.RoleDialog)
	if d == nil {
		t.Fatal("no filter")
	}
	var head geom.Rect
	for _, h := range wtest.RolesOf(root, semantics.RoleColumnHeader) {
		if h.Label == "Artist" {
			head = h.Rect
		}
	}
	if head.W == 0 {
		t.Fatal("no Artist header")
	}
	if geom.Abs32(d.Rect.X-head.X) > 1 || d.Rect.Y < head.Y+head.H-1 || d.Rect.Y > head.Y+head.H+8 {
		t.Errorf("the filter %v does not hang under its header %v", d.Rect, head)
	}
}
