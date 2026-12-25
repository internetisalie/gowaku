package core

import (
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/paint"
)

// ErrorBoundary contains a panic of what is below it, so that a part of the
// window whose code the application does not vouch for, such as a plug-in's
// panel, can fail without taking the window with it. While nothing panics it
// draws Child and changes nothing about it.
//
// It covers what the tree calls to draw: Build, InitState, DidUpdateWidget and
// Dispose of the states below it, also when one of them rebuilds on its own,
// and the Layout, Paint, HitTest and Semantics of the render objects. When one
// of them panics, the boundary drops everything below it, tells OnPanic once,
// and shows Fallback from then on. It does not try Child again by itself, also
// not when a rebuild hands it another one. To try again, give the boundary
// another key (see Keyed), which starts a new one.
//
// It does not cover callbacks, such as an OnPress, a ticker or a function sent
// through a Poster, nor goroutines, nor what Child shows elsewhere, such as an
// overlay entry. A panic of the Fallback goes to the next boundary above.
// What Go itself cannot recover from, such as a stack overflow, still ends the
// program.
//
// The nearest boundary above a panic contains it. Without one, a panic goes on
// to the application as it is. See docs/ADR/0168-error-boundary.md.
type ErrorBoundary struct {
	// Child is what the boundary protects. Nil draws nothing.
	Child Widget
	// Fallback returns what stands in the place of Child after p. Nil draws
	// nothing.
	Fallback func(p Panic) Widget
	// OnPanic hears of each panic the boundary contains, once, in the middle of
	// a frame. It may call the SetState of a State above the boundary. Without
	// it, the panic and its stack go to slog.
	OnPanic func(p Panic)
}

// Panic is a panic that an ErrorBoundary contained.
type Panic struct {
	// Value is what the code panicked with.
	Value any
	// Stack is the stack of the panic, as debug.Stack formats it.
	Stack []byte
}

// String returns the panic as the Go runtime prints its first line, without
// the stack.
func (p Panic) String() string { return fmt.Sprintf("panic: %v", p.Value) }

// Key implements Widget.
func (ErrorBoundary) Key() Key { return nil }

// CreateRenderObject implements RenderWidget.
func (ErrorBoundary) CreateRenderObject() RenderObject { return &renderErrorBoundary{} }

// UpdateRenderObject implements RenderWidget.
func (ErrorBoundary) UpdateRenderObject(RenderObject) {}

// ChildWidget implements SingleChildWidget.
func (b ErrorBoundary) ChildWidget() Widget { return b.Child }

// renderErrorBoundary holds the state of an ErrorBoundary, and takes the panics
// of the render objects below it.
type renderErrorBoundary struct {
	RenderBase
	el    *element
	child RenderObject
	// failed means that the fallback stands in the place of the child.
	failed bool
	// broken means that what failed is still below the boundary, where nothing
	// may touch it. The next Build drops it.
	broken bool
	panic  Panic
}

// HitTestSelf implements SelfHitTester. The boundary is hit only over its child.
func (*renderErrorBoundary) HitTestSelf(geom.Offset) bool { return false }

// SetChild implements SingleChildRenderObject.
func (r *renderErrorBoundary) SetChild(child RenderObject) { r.child = child }

// ChildCount implements RenderObject.
func (r *renderErrorBoundary) ChildCount() int {
	if r.child == nil || r.broken {
		return 0
	}
	return 1
}

// ChildAt implements RenderObject.
func (r *renderErrorBoundary) ChildAt(int) RenderObject { return r.child }

// Layout implements RenderObject.
func (r *renderErrorBoundary) Layout(c geom.Constraints) geom.Size {
	size := c.Constrain(geom.Size{})
	if r.ChildCount() > 0 {
		r.contain(func() { size = LayoutChild(r.child, c) })
	}
	return size
}

// Paint implements RenderObject. What the child drew before it panicked goes.
func (r *renderErrorBoundary) Paint(cv *paint.Canvas, off geom.Offset) {
	if r.ChildCount() == 0 {
		return
	}
	m := cv.Mark()
	r.contain(func() { r.child.Paint(cv, off) })
	if r.broken {
		cv.Rewind(m)
	}
}

// HitTest implements RenderObject.
func (r *renderErrorBoundary) HitTest(pos geom.Offset, res *HitTestResult) bool {
	hit, n := false, len(res.Path)
	r.contain(func() { hit = r.RenderBase.HitTest(pos, res) })
	if r.broken {
		res.Path = res.Path[:n]
		return false
	}
	return hit
}

// Semantics implements RenderObject. What the child described before it
// panicked goes.
func (r *renderErrorBoundary) Semantics(sb *SemanticsBuilder) {
	saved, top := *sb, sb.stack[len(sb.stack)-1]
	n := len(top.Children)
	r.contain(func() { r.RenderBase.Semantics(sb) })
	if r.broken {
		*sb = saved
		top.Children = top.Children[:n]
	}
}

