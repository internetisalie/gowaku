package collection

import (
	"testing"

	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/internal/kit"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/semantics"
)

// widths returns the width of each column of Table.Columns, as the
// controller reports them, and where each header starts.
func widths(tree *core.Tree, ctrl *TableController, n int) (w, x []float32) {
	for i := range n {
		w = append(w, ctrl.ColumnWidth(i))
	}
	for _, h := range wtest.RolesOf(tree.Semantics(), semantics.RoleColumnHeader) {
		x = append(x, h.Rect.X)
	}
	return w, x
}

func sameWidths(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestDataTable_FillTakesTheRest(t *testing.T) {
	ctrl := &TableController{}
	var saved []float32
	cols := []TableColumn[track]{
		{Title: "Title", Width: 200, Text: func(t track) string { return t.title }},
		{Title: "Artist", Sizing: ColumnFill, MinWidth: 80, Text: func(t track) string { return t.artist }},
		{Title: "Plays", Width: 100, Text: func(t track) string { return t.plays }, Trailing: true},
	}
	tree := tableTree(t, Table[track]{Rows: tracks(10), Columns: cols, Controller: ctrl,
		OnColumnsChange: func() { saved = append(saved, ctrl.ColumnWidth(1)) }})
	horz := &tableOf(t, tree).c.horz

	steps := []struct {
		name  string
		width float32
		fill  float32
		// content is how wide the columns are, which scroll when they are
		// wider than the table.
		content float32
	}{
		{"残りを取る", 600, 300, 600},
		{"狭めると追う", 500, 200, 500},
		{"MinWidth より狭くはならず、横にスクロールする", 350, 80, 380},
		{"広げると追う", 600, 300, 600},
	}
	for _, st := range steps {
		wtest.Ops(tree, geom.Size{W: st.width, H: tableScreen.H})
		w, x := widths(tree, ctrl, 3)
		if w[1] != st.fill || w[0] != 0 || w[2] != 0 {
			t.Errorf("%s: widths %v, want the Fill column %v wide", st.name, w, st.fill)
		}
		if len(x) != 3 || x[2] != 200+st.fill {
			t.Errorf("%s: headers start at %v", st.name, x)
		}
		if horz.Metrics.Content != float64(st.content) || horz.Metrics.View != float64(st.width) {
			t.Errorf("%s: scrolls %v in %v, want %v", st.name, horz.Metrics.Content, horz.Metrics.View, st.content)
		}
	}

	// The user narrows Title: the Fill column takes what it leaves, and
	// OnColumnsChange already sees that.
	drag(tree, geom.Offset{X: 201, Y: 16}, geom.Offset{X: 151, Y: 16})
	if w, x := widths(tree, ctrl, 3); w[0] != 150 || w[1] != 350 || x[2] != 500 {
		t.Errorf("after the drag: widths %v, headers at %v", w, x)
	}
	if len(saved) != 1 || saved[0] != 350 {
		t.Errorf("OnColumnsChange saw %v", saved)
	}

	// A drag on the edge of the Fill column fixes it, and zero gives it its
	// sizing back. The edge follows the pointer while it is held.
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: geom.Offset{X: 500, Y: 16}})
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerMove, Pos: geom.Offset{X: 400, Y: 16}})
	wtest.Ops(tree, tableScreen)
	if _, x := widths(tree, ctrl, 3); len(x) != 3 || x[2] != 400 {
		t.Errorf("while the edge of the Fill column is dragged, headers start at %v", x)
	}
	tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: geom.Offset{X: 400, Y: 16}})
	wtest.Ops(tree, tableScreen)
	narrow := geom.Size{W: 450, H: tableScreen.H}
	wtest.Ops(tree, narrow)
	if w, _ := widths(tree, ctrl, 3); w[1] != 250 {
		t.Errorf("the dragged Fill column is %v wide", w[1])
	}
	ctrl.SetColumnWidth(1, 0)
	wtest.Ops(tree, narrow)
	if w, _ := widths(tree, ctrl, 3); w[1] != 200 {
		t.Errorf("given back its sizing, the Fill column is %v wide", w[1])
	}
	wtest.Ops(tree, tableScreen)
	if w, _ := widths(tree, ctrl, 3); w[1] != 350 {
		t.Errorf("given back its sizing, the Fill column does not follow the table: %v", w[1])
	}
}

