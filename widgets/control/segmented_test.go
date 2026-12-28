package control_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/icons"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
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

// chooser holds the choice of its control, as an application does.
type chooser struct {
	core.StatefulBase
	control  control.SegmentedControl
	selected *int
}

func (chooser) CreateState() core.State { return &chooserState{} }

type chooserState struct{ core.StateBase }

func (s *chooserState) Build(core.BuildContext) core.Widget {
	w := s.Widget().(chooser)
	c := w.control
	c.Selected = *w.selected
	c.OnChange = func(i int) { s.SetState(func() { *w.selected = i }) }
	return c
}

// Only the segment under the pointer reacts, over its whole width: the Fill of
// the theme stands behind it, in the shape of the plate. No ink changes, and the
// chosen segment and a disabled one do not react.
func TestSegmentedControl_HoverGroundsOneSegment(t *testing.T) {
	labels := []control.Segment{{Label: "One"}, {Label: "Two"}, {Label: "Three"}, {Label: "Four", Disabled: true}}
	pictures := make([]control.Segment, len(labels))
	for i, seg := range labels {
		seg.Icon = icons.Copy()
		pictures[i] = seg
	}
	style := control.SegmentedStyle{Track: geom.Hex(0xff00ff), Plate: geom.Hex(0x00ff00)}
	for name, segs := range map[string][]control.Segment{"labels": labels, "icons": pictures} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, dark %v", name, dark), func(t *testing.T) {
				c := &theme.Default().Light.Color
				if dark {
					c = &theme.Default().Dark.Color
				}
				selected := 0
				tt := gowakutest.New(t, basic.Align{Alignment: layout.AlignTopLeft, Child: chooser{
					control: control.SegmentedControl{Segments: segs, Style: style}, selected: &selected,
				}}, gowakutest.Options{Dark: dark})
				inks := []geom.Color{c.Ink, c.Ink2, c.Ink2, c.Ink3}
				// check wants the ground behind segment at, or none for -1.
				check := func(when string, at int) {
					t.Helper()
					if got := segmentInks(tt); !slices.Equal(got, inks) {
						t.Errorf("%s: inks %v, want %v", when, got, inks)
					}
					var plate geom.RRect
					var grounds []geom.RRect
					for _, op := range wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600}) {
						switch {
						case op.Kind != paint.OpRRect:
						case op.Color == style.Plate:
							plate = op.RRect
						case op.Color != style.Track && op.Color.A > 0:
							grounds = append(grounds, op.RRect)
							if op.Color != c.Fill {
								t.Errorf("%s: ground %v, want the Fill %v", when, op.Color, c.Fill)
							}
						}
					}
					if at < 0 {
						if len(grounds) != 0 {
							t.Errorf("%s: grounds %v, want none", when, grounds)
						}
						return
					}
					want := plate
					want.Rect.X += float32(at-selected) * plate.Rect.W
					if len(grounds) != 1 || geom.Abs32(grounds[0].Rect.X-want.Rect.X) > 0.01 {
						t.Fatalf("%s: grounds %v, want %v", when, grounds, want)
					}
					grounds[0].Rect.X = want.Rect.X
					if grounds[0] != want {
						t.Errorf("%s: ground %v, want the shape of the plate %v", when, grounds[0], want)
					}
				}
				at := func(label string, dx float32) geom.Offset {
					t.Helper()
					n, ok := tt.FindRole(semantics.RoleRadio, label)
					if !ok {
						t.Fatalf("no %s:\n%s", label, tt.Dump())
					}
					return geom.Offset{X: n.Rect.X + dx, Y: n.Rect.Y + n.Rect.H/2}
				}
				hover := func(label string, dx float32) {
					t.Helper()
					tt.HoverAt(at(label, dx))
				}
				check("at rest", -1)
				hover("Two", 1)
				check("over Two", 1)
				hover("Three", -4)
				check("beside the face of Three", 2)
				hover("One", 1)
				check("over the chosen segment", -1)
				hover("Four", 1)
				check("over the disabled segment", -1)
				hover("Two", 1)
				tt.Unhover()
				check("after leaving", -1)
				hover("Two", 1)
				tt.TapAt(at("Two", 1))
				tt.HoverAt(at("Two", 1))
				inks = []geom.Color{c.Ink2, c.Ink, c.Ink2, c.Ink3}
				check("once Two is chosen under the pointer", -1)
			})
		}
	}
}

