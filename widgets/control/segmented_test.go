package control_test

import (
	"slices"
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/icons"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/motion"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/semantics"
	"github.com/bankai-tensei/gowaku/theme"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"
)

func mountSegmented(t *testing.T, c control.SegmentedControl) *gowakutest.Tester {
	t.Helper()
	return gowakutest.New(t, basic.Align{Alignment: layout.AlignTopLeft, Child: c}, gowakutest.Options{})
}

func tapNode(tt *gowakutest.Tester, n *semantics.Node) {
	tt.TapAt(geom.Offset{X: n.Rect.X + n.Rect.W/2, Y: n.Rect.Y + n.Rect.H/2})
}

// A segment with an icon shows the icon, not its label, and is still named by
// the label; the wrapper for tooltips gets that label.
func TestSegmentedControl_IconSegmentIsNamedByItsLabel(t *testing.T) {
	var chose []int
	var wrapped []string
	tt := mountSegmented(t, control.SegmentedControl{
		Segments: []control.Segment{{Label: "List", Icon: icons.Copy()}, {Label: "Grid", Icon: icons.Copy()}},
		Label:    "View",
		OnChange: func(i int) { chose = append(chose, i) },
		Tooltip: func(label string, child core.Widget) core.Widget {
			wrapped = append(wrapped, label)
			return child
		},
	})
	if _, ok := tt.FindRole(semantics.RoleText, "Grid"); ok {
		t.Errorf("the label is drawn beside the icon:\n%s", tt.Dump())
	}
	n, ok := tt.FindRole(semantics.RoleRadio, "Grid")
	if !ok {
		t.Fatalf("no radio named Grid:\n%s", tt.Dump())
	}
	tapNode(tt, n)
	if len(chose) != 1 || chose[0] != 1 {
		t.Errorf("chose %v, want [1]", chose)
	}
	if len(wrapped) < 2 || wrapped[0] != "List" || wrapped[1] != "Grid" {
		t.Errorf("the tooltip wrapper saw %v, want List and Grid", wrapped)
	}
}

// A disabled segment takes no press and no arrow key, and the others work.
func TestSegmentedControl_DisabledSegmentIsSkipped(t *testing.T) {
	var chose []int
	selected := 0
	tt := mountSegmented(t, control.SegmentedControl{
		Segments: []control.Segment{{Label: "One"}, {Label: "Two", Disabled: true}, {Label: "Three"}},
		Selected: selected,
		OnChange: func(i int) { chose = append(chose, i) },
	})
	two, ok := tt.FindRole(semantics.RoleRadio, "Two")
	if !ok || two.State&semantics.Disabled == 0 {
		t.Fatalf("Two is not disabled: %v\n%s", two, tt.Dump())
	}
	tapNode(tt, two)
	if len(chose) != 0 {
		t.Errorf("a press on the disabled segment chose %v", chose)
	}
	one, _ := tt.FindRole(semantics.RoleRadio, "One")
	if one.State&semantics.Disabled != 0 {
		t.Errorf("One is disabled too")
	}
	tt.Key(input.KeyTab, 0)
	tt.Key(input.KeyRight, 0)
	if len(chose) != 1 || chose[0] != 2 {
		t.Errorf("the right arrow chose %v, want [2], past the disabled segment", chose)
	}
	three, _ := tt.FindRole(semantics.RoleRadio, "Three")
	tapNode(tt, three)
	if len(chose) != 2 || chose[1] != 2 {
		t.Errorf("a press on Three chose %v", chose)
	}
}

// Style.Track is the color of the ground of the control.
func TestSegmentedControl_StyleTrackColorsTheGround(t *testing.T) {
	track := geom.Color{R: 1, G: 0, B: 1, A: 1}
	tt := mountSegmented(t, control.SegmentedControl{
		Options: []string{"One", "Two"}, OnChange: func(int) {}, Label: "Pick",
		Style: control.SegmentedStyle{Track: track},
	})
	g, ok := tt.FindRole(semantics.RoleRadioGroup, "Pick")
	if !ok {
		t.Fatalf("no group:\n%s", tt.Dump())
	}
	img := tt.Screenshot()
	// The right end of the ground, past the chosen segment, shows the track.
	x, y := int(g.Rect.X+g.Rect.W)-2, int(g.Rect.Y+g.Rect.H/2)
	r, gr, b, _ := img.At(x, y).RGBA()
	if r>>8 != 255 || gr>>8 != 0 || b>>8 != 255 {
		t.Errorf("the ground at (%d,%d) is %v %v %v, want the track color", x, y, r>>8, gr>>8, b>>8)
	}
}

