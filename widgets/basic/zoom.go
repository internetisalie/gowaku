package basic

import (
	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/layout"
)

// Zoom scales its child, text, icons, spacing and sizes together, as the zoom of
// a browser does. The child is laid out in a window 1/Factor the size and painted
// at Factor, so that a layout that reads the window sees the smaller one: a
// MediaQuery of the smaller Size sits above the child, and WindowSizeOf and
// MediaQueryOf give it. The pointer, the IME and assistive technology follow the
// scale, and so do the popups of an Overlay below the Zoom, which are drawn at
// the Factor, at the place of their target.
//
// Zoom takes the room it is given. A Factor of 0 or less counts as 1.
//
//	Zoom{Factor: 1.5, Child: Overlay{Child: app}}
type Zoom struct {
	core.StatelessBase
	// Factor is how many times larger the child is painted: 1.5 for 150 percent.
	Factor float32
	Child  core.Widget
}

// Build implements core.StatelessWidget.
func (z Zoom) Build(ctx core.BuildContext) core.Widget {
	f := z.Factor
	if f <= 0 {
		f = 1
	}
	mq := MediaQueryOf(ctx)
	mq.Size = geom.Size{W: mq.Size.W / f, H: mq.Size.H / f}
	return zoomView{factor: f, child: MediaQuery{Data: mq, Child: z.Child}}
}

// zoomView is the render widget of Zoom.
type zoomView struct {
	factor float32
	child  core.Widget
}

// Key implements core.Widget.
func (zoomView) Key() core.Key { return nil }

// CreateRenderObject implements core.RenderWidget.
func (z zoomView) CreateRenderObject() core.RenderObject {
	r := &renderZoom{}
	r.set(z.factor)
	return r
}

// UpdateRenderObject implements core.RenderWidget.
func (z zoomView) UpdateRenderObject(ro core.RenderObject) {
	if r := ro.(*renderZoom); r.factor != z.factor {
		r.set(z.factor)
		r.MarkNeedsLayout()
	}
}

// ChildWidget implements core.SingleChildWidget.
func (z zoomView) ChildWidget() core.Widget { return z.child }

// renderZoom lays its child out in constraints divided by the factor and takes
// the size they allowed, scaled back up. Painting and the mapping between the
// window and the child, which popups and the IME use, come from
// layout.RenderTransform, which follows the scale as a core.Transformer.
type renderZoom struct {
	layout.RenderTransform
	factor float32
}

func (r *renderZoom) set(f float32) {
	r.factor = f
	r.Transform = geom.Scaling(f, f)
}

// HitTest implements core.RenderObject. layout.RenderTransform bounds the
// position it maps back into the child's space by its own size, which is the
// child's size already scaled. Below 1 the child's space is wider than that, so
// the right and bottom of the window would take no pointer; the child's own size
// bounds it here.
func (r *renderZoom) HitTest(pos geom.Offset, result *core.HitTestResult) bool {
	if r.ChildCount() == 0 || r.factor <= 0 {
		return false
	}
	c := r.ChildAt(0)
	if h, hides := c.(core.Hider); hides && h.Hidden() {
		return false
	}
	local := geom.Offset{X: pos.X / r.factor, Y: pos.Y / r.factor}
	if !c.HitTest(local.Sub(c.Offset()), result) {
		return false
	}
	result.Path = append(result.Path, r)
	return true
}

// Layout implements core.RenderObject.
func (r *renderZoom) Layout(c geom.Constraints) geom.Size {
	if r.ChildCount() == 0 {
		return c.Constrain(geom.Size{})
	}
	f := r.factor
	child := r.ChildAt(0)
	sz := core.LayoutChild(child, geom.Constraints{MinW: c.MinW / f, MaxW: c.MaxW / f, MinH: c.MinH / f, MaxH: c.MaxH / f})
	child.SetOffset(geom.Offset{})
	return c.Constrain(geom.Size{W: sz.W * f, H: sz.H * f})
}