// The segments share the width of a control that is made wider than they need, and keep the width of
// the widest label otherwise.
func TestSegmentedControl_SegmentsShareTheWidth(t *testing.T) {
	plate := geom.Hex(0x00ff00)
	for _, tc := range []struct {
		width float32
		cross layout.CrossAxisAlignment
		wide  bool
	}{{600, layout.CrossStretch, true}, {600, layout.CrossStart, false}} {
		selected := 0
		tt := gowakutest.New(t, basic.Align{Alignment: layout.AlignTopLeft, Child: basic.SizedBox{Width: tc.width, Child: basic.Column{
			Cross: tc.cross, Children: []core.Widget{chooser{selected: &selected, control: control.SegmentedControl{
				Options: []string{"Overview", "Files", "Activity"}, Label: "Page", Style: control.SegmentedStyle{Plate: plate},
			}}},
		}}}, gowakutest.Options{})
		group, ok := tt.FindRole(semantics.RoleRadioGroup, "Page")
		if !ok {
			t.Fatalf("no group:\n%s", tt.Dump())
		}
		if wide := group.Rect.W == tc.width; wide != tc.wide {
			t.Fatalf("the control is %v wide in %v", group.Rect.W, tc.width)
		}
		const inset = 2
		segment := (group.Rect.W - 2*inset) / 3
		for i, label := range []string{"Overview", "Files", "Activity"} {
			left := group.Rect.X + inset + float32(i)*segment
			n, ok := tt.FindRole(semantics.RoleRadio, label)
			if !ok {
				t.Fatalf("no %s:\n%s", label, tt.Dump())
			}
			if at := n.Rect.X + n.Rect.W/2; geom.Abs32(at-(left+segment/2)) > 0.01 {
				t.Errorf("%s is centered at %v, want %v", label, at, left+segment/2)
			}
			// A press at the far end of the segment chooses it, and the plate fills it.
			tt.TapAt(geom.Offset{X: left + segment - 1, Y: group.Rect.Y + group.Rect.H/2})
			tt.Settle()
			if selected != i {
				t.Fatalf("a press at the end of %s chose %d", label, selected)
			}
			found := false
			for _, op := range wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600}) {
				if op.Kind == paint.OpRRect && op.Color == plate {
					found = true
					if r := op.RRect.Rect; geom.Abs32(r.X-left) > 0.01 || geom.Abs32(r.W-segment) > 0.01 {
						t.Errorf("the plate of %s is %v wide at %v, want %v at %v", label, r.W, r.X, segment, left)
					}
				}
			}
			if !found {
				t.Errorf("no plate under %s", label)
			}
		}
	}
}

// underlineLine returns the one line an underlined control draws, if it has one.
func underlineLine(ops []paint.Op) (paint.Op, bool) {
	for _, op := range ops {
		if op.Kind == paint.OpRRect && geom.Abs32(op.RRect.Rect.H-2) < 0.01 {
			return op, true
		}
	}
	return paint.Op{}, false
}

// findRadio finds the radio node named label in tree.
func findRadio(t *testing.T, tree *core.Tree, label string) *semantics.Node {
	t.Helper()
	var found *semantics.Node
	tree.Semantics().Walk(func(n *semantics.Node) bool {
		if n.Role == semantics.RoleRadio && n.Label == label {
			found = n
			return false
		}
		return true
	})
	if found == nil {
		t.Fatalf("no radio named %q", label)
	}
	return found
}