// A control without OnChange shows the chosen segment by its plate when
// Style.KeepPlate says so.
func TestSegmentedControl_KeepPlateShowsTheChosenSegmentWhenDisabled(t *testing.T) {
	plate := geom.Color{R: 0, G: 1, B: 0, A: 1}
	track := geom.Color{R: 1, G: 0, B: 1, A: 1}
	for _, keep := range []bool{true, false} {
		tt := mountSegmented(t, control.SegmentedControl{
			Options: []string{"One", "Two"}, Selected: 1, Label: "Pick",
			Style: control.SegmentedStyle{Track: track, Plate: plate, KeepPlate: keep},
		})
		two, ok := tt.FindRole(semantics.RoleRadio, "Two")
		if !ok {
			t.Fatalf("no Two:\n%s", tt.Dump())
		}
		if two.State&semantics.Selected == 0 {
			t.Errorf("Two is not shown as selected")
		}
		// The plate has settled under the second segment, near its left edge.
		tt.Settle()
		img := tt.Screenshot()
		x, y := int(two.Rect.X)+3, int(two.Rect.Y+two.Rect.H/2)
		r, g, b, _ := img.At(x, y).RGBA()
		onPlate := g>>8 > 200 && r>>8 < 60 && b>>8 < 60 // dimmed a little while disabled
		if onPlate != keep {
			t.Errorf("KeepPlate %v: the pixel at (%d,%d) is %v %v %v, plate color present %v", keep, x, y, r>>8, g>>8, b>>8, onPlate)
		}
	}
}

// segmentInks returns the color of the label or icon of every segment, in order.
func segmentInks(tt *gowakutest.Tester) []geom.Color {
	var inks []geom.Color
	for _, op := range wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600}) {
		if op.Kind == paint.OpGlyphs || op.Kind == paint.OpPath {
			inks = append(inks, op.Color)
		}
	}
	return inks
}

// Only the segment under the pointer reacts, over its whole width, and its ink
// stops halfway to that of the chosen one.
func TestSegmentedControl_HoverLightsOneSegment(t *testing.T) {
	c := &theme.Default().Light.Color
	half := motion.LerpColor(c.Ink2, c.Ink, 0.5)
	labels := []control.Segment{{Label: "One"}, {Label: "Two"}, {Label: "Three"}, {Label: "Four", Disabled: true}}
	pictures := make([]control.Segment, len(labels))
	for i, seg := range labels {
		seg.Icon = icons.Copy()
		pictures[i] = seg
	}
	for name, segs := range map[string][]control.Segment{"labels": labels, "icons": pictures} {
		t.Run(name, func(t *testing.T) {
			tt := mountSegmented(t, control.SegmentedControl{Segments: segs, OnChange: func(int) {}})
			check := func(when string, want ...geom.Color) {
				t.Helper()
				if got := segmentInks(tt); !slices.Equal(got, want) {
					t.Errorf("%s: inks %v, want %v", when, got, want)
				}
			}
			hover := func(label string, dx float32) {
				t.Helper()
				n, ok := tt.FindRole(semantics.RoleRadio, label)
				if !ok {
					t.Fatalf("no %s:\n%s", label, tt.Dump())
				}
				tt.HoverAt(geom.Offset{X: n.Rect.X + dx, Y: n.Rect.Y + n.Rect.H/2})
			}
			check("at rest", c.Ink, c.Ink2, c.Ink2, c.Ink3)
			hover("Two", 1)
			check("over Two", c.Ink, half, c.Ink2, c.Ink3)
			hover("Three", -4)
			check("beside the face of Three", c.Ink, c.Ink2, half, c.Ink3)
			hover("One", 1)
			check("over the chosen segment", c.Ink, c.Ink2, c.Ink2, c.Ink3)
			hover("Four", 1)
			check("over the disabled segment", c.Ink, c.Ink2, c.Ink2, c.Ink3)
			hover("Two", 1)
			tt.Unhover()
			check("after leaving", c.Ink, c.Ink2, c.Ink2, c.Ink3)
		})
	}
}
