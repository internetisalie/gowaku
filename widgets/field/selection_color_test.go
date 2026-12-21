package field

import (
	"testing"

	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/theme"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

// selectionTheme is the light theme with Selection set to sel, or unset.
func selectionTheme(sel geom.Color) *theme.Theme {
	th := *theme.Default().Light
	th.Color.Selection = sel
	return &th
}

// paintedWith reports whether any command of ops paints c.
func paintedWith(ops []paint.Op, c geom.Color) bool {
	for i := range ops {
		if ops[i].Color == c {
			return true
		}
	}
	return false
}

func TestInput_SelectionColor(t *testing.T) {
	set := geom.Color{R: 0.30, G: 0.67, B: 0.97, A: 0.45}
	for _, tc := range []struct {
		name string
		sel  geom.Color
		want func(th *theme.Theme) geom.Color
	}{
		{"set", set, func(*theme.Theme) geom.Color { return set }},
		{"unset", geom.Color{}, func(th *theme.Theme) geom.Color { return th.Color.Accent.WithAlpha(selectionOpacity) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := selectionTheme(tc.sel)
			var c InputController
			c.SetSelection(1, 4)
			tree := wtest.TextTree(t, basic.Theme{Data: th, Child: basic.Align{
				Alignment: layout.AlignTopLeft, Child: Input{Controller: &c, Value: "abcdefgh"},
			}})
			ops := wtest.Ops(tree, wtest.Screen)
			if want := tc.want(th); !paintedWith(ops, want) {
				t.Errorf("the selection of an Input is not painted %v", want)
			}
		})
	}
}

func TestSelectionArea_SelectionColor(t *testing.T) {
	set := geom.Color{R: 0.30, G: 0.67, B: 0.97, A: 0.45}
	for _, tc := range []struct {
		name string
		sel  geom.Color
		want func(th *theme.Theme) geom.Color
	}{
		{"set", set, func(*theme.Theme) geom.Color { return set }},
		{"unset", geom.Color{}, func(th *theme.Theme) geom.Color { return th.Color.Accent.WithAlpha(selectionOpacity) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := selectionTheme(tc.sel)
			h := newArea(t, basic.Theme{Data: th, Child: column(basic.Text{Content: "alpha beta"})})
			ps := h.paragraphs()
			h.drag(at(ps[0], 2), at(ps[0], 8))
			if want := tc.want(th); !paintedWith(wtest.Ops(h.tree, h.size), want) {
				t.Errorf("the selection of a SelectionArea is not painted %v", want)
			}
		})
	}
}