// The underline look has only the labels and a two-pixel line at the bottom of
// the chosen segment, in the accent ink unless Style.UnderlineColor names one.
func TestSegmentedControl_UnderlineLook(t *testing.T) {
	track := geom.Hex(0xff00ff)
	plate := geom.Hex(0x00ff00)
	border := geom.Hex(0x0000ff)
	custom := geom.Hex(0x123456)
	tests := []struct {
		name      string
		dark      bool
		color     geom.Color
		wantColor geom.Color
	}{
		{"light accent", false, geom.Color{}, theme.Default().Light.Color.AccentInk},
		{"dark accent", true, geom.Color{}, theme.Default().Dark.Color.AccentInk},
		{"custom color", false, custom, custom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			th := theme.Default().Light
			if tc.dark {
				th = theme.Default().Dark
			}
			style := control.SegmentedStyle{
				Underline: true, UnderlineColor: tc.color,
				Track: track, Plate: plate, Border: border,
			}
			tt := gowakutest.New(t, basic.Align{Alignment: layout.AlignTopLeft, Child: control.SegmentedControl{
				Options: []string{"One", "Two", "Three"}, Selected: 1, Label: "Pick",
				OnChange: func(int) {}, Style: style,
			}}, gowakutest.Options{Dark: tc.dark})
			group, ok := tt.FindRole(semantics.RoleRadioGroup, "Pick")
			if !ok {
				t.Fatalf("no group:\n%s", tt.Dump())
			}
			ops := wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600})
			var lines []paint.Op
			for _, op := range ops {
				if op.Kind == paint.OpShadow {
					t.Errorf("the underline look draws a shadow: %+v", op)
				}
				if op.Kind == paint.OpRRect {
					lines = append(lines, op)
				}
			}
			if len(lines) != 1 {
				t.Fatalf("the underline look draws %d rounded boxes, want the line alone: %+v", len(lines), lines)
			}
			line := lines[0]
			const inset = 2
			segment := (group.Rect.W - 2*inset) / 3
			want := geom.Rect{
				X: group.Rect.X + inset + segment,
				Y: group.Rect.Y + group.Rect.H - 2,
				W: segment, H: 2,
			}
			if !wtest.NearRect(line.RRect.Rect, want) {
				t.Errorf("the line is %+v, want %+v", line.RRect.Rect, want)
			}
			if line.RRect != (geom.RRect{Rect: want}) {
				t.Errorf("the line is not a square-cornered rectangle of %+v: %+v", want, line.RRect)
			}
			if line.Color != tc.wantColor {
				t.Errorf("the line is %v, want %v", line.Color, tc.wantColor)
			}
			inks := segmentInks(tt)
			wantInks := []geom.Color{th.Color.Ink2, th.Color.Ink, th.Color.Ink2}
			if !slices.Equal(inks, wantInks) {
				t.Errorf("inks %v, want %v", inks, wantInks)
			}
		})
	}
}

// Hovering a segment of the underline look darkens its label, without drawing
// a ground; the chosen and disabled segments do not react.
func TestSegmentedControl_UnderlineHoverDarkensTheLabel(t *testing.T) {
	selected := 0
	tt := gowakutest.New(t, basic.Align{Alignment: layout.AlignTopLeft, Child: chooser{
		selected: &selected,
		control: control.SegmentedControl{
			Segments: []control.Segment{{Label: "One"}, {Label: "Two"}, {Label: "Three"}, {Label: "Four", Disabled: true}},
			Style:    control.SegmentedStyle{Underline: true},
		},
	}}, gowakutest.Options{})
	c := theme.Default().Light.Color
	rest := []geom.Color{c.Ink, c.Ink2, c.Ink2, c.Ink3}
	at := func(label string) geom.Offset {
		n := findRadio(t, tt.Tree(), label)
		return geom.Offset{X: n.Rect.X + n.Rect.W/2, Y: n.Rect.Y + n.Rect.H/2}
	}
	if got := segmentInks(tt); !slices.Equal(got, rest) {
		t.Fatalf("at rest: inks %v, want %v", got, rest)
	}
	tt.HoverAt(at("Two"))
	if got, want := segmentInks(tt), []geom.Color{c.Ink, c.Ink, c.Ink2, c.Ink3}; !slices.Equal(got, want) {
		t.Errorf("over Two: inks %v, want %v", got, want)
	}
	rrects := 0
	for _, op := range wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600}) {
		if op.Kind == paint.OpRRect {
			rrects++
		}
	}
	if rrects != 1 {
		t.Errorf("hover drew %d rounded boxes, want the line alone:\n%s", rrects, tt.Dump())
	}
	tt.HoverAt(at("One"))
	if got := segmentInks(tt); !slices.Equal(got, rest) {
		t.Errorf("over the chosen segment: inks %v, want %v", got, rest)
	}
	tt.HoverAt(at("Four"))
	if got := segmentInks(tt); !slices.Equal(got, rest) {
		t.Errorf("over the disabled segment: inks %v, want %v", got, rest)
	}
	tt.Unhover()
	if got := segmentInks(tt); !slices.Equal(got, rest) {
		t.Errorf("after leaving: inks %v, want %v", got, rest)
	}
}

// Without OnChange the underline follows KeepPlate.
func TestSegmentedControl_UnderlineKeepPlate(t *testing.T) {
	color := geom.Hex(0x00ff00)
	for _, keep := range []bool{true, false} {
		t.Run(fmt.Sprintf("KeepPlate %v", keep), func(t *testing.T) {
			tt := mountSegmented(t, control.SegmentedControl{
				Options: []string{"One", "Two"}, Selected: 1, Label: "Pick",
				Style: control.SegmentedStyle{Underline: true, UnderlineColor: color, KeepPlate: keep},
			})
			two, ok := tt.FindRole(semantics.RoleRadio, "Two")
			if !ok || two.State&semantics.Selected == 0 {
				t.Fatalf("Two is not shown as selected:\n%s", tt.Dump())
			}
			ops := wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600})
			line, ok := underlineLine(ops)
			if ok != keep {
				t.Fatalf("KeepPlate %v: line present %v", keep, ok)
			}
			if keep && line.Color != color {
				t.Errorf("the line is %v, want %v", line.Color, color)
			}
			for _, op := range ops {
				if op.Kind == paint.OpRRect && !keep {
					t.Errorf("a disabled underlined control without KeepPlate drew %+v", op)
				}
			}
		})
	}
}

