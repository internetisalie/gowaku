package editor

import (
	"testing"

	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/theme"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

func TestEditor_SelectionColor(t *testing.T) {
	set := geom.Color{R: 0.30, G: 0.67, B: 0.97, A: 0.45}
	for _, tc := range []struct {
		name string
		sel  geom.Color
		want func(th *theme.Theme) geom.Color
	}{
		{"set", set, func(*theme.Theme) geom.Color { return set }},
		{"unset", geom.Color{}, func(th *theme.Theme) geom.Color { return th.Color.AccentTint }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := *theme.Default().Light
			th.Color.Selection = tc.sel
			var ctl Controller
			ctl.SetText("selected text\nother")
			ctl.SetSelection(TextRange{Start: pos(0, 0), End: pos(0, 8)})
			h := &editorHarness{
				t: t, ctl: &ctl, host: &wtest.FakeHost{}, size: geom.Size{W: 400, H: 300},
				tree: wtest.TextTree(t, basic.Theme{Data: &th, Child: Editor{Controller: &ctl}}),
			}
			h.tree.SetHost(h.host)
			h.frame()
			h.view().RequestFocus()
			var cv paint.Canvas
			ops := h.paintOps(&cv)
			if want := tc.want(&th); len(opsOf(ops, want)) == 0 {
				t.Errorf("the selection of an Editor is not painted %v", want)
			}
		})
	}
}