func TestTableController_UserColumnWidth(t *testing.T) {
	cols := []TableColumn[track]{
		{Title: "Title", Width: 200, Text: func(t track) string { return t.title }},
		{Title: "Artist", Sizing: ColumnFill, Text: func(t track) string { return t.artist }},
		{Title: "Plays", Width: 100, Text: func(t track) string { return t.plays }},
	}
	ctrl := &TableController{}
	var saved []float32
	tree := tableTree(t, Table[track]{Rows: tracks(3), Columns: cols, Controller: ctrl,
		OnColumnsChange: func() {
			saved = saved[:0]
			for i := range cols {
				saved = append(saved, ctrl.UserColumnWidth(i))
			}
		}})
	drag(tree, geom.Offset{X: 201, Y: 16}, geom.Offset{X: 151, Y: 16})
	if !sameWidths(saved, []float32{150, 0, 0}) {
		t.Fatalf("saved %v, want only the width the user gave", saved)
	}

	// Restored on another controller, the Fill column still fills.
	again := &TableController{}
	for i, w := range saved {
		again.SetColumnWidth(i, w)
	}
	tree = tableTree(t, Table[track]{Rows: tracks(3), Columns: cols, Controller: again})
	for _, view := range []float32{600, 500} {
		wtest.Ops(tree, geom.Size{W: view, H: tableScreen.H})
		if w, _ := widths(tree, again, 3); w[0] != 150 || w[1] != view-250 {
			t.Errorf("in %v: widths %v, want the Fill column %v", view, w, view-250)
		}
	}
}

func TestDataTable_FillColumnsShare(t *testing.T) {
	text := func(t track) string { return t.title }
	for _, tc := range []struct {
		name  string
		title float32
		min   float32
		want  []float32
	}{
		{"等しく分ける", 100, 0, []float32{250, 250}},
		{"MinWidth の列が先に取る", 100, 300, []float32{200, 300}},
		{"最後の列が端数を取る", 100.5, 0, []float32{249, 250.5}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := &TableController{}
			tree := tableTree(t, Table[track]{Rows: tracks(3), Controller: ctrl, Columns: []TableColumn[track]{
				{Title: "Title", Width: tc.title, Text: text},
				{Title: "A", Sizing: ColumnFill, Text: text},
				{Title: "B", Sizing: ColumnFill, MinWidth: tc.min, Text: text},
			}})
			if w, _ := widths(tree, ctrl, 3); w[1] != tc.want[0] || w[2] != tc.want[1] {
				t.Errorf("widths %v, want %v", w, tc.want)
			}
		})
	}
}

// names are rows whose titles differ in width: the third is the widest of
// the rows in view, and the thirty-first the widest of all.
func names(n int) []track {
	rows := tracks(n)
	rows[2].title = "A longer title than the rest"
	rows[30].title = "A title far wider than any other title in the table"
	return rows
}

func TestDataTable_AutoFitsTheHeaderAndTheCellsInView(t *testing.T) {
	ctrl := &TableController{}
	// Room for a row more, which an append puts in the same slice.
	rows := append(make([]track, 0, 41), names(40)...)
	var state *wtest.SwapState
	tree := tableTree(t, wtest.Swap{State: &state, Build: func() core.Widget {
		return Table[track]{Rows: rows, Controller: ctrl, Columns: []TableColumn[track]{
			{Title: "Active", Sizing: ColumnAuto, Kind: CellCheck, Checked: func(t track) bool { return t.plays == "0" }},
			{Title: "Title", Sizing: ColumnAuto, Text: func(t track) string { return t.title }},
			{Title: "Rest", Sizing: ColumnFill, Text: func(t track) string { return t.artist }},
		}}
	}})
	r := tableOf(t, tree)
	// An Auto column is as wide as what it measures, padding included, in
	// whole pixels.
	pad := float32(2 * tablePadding)
	text := func(s string) float32 { return geom.Ceil32(r.layoutOf(s, styleCell).Size().W + pad) }
	active := geom.Ceil32(r.layoutOf("Active", styleHead).Size().W + pad)
	if active <= kit.CheckboxBox+pad || active <= tableColumnMin {
		t.Fatalf("the title must be wider than the box for the test: %v", active)
	}
	check := func(name string, title float32) {
		t.Helper()
		w, x := widths(tree, ctrl, 3)
		if want := []float32{active, title, tableScreen.W - active - title}; !sameWidths(w, want) {
			t.Errorf("%s: widths %v, want %v", name, w, want)
		}
		if len(x) != 3 || x[1] != active || x[2] != active+title {
			t.Errorf("%s: headers start at %v", name, x)
		}
	}

	inView := text(rows[2].title)
	check("見えている行だけを測る", inView)

	tableKey(tree, input.KeyTab, 0)
	tableKey(tree, input.KeyEnd, input.ModControl)
	widest := text(rows[30].title)
	check("スクロールで広い行が来ると広がる", widest)

	tableKey(tree, input.KeyHome, input.ModControl)
	check("スクロールで戻っても縮まない", widest)

	rows = append(rows, track{title: "Added"})
	state.SetState(func() {})
	wtest.Ops(tree, tableScreen)
	check("行を足しても縮まない", widest)

	rows = names(40)
	state.SetState(func() {})
	wtest.Ops(tree, tableScreen)
	check("Rows が替わると測り直す", inView)

	// A drag fixes the column; zero measures it again.
	edge := active + inView
	drag(tree, geom.Offset{X: edge, Y: 16}, geom.Offset{X: edge + 30, Y: 16})
	rows = append(names(40), track{title: "Another title"})
	state.SetState(func() {})
	wtest.Ops(tree, tableScreen)
	if w := ctrl.ColumnWidth(1); w != inView+30 {
		t.Errorf("the dragged Auto column is %v wide, want %v", w, inView+30)
	}
	ctrl.SetColumnWidth(1, 0)
	wtest.Ops(tree, tableScreen)
	check("幅を戻すと測り直す", inView)
}