// A taller parent makes the segments fill the height; the labels stay in the
// middle and the line stays at the bottom.
func TestSegmentedControl_UnderlineFillsTheHeight(t *testing.T) {
	tt := gowakutest.New(t, basic.Align{Alignment: layout.AlignTopLeft, Child: basic.SizedBox{
		Width: 240, Height: 80,
		Child: control.SegmentedControl{
			Options: []string{"One", "Two", "Three"}, Selected: 1, Label: "Pick",
			OnChange: func(int) {}, Style: control.SegmentedStyle{Underline: true},
		},
	}}, gowakutest.Options{})
	group, ok := tt.FindRole(semantics.RoleRadioGroup, "Pick")
	if !ok {
		t.Fatalf("no group:\n%s", tt.Dump())
	}
	if group.Rect.W != 240 || group.Rect.H != 80 {
		t.Fatalf("the group is %+v, want 240 by 80", group.Rect)
	}
	for _, label := range []string{"One", "Two", "Three"} {
		n := findRadio(t, tt.Tree(), label)
		if geom.Abs32(n.Rect.Y-group.Rect.Y) > 0.01 || geom.Abs32(n.Rect.H-group.Rect.H) > 0.01 {
			t.Errorf("the segment %s is %+v, want the full height of %+v", label, n.Rect, group.Rect)
		}
	}
	ops := wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600})
	line, ok := underlineLine(ops)
	if !ok {
		t.Fatal("no line")
	}
	if geom.Abs32(line.RRect.Rect.Y+line.RRect.Rect.H-(group.Rect.Y+group.Rect.H)) > 0.01 {
		t.Errorf("the line is at %+v, want the bottom of %+v", line.RRect.Rect, group.Rect)
	}
	for _, op := range ops {
		if op.Kind == paint.OpGlyphs {
			center := op.RRect.Rect.Y + op.RRect.Rect.H/2
			if geom.Abs32(center-(group.Rect.Y+group.Rect.H/2)) > 3 {
				t.Errorf("a label is centered at %v, want near %v", center, group.Rect.Y+group.Rect.H/2)
			}
		}
	}
}

// The underline slides on the spring, narrows under a press like the plate, and
// jumps to the choice at once under ReduceMotion.
func TestSegmentedControl_UnderlineSlidesAndPresses(t *testing.T) {
	selected := 0
	size := geom.Size{W: 400, H: 300}
	tree := wtest.TextTree(t, basic.Align{Alignment: layout.AlignTopLeft, Child: chooser{
		selected: &selected,
		control: control.SegmentedControl{
			Options: []string{"One", "Two", "Three"}, Label: "Pick",
			Style: control.SegmentedStyle{Underline: true},
		},
	}})
	line := func(t *testing.T) geom.Rect {
		t.Helper()
		op, ok := underlineLine(wtest.Ops(tree, size))
		if !ok {
			t.Fatal("no underline")
		}
		return op.RRect.Rect
	}
	start := line(t)
	three := findRadio(t, tree, "Three")
	wtest.Tap(tree, wtest.Center(three.Rect))
	wtest.Ops(tree, size)
	now := time.Second
	wtest.Advance(tree, size, &now, 24*time.Millisecond)
	mid := line(t)
	wtest.Settled(t, tree, size, &now)
	end := line(t)
	if selected != 2 {
		t.Fatalf("chose %d, want 2", selected)
	}
	if !(start.X < mid.X && mid.X != end.X) {
		t.Errorf("the line moves from %v to %v through %v", start.X, mid.X, end.X)
	}
	group := wtest.FindRole(tree.Semantics(), semantics.RoleRadioGroup)
	if group == nil {
		t.Fatal("no group")
	}
	const inset = 2
	segment := (group.Rect.W - 2*inset) / 3
	want := geom.Rect{X: group.Rect.X + inset + 2*segment, Y: group.Rect.Y + group.Rect.H - 2, W: segment, H: 2}
	if !wtest.NearRect(end, want) {
		t.Errorf("the line settles at %+v, want %+v", end, want)
	}
	// A press narrows the line around the middle of its segment.
	pos := geom.Offset{X: group.Rect.X + inset + 2.5*segment, Y: group.Rect.Y + group.Rect.H/2}
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Button: input.ButtonPrimary, Pos: pos})
	wtest.Advance(tree, size, &now, time.Second)
	pressed := line(t)
	if !(pressed.W < end.W) {
		t.Errorf("a press must narrow the line: %v then %v", end.W, pressed.W)
	}
	if geom.Abs32(pressed.W-end.W*0.95) > 0.1 {
		t.Errorf("the pressed line is %v wide, want %v", pressed.W, end.W*0.95)
	}
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Button: input.ButtonPrimary, Pos: pos})
	wtest.Advance(tree, size, &now, time.Second)
	if got := line(t); geom.Abs32(got.W-end.W) > 0.1 || geom.Abs32(got.X-end.X) > 0.1 {
		t.Errorf("the line returns to %+v, want %+v", got, end)
	}
}

