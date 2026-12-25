package core

import (
	"strings"
	"testing"
	"time"

	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/semantics"
)

// faulty is a leaf that panics in the stage that *in names, and otherwise
// draws one rectangle.
type faulty struct{ in *string }

type renderFaulty struct {
	RenderBase
	in *string
}

func (faulty) Key() Key                           { return nil }
func (f faulty) CreateRenderObject() RenderObject { return &renderFaulty{in: f.in} }
func (faulty) UpdateRenderObject(RenderObject)    {}

func (r *renderFaulty) failIn(stage string) {
	if *r.in == stage {
		panic("boom in " + stage)
	}
}

func (r *renderFaulty) Layout(c geom.Constraints) geom.Size {
	r.failIn("layout")
	return c.Constrain(geom.Size{W: 10, H: 10})
}

func (r *renderFaulty) Paint(cv *paint.Canvas, off geom.Offset) {
	drawAt(cv, off)
	cv.Save()
	cv.ClipRRect(geom.RRect{Rect: geom.Rect{W: 5, H: 5}, TopLeft: 2})
	cv.PushOpacity(0.5)
	r.failIn("paint")
	cv.Restore()
}

func (r *renderFaulty) HitTest(pos geom.Offset, res *HitTestResult) bool {
	res.Path = append(res.Path, r)
	r.failIn("hit test")
	return true
}

func (r *renderFaulty) Semantics(sb *SemanticsBuilder) {
	sb.Open(semantics.Node{Role: semantics.RoleText, Label: "faulty"}, r.Size())
	r.failIn("semantics")
	sb.Close()
}

// said is a leaf that a screen reader hears.
type said struct{ leaf }

type renderSaid struct{ renderLeaf }

func (s said) CreateRenderObject() RenderObject {
	return &renderSaid{renderLeaf{name: s.name, w: s.w, h: s.h}}
}

func (said) UpdateRenderObject(RenderObject) {}

func (r *renderSaid) Semantics(sb *SemanticsBuilder) {
	sb.Open(semantics.Node{Role: semantics.RoleText, Label: r.name}, r.Size())
	sb.Close()
}

func drawAt(cv *paint.Canvas, off geom.Offset) {
	cv.DrawRRect(geom.RRect{Rect: geom.Rect{X: off.X, Y: off.Y, W: 10, H: 10}}, paint.Paint{Color: geom.Color{A: 1}})
}

// stage runs a State whose Build is build.
type stage struct {
	StatefulBase
	build   func(ctx BuildContext) Widget
	init    func(s *stageState)
	dispose func()
	out     **stageState
}

type stageState struct{ StateBase }

func (stage) CreateState() State { return &stageState{} }

func (s *stageState) InitState() {
	w := s.Widget().(stage)
	if w.out != nil {
		*w.out = s
	}
	if w.init != nil {
		w.init(s)
	}
}

func (s *stageState) Build(ctx BuildContext) Widget { return s.Widget().(stage).build(ctx) }

func (s *stageState) Dispose() {
	if d := s.Widget().(stage).dispose; d != nil {
		d()
	}
}

// watched is an ErrorBoundary around child that draws a text-like leaf called
// "fallback" after a panic and keeps what it heard in heard.
func watched(child Widget, heard *[]Panic) ErrorBoundary {
	return ErrorBoundary{
		Child:    child,
		Fallback: func(Panic) Widget { return leaf{name: "fallback", w: 20, h: 5} },
		OnPanic:  func(p Panic) { *heard = append(*heard, p) },
	}
}

// drawFrame runs a frame as the application does.
func drawFrame(tree *Tree, cv *paint.Canvas) {
	c := geom.Tight(geom.Size{W: 100, H: 100})
	tree.Build()
	tree.Layout(c)
	for tree.NeedsBuild() {
		tree.Build()
		tree.Layout(c)
	}
	tree.Repaint(cv)
}

func leafNames(ro RenderObject) []string {
	var out []string
	switch r := ro.(type) {
	case *renderLeaf:
		out = append(out, r.name)
	case *renderSaid:
		out = append(out, r.name)
	case *renderFaulty:
		out = append(out, "faulty")
	}
	for i := range ro.ChildCount() {
		out = append(out, leafNames(ro.ChildAt(i))...)
	}
	return out
}

func wantLeaves(t *testing.T, tree *Tree, want string) {
	t.Helper()
	if got := strings.Join(leafNames(tree.RootRenderObject()), " "); got != want {
		t.Errorf("the tree holds %q, want %q", got, want)
	}
}