func TestDataTable_AutoMeasuresRowCountRowsAgainWhenThereAreFewer(t *testing.T) {
	ctrl := &TableController{}
	data := names(41)
	count := 40
	var state *wtest.SwapState
	tree := tableTree(t, wtest.Swap{State: &state, Build: func() core.Widget {
		return Table[track]{RowCount: count, Row: func(i int) track { return data[i] }, Controller: ctrl,
			Columns: []TableColumn[track]{{Title: "Title", Sizing: ColumnAuto, Text: func(t track) string { return t.title }}}}
	}})
	r := tableOf(t, tree)
	text := func(s string) float32 { return geom.Ceil32(r.layoutOf(s, styleCell).Size().W + 2*tablePadding) }
	inView, widest := text(data[2].title), text(data[30].title)
	tableKey(tree, input.KeyTab, 0)
	tableKey(tree, input.KeyEnd, input.ModControl)
	tableKey(tree, input.KeyHome, input.ModControl)
	for _, st := range []struct {
		name  string
		count int
		want  float32
	}{
		{"スクロールで広がる", 40, widest},
		{"行が増えても縮まない", 41, widest},
		{"行が減ると測り直す", 35, inView},
	} {
		count = st.count
		state.SetState(func() {})
		wtest.Ops(tree, tableScreen)
		if w := ctrl.ColumnWidth(0); w != st.want {
			t.Errorf("%s: %v wide, want %v", st.name, w, st.want)
		}
	}
}

func TestDataTable_AutoWidgetsFollowAnInPlaceSort(t *testing.T) {
	ctrl := &TableController{}
	rows := tracks(30)
	for i := range rows {
		rows[i].title = "Row"
	}
	rows[20].title = "a title of thirty characters.."
	var state *wtest.SwapState
	tree := tableTree(t, wtest.Swap{State: &state, Build: func() core.Widget {
		return Table[track]{Rows: rows, Controller: ctrl, Columns: []TableColumn[track]{
			{Title: "W", Sizing: ColumnAuto, Kind: CellWidget, Widget: func(t track) core.Widget {
				return basic.SizedBox{Width: float32(10 * len(t.title)), Height: 10}
			}},
			{Title: "Rest", Sizing: ColumnFill},
		}}
	}})
	want := func(chars int) float32 { return float32(10*chars) + 2*tablePadding }
	if w := ctrl.ColumnWidth(0); w != want(len("Row")) {
		t.Fatalf("before the sort: %v wide, want %v", w, want(len("Row")))
	}
	// Sorted in place: the same slice, the wide row now first.
	rows[0], rows[20] = rows[20], rows[0]
	state.SetState(func() {})
	wtest.Ops(tree, tableScreen)
	wtest.Ops(tree, tableScreen)
	if w := ctrl.ColumnWidth(0); w != want(30) {
		t.Errorf("after the sort: %v wide, want %v", w, want(30))
	}
}

func TestDataTable_AutoBarIsAsWideAsItPaints(t *testing.T) {
	ctrl := &TableController{}
	label := "Downloading"
	tree := tableTree(t, Table[track]{Rows: tracks(3), Controller: ctrl, Columns: []TableColumn[track]{
		{Title: "", Sizing: ColumnAuto, Kind: CellProgress,
			Value: func(track) float32 { return 0.5 }, Text: func(track) string { return label }},
		{Title: "Rest", Sizing: ColumnFill},
	}})
	r := tableOf(t, tree)
	if r.layoutOf(label, styleCell).Size().W <= tableBarLabel {
		t.Fatalf("the text must be wider than the room for it for the test")
	}
	// The bar keeps its 44 and the text its 44, as paintRow draws them.
	want := float32(tableBarLabel + tableKindGap + tableBarLabel + 2*tablePadding)
	if w := ctrl.ColumnWidth(0); w != want {
		t.Errorf("the Auto bar column is %v wide, want %v", w, want)
	}
}

func TestColumnSizing_String(t *testing.T) {
	for s, want := range map[ColumnSizing]string{ColumnFixed: "fixed", ColumnAuto: "auto", ColumnFill: "fill"} {
		if got := s.String(); got != want {
			t.Errorf("%d: %q, want %q", s, got, want)
		}
	}
}