func TestSegmentedControl_UnderlineReduceMotionJumps(t *testing.T) {
	selected := 0
	size := geom.Size{W: 400, H: 300}
	tree := wtest.TextTree(t, basic.MediaQuery{
		Data: basic.MediaQueryData{Scale: 1, ReduceMotion: true},
		Child: basic.Align{Alignment: layout.AlignTopLeft, Child: chooser{
			selected: &selected,
			control: control.SegmentedControl{
				Options: []string{"One", "Two", "Three"}, Label: "Pick",
				Style: control.SegmentedStyle{Underline: true},
			},
		}},
	})
	wtest.Ops(tree, size)
	two := findRadio(t, tree, "Two")
	wtest.Tap(tree, wtest.Center(two.Rect))
	op, ok := underlineLine(wtest.Ops(tree, size))
	if !ok {
		t.Fatal("no underline")
	}
	if selected != 1 {
		t.Fatalf("chose %d, want 1", selected)
	}
	group := wtest.FindRole(tree.Semantics(), semantics.RoleRadioGroup)
	if group == nil {
		t.Fatal("no group")
	}
	const inset = 2
	segment := (group.Rect.W - 2*inset) / 3
	wantX := group.Rect.X + inset + segment
	if geom.Abs32(op.RRect.Rect.X-wantX) > 0.01 {
		t.Errorf("under ReduceMotion the line is at %v, want %v at once", op.RRect.Rect.X, wantX)
	}
}

// The zero value of SegmentedStyle is still the ground and sliding plate.
func TestSegmentedControl_DefaultLookStaysThePlate(t *testing.T) {
	c := theme.Default().Light.Color
	tt := mountSegmented(t, control.SegmentedControl{
		Options: []string{"One", "Two", "Three"}, Selected: 1, Label: "Pick", OnChange: func(int) {},
	})
	group, ok := tt.FindRole(semantics.RoleRadioGroup, "Pick")
	if !ok {
		t.Fatalf("no group:\n%s", tt.Dump())
	}
	ops := wtest.Ops(tt.Tree(), geom.Size{W: 800, H: 600})
	var track, plate *paint.Op
	var shadows int
	for i := range ops {
		op := &ops[i]
		switch op.Kind {
		case paint.OpShadow:
			shadows++
		case paint.OpRRect:
			if op.RRect.Rect.H == 2 {
				t.Errorf("the default look drew an underline: %+v", op)
			}
			if op.Color == c.Fill && op.RRect.Rect.W == group.Rect.W {
				track = op
			}
			if op.Color == c.Card {
				plate = op
			}
		}
	}
	if track == nil || !wtest.NearRect(track.RRect.Rect, group.Rect) {
		t.Errorf("the ground is %+v, want %+v", track, group.Rect)
	}
	const inset = 2
	segment := (group.Rect.W - 2*inset) / 3
	wantPlate := geom.Rect{X: group.Rect.X + inset + segment, Y: group.Rect.Y + inset, W: segment, H: group.Rect.H - 2*inset}
	if plate == nil || !wtest.NearRect(plate.RRect.Rect, wantPlate) {
		t.Errorf("the plate is %+v, want %+v", plate, wantPlate)
	}
	if shadows == 0 {
		t.Error("the plate lost its shadow")
	}
	wantInks := []geom.Color{c.Ink2, c.Ink, c.Ink2}
	if got := segmentInks(tt); !slices.Equal(got, wantInks) {
		t.Errorf("inks %v, want %v", got, wantInks)
	}
}