func wantHeard(t *testing.T, heard []Panic, want ...string) {
	t.Helper()
	if len(heard) != len(want) {
		t.Fatalf("OnPanic heard %v, want %q", heard, want)
	}
	for i, p := range heard {
		if p.Value != want[i] {
			t.Errorf("OnPanic heard %v, want %q", p.Value, want[i])
		}
		if !strings.Contains(string(p.Stack), "errorboundary_test.go") {
			t.Errorf("the stack does not name where the panic came from:\n%s", p.Stack)
		}
	}
}

// painter records all of a list, which core's own list test widget does not.
type painter struct{ list }

type renderPainter struct{ renderList }

func (painter) CreateRenderObject() RenderObject { return &renderPainter{} }

func (r *renderPainter) Paint(cv *paint.Canvas, off geom.Offset) {
	drawAt(cv, off)
	for _, c := range r.children {
		c.Paint(cv, off.Add(c.Offset()))
	}
	drawAt(cv, off)
}

// tightBox is a box that paints its child.
type tightBox struct{ box }

type renderTightBox struct{ renderBox }

func (b tightBox) CreateRenderObject() RenderObject {
	return &renderTightBox{renderBox{tight: b.tight, size: b.size}}
}

func (tightBox) UpdateRenderObject(RenderObject) {}

func (r *renderTightBox) Paint(cv *paint.Canvas, off geom.Offset) { r.child.Paint(cv, off) }

func column(children ...Widget) Widget { return painter{list{children}} }

// A panic in the first Build, below states and a depender that were already
// mounted, leaves the rest of the tree, and takes what was mounted with it.
func TestErrorBoundary_FirstBuild(t *testing.T) {
	var heard []Panic
	disposed, ticks := 0, 0
	half := stage{
		init: func(s *stageState) {
			s.NewTicker(func(time.Duration) { ticks++ }).Start()
		},
		build: func(ctx BuildContext) Widget {
			DependOn[int](ctx)
			return leaf{name: "half", w: 1, h: 1}
		},
		dispose: func() { disposed++ },
	}
	bad := stage{build: func(BuildContext) Widget { panic("boom") }}
	number, root := 1, (*stageState)(nil)
	tree := NewTree(stage{out: &root, build: func(BuildContext) Widget {
		return Inherited[int]{Value: number, Child: column(
			leaf{name: "before", w: 1, h: 1}, watched(column(half, bad), &heard), leaf{name: "after", w: 1, h: 1})}
	}})
	cv := &paint.Canvas{}
	cv.Reset()
	drawFrame(tree, cv)
	wantHeard(t, heard, "boom")
	wantLeaves(t, tree, "before fallback after")
	if disposed != 1 {
		t.Errorf("the state mounted beside the panic was disposed %d times, want 1", disposed)
	}
	tree.Tick(0)
	if ticks != 0 || tree.Ticking() {
		t.Error("a ticker of the dropped subtree still runs")
	}
	root.SetState(func() { number++ })
	drawFrame(tree, cv)
	if len(tree.dirty) != 0 || tree.NeedsFrame() {
		t.Error("the tree does not come to rest")
	}
	wantHeard(t, heard, "boom")
}

// A State below the boundary that rebuilds on its own is covered as well, and
// one that fails halfway through a list of siblings.
func TestErrorBoundary_RebuildBelow(t *testing.T) {
	for name, next := range map[string]func() Widget{
		"build": func() Widget { panic("boom") },
		"siblings": func() Widget {
			return column(leaf{name: "x", w: 1, h: 1}, stage{build: func(BuildContext) Widget { panic("boom") }})
		},
		"deeper": func() Widget {
			return column(leaf{name: "b", w: 1, h: 1}, box{child: stage{build: func(BuildContext) Widget { panic("boom") }}})
		},
	} {
		t.Run(name, func(t *testing.T) {
			var heard []Panic
			var inner *stageState
			bad := false
			tree := NewTree(column(watched(column(stage{out: &inner, build: func(BuildContext) Widget {
				if bad {
					return next()
				}
				return column(leaf{name: "a", w: 1, h: 1}, leaf{name: "b", w: 1, h: 1})
			}}), &heard), leaf{name: "after", w: 1, h: 1}))
			cv := &paint.Canvas{}
			cv.Reset()
			drawFrame(tree, cv)
			wantLeaves(t, tree, "a b after")
			inner.SetState(func() { bad = true })
			drawFrame(tree, cv)
			wantHeard(t, heard, "boom")
			wantLeaves(t, tree, "fallback after")
			if inner.Mounted() {
				t.Error("the state that failed is still in the tree")
			}
			if tree.NeedsFrame() {
				t.Error("the tree does not come to rest")
			}
		})
	}
}

