package overlay_test

import (
	"fmt"
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/overlay"
)

// Content in a Flexible with a Scroll that fits keeps the dialog in the window, scrolls what
// does not fit and hugs what does, as the comment on Dialog.Content says.
func TestDialog_LongContentScrollsAboveTheActions(t *testing.T) {
	const window = 400
	open := func(rows int) (*gowakutest.Tester, *int) {
		list := make([]core.Widget, rows)
		for i := range list {
			list[i] = basic.SizedBox{Height: 30, Child: basic.Text{Content: fmt.Sprintf("Row %d", i+1)}}
		}
		var ctx core.BuildContext
		pressed := 0
		tt := gowakutest.New(t, place{ctx: &ctx}, gowakutest.Options{Fonts: fonts.Fonts, Width: 600, Height: window})
		overlay.ShowDialog(ctx, func(func()) core.Widget {
			return overlay.Dialog{
				Title:   "Worlds",
				Content: basic.Flexible{Child: basic.Scroll{Fit: true, Child: basic.Column{Size: layout.MainMin, Children: list}}},
				Actions: []core.Widget{control.Button{Label: "Close", OnPress: func() { pressed++ }}},
			}
		})
		tt.Settle()
		return tt, &pressed
	}
	find := func(tt *gowakutest.Tester, role semantics.Role, label string) *gowakutest.Node {
		t.Helper()
		n, ok := tt.FindRole(role, label)
		if !ok {
			t.Fatalf("no %q:\n%s", label, tt.Dump())
		}
		return n
	}

	tt, pressed := open(40)
	dialog, action := find(tt, semantics.RoleDialog, "Worlds").Rect, find(tt, semantics.RoleButton, "Close").Rect
	if dialog.Y < 0 || dialog.Y+dialog.H > window {
		t.Errorf("the dialog is at %v, outside a window %d high", dialog, window)
	}
	if action.Y+action.H > dialog.Y+dialog.H {
		t.Errorf("the action is at %v, outside the dialog at %v", action, dialog)
	}
	if last, ok := tt.Find("Row 40"); ok && last.Rect.Y < action.Y {
		t.Errorf("the last row is at %v before the list scrolls", last.Rect)
	}
	tt.ScrollAt(dialog.Center(), 0, -5000, 0)
	tt.Settle()
	last, ok := tt.Find("Row 40")
	if !ok || last.Rect.Y < dialog.Y || last.Rect.Y+last.Rect.H > action.Y {
		t.Errorf("the list does not scroll to its last row above the action at %v:\n%s", action, tt.Dump())
	}
	tt.Tap("Close")
	if *pressed != 1 {
		t.Error("the action cannot be pressed")
	}

	tt, _ = open(2)
	if h := find(tt, semantics.RoleDialog, "Worlds").Rect.H; h >= window/2 {
		t.Errorf("a dialog of two rows is %v high, want it to hug them", h)
	}
}
