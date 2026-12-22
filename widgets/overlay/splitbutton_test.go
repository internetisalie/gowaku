package overlay_test

import (
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/icons"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/interact"
	"github.com/bankai-tensei/gowaku/widgets/overlay"
)

func mountSplitButton(t *testing.T, b overlay.SplitButton) *gowakutest.Tester {
	t.Helper()
	return gowakutest.New(t, basic.Align{Alignment: layout.AlignTopLeft, Child: b}, fonts)
}

func TestSplitButton_ButtonActsAndChevronOpensTheMenu(t *testing.T) {
	saved, savedAs := 0, 0
	tt := mountSplitButton(t, overlay.SplitButton{Label: "Save", OnPress: func() { saved++ }, MenuLabel: "Save options",
		Items: []overlay.MenuItem{{Action: interact.Action{Label: "Save As", OnInvoke: func() { savedAs++ }}}}})
	tt.Tap("Save")
	tt.Settle()
	if _, open := tt.Find("Save As"); open || saved != 1 {
		t.Fatalf("after the button: menu open %v, saved %d times, want closed and 1", open, saved)
	}
	tt.Tap("Save options")
	tt.Settle()
	item, open := tt.Find("Save As")
	if !open {
		t.Fatalf("the chevron opens no menu:\n%s", tt.Dump())
	}
	save, _ := tt.FindRole(semantics.RoleButton, "Save")
	chevron, _ := tt.FindRole(semantics.RoleButton, "Save options")
	if item.Rect.X >= chevron.Rect.X || item.Rect.Y < save.Rect.Y+save.Rect.H {
		t.Errorf("the item is at %v, want below the button at %v and lined up with its left", item.Rect, save.Rect)
	}
	// Opened with the pointer, no item has the focus.
	tt.Key(input.KeyEnter, 0)
	if savedAs != 0 {
		t.Fatal("Enter runs an item of a menu that the pointer opened")
	}
	tt.Tap("Save As")
	tt.Settle()
	if saved != 1 || savedAs != 1 {
		t.Errorf("saved %d and saved as %d times, want 1 and 1", saved, savedAs)
	}
}

func TestSplitButton_KeyboardOpensTheMenuOnItsFirstItem(t *testing.T) {
	saved, savedAs := 0, 0
	tt := mountSplitButton(t, overlay.SplitButton{Label: "Save", OnPress: func() { saved++ },
		Items: []overlay.MenuItem{{Action: interact.Action{Label: "Save As", OnInvoke: func() { savedAs++ }}}}})
	tt.Key(input.KeyTab, 0)
	tt.Key(input.KeyTab, 0)
	tt.Key(input.KeyEnter, 0)
	tt.Settle()
	tt.Key(input.KeyEnter, 0)
	tt.Settle()
	if saved != 0 || savedAs != 1 {
		t.Errorf("saved %d and saved as %d times, want 0 and 1", saved, savedAs)
	}
}

func TestSplitButton_HalvesDisableApart(t *testing.T) {
	items := []overlay.MenuItem{{Action: interact.Action{Label: "Save As", OnInvoke: func() {}}}}
	for _, c := range []struct {
		name          string
		b             overlay.SplitButton
		button, arrow bool
	}{
		{"without OnPress", overlay.SplitButton{Label: "Save", MenuLabel: "Options", Items: items}, true, false},
		{"without Items", overlay.SplitButton{Label: "Save", MenuLabel: "Options", OnPress: func() {}}, false, true},
	} {
		tt := mountSplitButton(t, c.b)
		for label, want := range map[string]bool{"Save": c.button, "Options": c.arrow} {
			n, ok := tt.FindRole(semantics.RoleButton, label)
			if !ok {
				t.Fatalf("%s: no button %s:\n%s", c.name, label, tt.Dump())
			}
			if got := n.State&semantics.Disabled != 0; got != want {
				t.Errorf("%s: %s disabled %v, want %v", c.name, label, got, want)
			}
		}
	}
}

func TestSplitButton_TooltipOfTheButton(t *testing.T) {
	for _, c := range []struct {
		name, tooltip, want string
		hide                bool
	}{
		{"label alone", "", "", false},
		{"icon alone", "", "Save", true},
		{"icon alone with a tooltip", "Save (Ctrl+S)", "Save (Ctrl+S)", true},
	} {
		tt := mountSplitButton(t, overlay.SplitButton{Label: "Save", Icon: icons.Copy(), HideLabel: c.hide, Tooltip: c.tooltip, OnPress: func() {}})
		tt.Hover("Save")
		tt.Advance(time.Second)
		got := ""
		if n, shown := tt.FindFunc(func(n *gowakutest.Node) bool { return n.Role == semantics.RoleTooltip }); shown {
			got = n.Label
		}
		if got != c.want {
			t.Errorf("%s: tooltip %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSplitButton_ChevronReportsTheMenu(t *testing.T) {
	tt := mountSplitButton(t, overlay.SplitButton{Label: "Save", OnPress: func() {}, MenuLabel: "Options",
		Items: []overlay.MenuItem{{Action: interact.Action{Label: "Save As", OnInvoke: func() {}}}}})
	check := func(when string, want semantics.State) {
		t.Helper()
		for label, want := range map[string]semantics.State{"Options": want, "Save": 0} {
			n, ok := tt.FindRole(semantics.RoleButton, label)
			if !ok {
				t.Fatalf("%s: no button %s:\n%s", when, label, tt.Dump())
			}
			if got := n.State & (semantics.Expanded | semantics.Collapsed); got != want {
				t.Errorf("%s: %s reports %v, want %v", when, label, got, want)
			}
		}
	}
	check("at first", semantics.Collapsed)
	tt.Tap("Options")
	tt.Settle()
	check("with the menu open", semantics.Expanded)
	tt.Key(input.KeyEscape, 0)
	tt.Settle()
	check("after Escape", semantics.Collapsed)
	tt.Tap("Options")
	tt.Settle()
	tt.Tap("Save As")
	tt.Settle()
	check("after a choice", semantics.Collapsed)
}