// Each stage of a render object is covered, also where the tree starts at a
// relayout or a repaint boundary below the ErrorBoundary.
func TestErrorBoundary_RenderObjects(t *testing.T) {
	for _, in := range []string{"layout", "paint", "hit test", "semantics"} {
		for shape, wrap := range map[string]func(Widget) Widget{
			"plain":    func(w Widget) Widget { return w },
			"relayout": func(w Widget) Widget { return tightBox{box{tight: true, size: geom.Size{W: 30, H: 30}, child: w}} },
			"layer":    func(w Widget) Widget { return boundaryWidget{w} },
		} {
			t.Run(in+"/"+shape, func(t *testing.T) {
				var heard []Panic
				stage := ""
				tree := NewTree(column(leaf{name: "before", w: 1, h: 1}, watched(wrap(faulty{&stage}), &heard), said{leaf{name: "after", w: 1, h: 1}}))
				cv := &paint.Canvas{}
				cv.Reset()
				drawFrame(tree, cv)
				wantLeaves(t, tree, "before faulty after")

				ro := faultyIn(tree.RootRenderObject())
				stage = in
				if in == "layout" {
					ro.MarkNeedsLayout()
				} else {
					ro.MarkNeedsPaint() // and nothing around the layer, if there is one
				}
				drawFrame(tree, cv)
				if in == "hit test" {
					for _, hit := range tree.HitTest(geom.Offset{X: 2, Y: 2}).Path {
						if hit == RenderObject(ro) {
							t.Error("what panicked is hit")
						}
					}
				}
				if in == "semantics" {
					if n := tree.Semantics(); len(n.Children) != 1 || n.Children[0].Label != "after" {
						t.Errorf("the semantics tree is %+v, want the leaf after the boundary alone", n)
					}
				}
				wantHeard(t, heard, "boom in "+in)
				if in == "paint" {
					wantBalanced(t, cv)
				}
				if !tree.NeedsFrame() && in != "layout" {
					t.Fatal("no frame is asked for to draw the fallback")
				}
				drawFrame(tree, cv)
				wantLeaves(t, tree, "before fallback after")
				wantBalanced(t, cv)
				for range 3 {
					tree.MarkNeedsPaint()
					drawFrame(tree, cv)
				}
				wantHeard(t, heard, "boom in "+in)
			})
		}
	}
}

// The rest of a frame does not reach what waits below the boundary for its own
// relayout or repaint, which can only panic as well.
func TestErrorBoundary_OnePanicEndsTheWorkBelow(t *testing.T) {
	for _, in := range []string{"layout", "paint"} {
		t.Run(in, func(t *testing.T) {
			var heard []Panic
			stage := ""
			part := func() Widget {
				return boundaryWidget{tightBox{box{tight: true, size: geom.Size{W: 30, H: 30}, child: faulty{&stage}}}}
			}
			tree := NewTree(column(watched(column(part(), part()), &heard)))
			cv := &paint.Canvas{}
			cv.Reset()
			drawFrame(tree, cv)
			stage = in
			var mark func(ro RenderObject)
			mark = func(ro RenderObject) {
				if r, ok := ro.(*renderFaulty); ok {
					if in == "layout" {
						r.MarkNeedsLayout()
					} else {
						r.MarkNeedsPaint()
					}
				}
				for i := range ro.ChildCount() {
					mark(ro.ChildAt(i))
				}
			}
			mark(tree.RootRenderObject())
			drawFrame(tree, cv)
			drawFrame(tree, cv)
			wantHeard(t, heard, "boom in "+in)
			wantLeaves(t, tree, "fallback")
		})
	}
}

func faultyIn(ro RenderObject) *renderFaulty {
	if r, ok := ro.(*renderFaulty); ok {
		return r
	}
	for i := range ro.ChildCount() {
		if r := faultyIn(ro.ChildAt(i)); r != nil {
			return r
		}
	}
	return nil
}

// wantBalanced fails unless the picture holds the two rectangles of the column
// and nothing of the part that panicked but an empty layer.
func wantBalanced(t *testing.T, cv *paint.Canvas) {
	t.Helper()
	rects := 0
	for _, op := range cv.DisplayList().Ops {
		switch {
		case op.Kind == paint.OpLayer && op.Layer.Empty():
		case op.Kind == paint.OpRRect && !op.Clipped && op.ClipLevel == 0 && op.Color.A == 1:
			rects++
		default:
			t.Errorf("the panic left %v in the picture", op.Kind)
		}
	}
	if rects != 2 {
		t.Errorf("the picture has %d rectangles, want the 2 around the boundary", rects)
	}
}