// contain runs fn, which works on the child, and takes its panic. The panic of
// a fallback is for the next boundary above.
func (r *renderErrorBoundary) contain(fn func()) {
	if r.failed {
		fn()
		return
	}
	r.tree.contain(r, nil, nil, fn)
}

// update brings what is below the boundary up to date with its widget. It is
// updateRenderChildren for the element of a boundary.
func (r *renderErrorBoundary) update() {
	el := r.el
	w := el.widget.(ErrorBoundary)
	if !r.failed {
		r.contain(func() { el.child = el.tree.updateChild(el, el.child, w.Child) })
		if !r.failed {
			return
		}
	}
	if r.broken {
		if el.child != nil {
			el.child.discard()
			el.child = nil
		}
		r.broken = false
	}
	el.dirty = false
	var next Widget
	if w.Fallback != nil {
		next = w.Fallback(r.panic)
	}
	el.child = el.tree.updateChild(el, el.child, next)
}

// fail records that the child panicked, and asks for the Build that replaces it.
func (r *renderErrorBoundary) fail(p Panic) {
	r.failed, r.broken, r.panic = true, true, p
	if r.el.child != nil {
		r.el.child.quiet()
	}
	if !r.el.dirty {
		r.el.dirty = true
		r.tree.dirty = append(r.tree.dirty, r.el)
	}
	if on := r.el.widget.(ErrorBoundary).OnPanic; on != nil {
		on(p)
		return
	}
	slog.Error("gowaku: an ErrorBoundary contained a panic", "panic", p.Value, "stack", string(p.Stack))
}

// contain runs fn and gives its panic to a boundary: to r, or, if that is nil, to
// the nearest one above el or above ro that has not failed yet. Without one, the
// panic goes on.
func (t *Tree) contain(r *renderErrorBoundary, el *element, ro RenderObject, fn func()) {
	first := len(t.fresh)
	t.containing++
	done := false
	defer func() {
		t.containing--
		if !done {
			if r == nil {
				r = boundaryAbove(el, ro)
			}
			if r == nil {
				return
			}
			v := recover()
			if v == nil {
				return // runtime.Goexit, as from t.Fatal in a test
			}
			t.inBuild = false
			// Nothing else may point to the elements that fn made, as a parent
			// takes its children only once all of them are there.
			for i := len(t.fresh) - 1; i >= first; i-- {
				t.fresh[i].discardSelf()
			}
			r.fail(Panic{Value: v, Stack: debug.Stack()})
		}
		if t.containing == 0 {
			clear(t.fresh)
			t.fresh = t.fresh[:0]
		}
	}()
	fn()
	done = true
}

// boundaryAbove returns the nearest boundary above el, or else above ro, that has
// not failed.
func boundaryAbove(el *element, ro RenderObject) *renderErrorBoundary {
	if el != nil {
		for p := el.parent; p != nil; p = p.parent {
			if r := p.errorBoundary(); r != nil && !r.failed {
				return r
			}
		}
		return nil
	}
	for ; ro != nil; ro = ro.Parent() {
		if r, ok := ro.(*renderErrorBoundary); ok && !r.failed {
			return r
		}
	}
	return nil
}

// errorBoundary returns the render object of el if el is an ErrorBoundary.
func (el *element) errorBoundary() *renderErrorBoundary {
	r, _ := el.ro.(*renderErrorBoundary)
	return r
}

// quiet keeps the rest of the frame out of el and what is below it, after a
// panic there: no layout and no layer of it is due any more, and its layers,
// which the picture of the window can still hold, are empty.
func (el *element) quiet() {
	if el.ro != nil {
		b := el.ro.base()
		b.needsLayout = false
		if l := b.repaint; l != nil {
			b.repaint = nil
			l.layer.Begin()
			l.layer.End()
			l.cache.Invalidate()
		}
	}
	if el.child != nil {
		el.child.quiet()
	}
	for _, c := range el.children {
		c.quiet()
	}
}

// discard is unmount for a subtree that a panic left half done.
func (el *element) discard() {
	if el.child != nil {
		el.child.discard()
	}
	for _, c := range el.children {
		c.discard()
	}
	el.discardSelf()
}

// discardSelf takes el alone out of the tree, unless it already left.
func (el *element) discardSelf() {
	if !el.mounted {
		return
	}
	for _, d := range el.dependencies {
		delete(d.dependents, el)
	}
	if el.state != nil {
		el.disposeBroken()
		el.tree.stopTickersOf(el)
	}
	el.leave()
}

// disposeBroken disposes a state that may not have come to the end of its
// InitState, or that is what panicked. The boundary has told of the panic that
// matters, so another one goes to the log.
func (el *element) disposeBroken() {
	defer func() {
		if v := recover(); v != nil {
			slog.Warn("gowaku: a Dispose below a failed ErrorBoundary panicked too", "state", fmt.Sprintf("%T", el.state), "panic", v)
		}
	}()
	el.state.Dispose()
}
