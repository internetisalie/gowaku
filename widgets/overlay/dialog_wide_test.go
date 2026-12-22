package overlay_test

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/overlay"
)

func TestDialog_WideLetsWidthPastTheLimit(t *testing.T) {
	for _, c := range []struct {
		name         string
		dialog       overlay.Dialog
		window, want float32
	}{
		{"default", overlay.Dialog{}, 1000, 340},
		{"past the limit", overlay.Dialog{Width: 760}, 1000, 560},
		{"wide", overlay.Dialog{Width: 760, Wide: true}, 1000, 760},
		{"wide without a width", overlay.Dialog{Wide: true}, 1000, 340},
		{"wide below the least", overlay.Dialog{Width: 100, Wide: true}, 1000, 280},
		{"wide in a small window", overlay.Dialog{Width: 760, Wide: true}, 600, 568},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ctx core.BuildContext
			tt := gowakutest.New(t, place{ctx: &ctx}, gowakutest.Options{Fonts: fonts.Fonts, Width: c.window, Height: 400})
			c.dialog.Title = "Worlds"
			overlay.ShowDialog(ctx, func(func()) core.Widget { return c.dialog })
			tt.Settle()
			n, ok := tt.FindRole(semantics.RoleDialog, "Worlds")
			if !ok {
				t.Fatalf("no dialog:\n%s", tt.Dump())
			}
			if n.Rect.W != c.want {
				t.Errorf("the dialog is %v wide, want %v", n.Rect.W, c.want)
			}
		})
	}
}

func TestDialog_LabelNamesADialogWithoutATitle(t *testing.T) {
	for _, c := range []struct{ title, want string }{{"", "Worlds"}, {"Saved worlds", "Saved worlds"}} {
		tt := gowakutest.New(t, basic.Center{Child: overlay.Dialog{Title: c.title, Label: "Worlds"}}, fonts)
		if _, ok := tt.FindRole(semantics.RoleDialog, c.want); !ok {
			t.Errorf("title %q: no dialog named %q:\n%s", c.title, c.want, tt.Dump())
		}
		if _, ok := tt.FindRole(semantics.RoleHeading, "Worlds"); ok {
			t.Errorf("title %q: the label is drawn as a heading", c.title)
		}
	}
}