// A failed boundary keeps its fallback whatever child it is given, and another
// key starts again.
func TestErrorBoundary_TriesAgainOnlyWithAnotherKey(t *testing.T) {
	var heard []Panic
	var root *stageState
	key, bad, builds := 1, true, 0
	tree := NewTree(stage{out: &root, build: func(BuildContext) Widget {
		return column(Keyed(key, watched(stage{build: func(BuildContext) Widget {
			builds++
			if bad {
				panic("boom")
			}
			return leaf{name: "good", w: 1, h: 1}
		}}, &heard)))
	}})
	cv := &paint.Canvas{}
	cv.Reset()
	for range 3 {
		root.SetState(func() {})
		drawFrame(tree, cv)
	}
	if builds != 1 {
		t.Errorf("the child was built %d times, want 1", builds)
	}
	wantHeard(t, heard, "boom")
	bad = false
	root.SetState(func() {})
	drawFrame(tree, cv)
	wantLeaves(t, tree, "fallback")
	root.SetState(func() { key++ })
	drawFrame(tree, cv)
	wantLeaves(t, tree, "good")
	wantHeard(t, heard, "boom")
}

// The panic of a fallback, in Build or later, is for the boundary above.
func TestErrorBoundary_FallbackThatPanics(t *testing.T) {
	for _, in := range []string{"build", "layout", "paint"} {
		t.Run(in, func(t *testing.T) {
			var outer, inner []Panic
			b := watched(stage{build: func(BuildContext) Widget { panic("first") }}, &inner)
			b.Fallback = func(Panic) Widget {
				if in == "build" {
					panic("boom in build")
				}
				return faulty{&in}
			}
			tree := NewTree(column(watched(column(b), &outer)))
			cv := &paint.Canvas{}
			cv.Reset()
			drawFrame(tree, cv)
			drawFrame(tree, cv)
			wantHeard(t, inner, "first")
			wantHeard(t, outer, "boom in "+in)
			wantLeaves(t, tree, "fallback")
		})
	}
}

// OnPanic may change a state above the boundary, and an empty boundary and one
// without a Fallback take the smallest size.
func TestErrorBoundary_OnPanicSetsStateAbove(t *testing.T) {
	var root *stageState
	failed := false
	tree := NewTree(stage{out: &root, build: func(BuildContext) Widget {
		kids := []Widget{ErrorBoundary{}, ErrorBoundary{
			Child:   stage{build: func(BuildContext) Widget { panic("boom") }},
			OnPanic: func(Panic) { root.SetState(func() { failed = true }) },
		}}
		if failed {
			kids = append(kids, leaf{name: "told", w: 1, h: 1})
		}
		return column(kids...)
	}})
	cv := &paint.Canvas{}
	cv.Reset()
	drawFrame(tree, cv)
	wantLeaves(t, tree, "told")
	if tree.NeedsFrame() {
		t.Error("the tree does not come to rest")
	}
}

// Without a boundary above it, a panic reaches the application as it is.
func TestErrorBoundary_PanicOutsideGoesOn(t *testing.T) {
	var heard []Panic
	var root *stageState
	bad := false
	tree := NewTree(column(watched(leaf{name: "in", w: 1, h: 1}, &heard), stage{out: &root, build: func(BuildContext) Widget {
		if bad {
			panic("boom")
		}
		return leaf{name: "out", w: 1, h: 1}
	}}))
	root.SetState(func() { bad = true })
	defer func() {
		if v := recover(); v != "boom" {
			t.Errorf("recovered %v, want the panic itself", v)
		}
		wantHeard(t, heard)
	}()
	tree.Build()
	t.Error("the panic did not reach the caller of Build")
}

func TestErrorBoundary_FramesDoNotAllocate(t *testing.T) {
	stage := ""
	tree := NewTree(column(ErrorBoundary{Child: boundaryWidget{faulty{&stage}}}))
	cv := &paint.Canvas{}
	cv.Reset()
	drawFrame(tree, cv)
	ro := faultyIn(tree.RootRenderObject())
	if n := testing.AllocsPerRun(100, func() {
		ro.MarkNeedsLayout()
		tree.MarkNeedsPaint()
		drawFrame(tree, cv)
	}); n != 0 {
		t.Errorf("a frame allocates %v times", n)
	}
}
