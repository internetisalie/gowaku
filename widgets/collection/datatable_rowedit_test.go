package collection

import (
	"slices"
	"strings"
	"testing"

	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/field"
	"github.com/bankai-tensei/gowaku/widgets/interact"
	"github.com/bankai-tensei/gowaku/widgets/internal/wtest"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/semantics"
)

// rowEditLog is what the callbacks of a table that edits rows heard, and
// whether they refuse.
type rowEditLog struct {
	edits                 []TableEdit
	cancels               []TableCancel
	oldCancels            int
	rowCommits, rowCancel []int
	checks                []int
	sorts                 []TableSort
	filters               []TableFilter
	refuseCell, refuseRow bool
}

// rowEditTable shows ten tracks with OnRowCommit and OnRowCancel, and a Fav
// column of check boxes after Plays: Title is from 0 to 200, Artist (not
// editable) to 360, Plays to 460 and Fav to 560.
func rowEditTable(t *testing.T, ctrl *TableController, log *rowEditLog) *core.Tree {
	t.Helper()
	return rowEditTableIn(t, ctrl, log, func(w core.Widget) core.Widget { return w })
}

// rowEditTableIn is rowEditTable inside what wrap puts around it.
func rowEditTableIn(t *testing.T, ctrl *TableController, log *rowEditLog, wrap func(core.Widget) core.Widget) *core.Tree {
	t.Helper()
	cols := append(trackColumns(), TableColumn[track]{Title: "Fav", Width: 100, Kind: CellCheck,
		Checked: func(track) bool { return false }, OnCheck: func(row int, _ bool) { log.checks = append(log.checks, row) }})
	return tableTree(t, wrap(Table[track]{Rows: tracks(10), Columns: cols, Controller: ctrl,
		OnCommit: func(e TableEdit) bool {
			log.edits = append(log.edits, e)
			return !log.refuseCell
		},
		OnCancel:     func(int, int) { log.oldCancels++ },
		OnCancelEdit: func(e TableCancel) { log.cancels = append(log.cancels, e) },
		OnRowCommit: func(row int) bool {
			log.rowCommits = append(log.rowCommits, row)
			return !log.refuseRow
		},
		OnRowCancel: func(row int) { log.rowCancel = append(log.rowCancel, row) },
		OnSort:      func(s TableSort) { log.sorts = append(log.sorts, s) },
		OnFilter:    func(_ int, f TableFilter) { log.filters = append(log.filters, f) },
	}))
}

// inDialog puts the table in a Focus that takes the keyboard, as
// overlay.ShowDialog puts its content: a press that passes over the table
// gives the keyboard to the dialog.
func inDialog(w core.Widget) core.Widget {
	return interact.Focus{Enabled: true, Autofocus: true, OnKey: func(*core.KeyEvent) bool { return false }, Child: w}
}

// cellAt returns a point in the cell of row r at x, while the table is at the
// top.
func cellAt(r int, x float32) geom.Offset { return geom.Offset{X: x, Y: rowPos(r).Y} }

// The x of a point in each column of rowEditTable, and on the box of Fav.
const (
	xTitle  = 50
	xArtist = 280
	xPlays  = 400
	xFav    = 540
	xBox    = 460 + tablePadding + 4
)

// below is a point under the table, which takes the keyboard away from it.
var below = geom.Offset{X: 50, Y: tableTestHeight + 20}

// away presses below the table and runs the next two frames: the table
// settles at the start of the first that the keyboard left, and ends the row
// edit at the start of the second, after the rows of the first build.
func away(tree *core.Tree, now *uint32) {
	clickAt(tree, below, 0, now)
	frame(tree)
	frame(tree)
}

// favColumns are trackColumns and a Fav column of check boxes, as in
// rowEditTable.
func favColumns() []TableColumn[track] {
	return append(trackColumns(), TableColumn[track]{Title: "Fav", Width: 100, Kind: CellCheck,
		Checked: func(track) bool { return false }, OnCheck: func(int, bool) {}})
}

func editorOf(tree *core.Tree) *semantics.Node {
	return wtest.FindRole(tree.Semantics(), semantics.RoleTextField)
}

func editingRow(ctrl *TableController) int {
	if r, ok := ctrl.EditingRow(); ok {
		return r
	}
	return -1
}

// frame runs the start of the next frame and lays out and paints.
func frame(tree *core.Tree) {
	tree.Tick(0)
	wtest.Ops(tree, tableScreen)
}

// doubleClickAt presses twice at pos, close enough in time to pair up.
func doubleClickAt(tree *core.Tree, pos geom.Offset, now *uint32) {
	*now += 1000
	for range 2 {
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: pos, Time: *now})
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: pos, Time: *now})
	}
	wtest.Ops(tree, tableScreen)
}

// settle runs frames until the posted work of the table has run out, as a
// window does after a click: a check of whether the keyboard left the table
// sees the focus as the click left it, before any later input.
func settle(tree *core.Tree) {
	for range 4 {
		frame(tree)
	}
}

func TestDataTable_ClickInTheRowKeepsTheRowEdit(t *testing.T) {
	for _, c := range []struct {
		name string
		x    float32
	}{
		{"text cell", xArtist},
		{"editable cell", xPlays},
		{"check box", xBox},
	} {
		t.Run(c.name, func(t *testing.T) {
			ctrl := &TableController{}
			var log rowEditLog
			tree := rowEditTable(t, ctrl, &log)
			var now uint32
			clickAt(tree, cellAt(1, xTitle), 0, &now)
			tableKey(tree, input.KeyF2, 0)
			tree.DispatchText("!")
			settle(tree)
			clickAt(tree, cellAt(1, c.x), 0, &now)
			settle(tree)
			if r, ok := ctrl.EditingRow(); !ok || r != 1 || len(log.rowCommits) != 0 {
				t.Fatalf("after the click: row edit on %d (%v), row commits %v", r, ok, log.rowCommits)
			}
			if row, _ := ctrl.FocusedCell(); row != 1 || tree.Focused() == nil {
				t.Errorf("after the click: focus on row %d, the keyboard on %v", row, tree.Focused())
			}
			tableKey(tree, input.KeyDown, 0)
			if !slices.Equal(log.rowCommits, []int{1}) {
				t.Errorf("leaving the row: row commits %v", log.rowCommits)
			}
		})
	}
}

func TestDataTable_ClickInTheRowKeepsTheRowEditInADialog(t *testing.T) {
	for _, c := range []struct {
		name string
		x    float32
	}{
		{"text cell", xArtist},
		{"editable cell", xPlays},
		{"check box", xBox},
	} {
		t.Run(c.name, func(t *testing.T) {
			ctrl := &TableController{}
			var log rowEditLog
			tree := rowEditTableIn(t, ctrl, &log, inDialog)
			var now uint32
			// A button outside the table, such as Add, opens the editor of a
			// row while the dialog has the keyboard.
			ctrl.EditCell(1, 0)
			settle(tree)
			if r := editingRow(ctrl); r != 1 || editorOf(tree) == nil {
				t.Fatalf("EditCell opened the edit of row %d, editor %v", r, editorOf(tree))
			}
			tree.DispatchText("!")
			settle(tree)
			clickAt(tree, cellAt(1, c.x), 0, &now)
			settle(tree)
			if r, ok := ctrl.EditingRow(); !ok || r != 1 || len(log.rowCommits) != 0 {
				t.Fatalf("after the click: row edit on %d (%v), row commits %v", r, ok, log.rowCommits)
			}
			tableKey(tree, input.KeyDown, 0)
			if !slices.Equal(log.rowCommits, []int{1}) {
				t.Errorf("leaving the row: row commits %v", log.rowCommits)
			}
		})
	}
}

func TestDataTable_ClickInADialogTakesTheKeyboard(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTableIn(t, ctrl, &log, inDialog)
	var now uint32
	clickAt(tree, cellAt(2, xTitle), 0, &now)
	settle(tree)
	tableKey(tree, input.KeyDown, 0)
	if row, _ := ctrl.FocusedCell(); row != 3 {
		t.Errorf("Down after the click: focus on row %d", row)
	}
}

func TestDataTable_RefusedClickKeepsTheEditorsKeyboard(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	clickAt(tree, cellAt(1, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	settle(tree)
	log.refuseCell = true
	clickAt(tree, cellAt(3, xTitle), 0, &now)
	settle(tree)
	if editorOf(tree) == nil || editingRow(ctrl) != 1 || len(log.cancels) != 0 {
		t.Fatalf("after the refused click: editor %v, row edit on %d, cancels %v", editorOf(tree), editingRow(ctrl), log.cancels)
	}
}

func TestDataTable_PressTakesTheKeyboardToTheCell(t *testing.T) {
	tree := tableTree(t, Table[track]{Rows: tracks(2), Columns: trackColumns()})
	var now uint32
	clickAt(tree, cellAt(0, xTitle), 0, &now)
	settle(tree)
	// Below the rows, the press changes nothing in the table.
	clickAt(tree, cellAt(5, xTitle), 0, &now)
	settle(tree)
	if _, ok := tree.Focused().(*renderTableCell); !ok {
		t.Fatalf("after a press below the rows the keyboard is on %T", tree.Focused())
	}
	// The table is one stop of Tab: Shift+Tab leaves the cell for none of
	// the table's own objects.
	tableKey(tree, input.KeyTab, input.ModShift)
	if _, ok := tree.Focused().(*renderTable); ok {
		t.Errorf("Shift+Tab after the press stopped on the table")
	}
}

func TestDataTable_TabBeforeTheFrameOfAPressPassesTheTable(t *testing.T) {
	for _, c := range []struct {
		name   string
		button input.Button
		mods   input.Modifiers
		// past says the key goes past the table, to the Focus after it.
		past bool
	}{
		{"Tab after a press the table took", input.ButtonPrimary, 0, true},
		{"Shift+Tab after a press the table took", input.ButtonPrimary, input.ModShift, true},
		// The table did not take the keyboard for the press it passed on, so
		// it is no stop of Tab.
		{"Tab after a secondary press the table passed on", input.ButtonSecondary, 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			tree := tableTree(t, basic.Column{Children: []core.Widget{
				basic.Expanded{Child: Table[track]{Rows: tracks(10), Columns: trackColumns()}},
				basic.SizedBox{Width: 20, Height: 20, Child: interact.Focus{Enabled: true, Child: basic.SizedBox{Width: 20, Height: 20}}},
			}})
			var now uint32
			clickAt(tree, cellAt(1, xTitle), 0, &now)
			settle(tree)
			// The Tab comes before the frame after the press, as input queued
			// while the window is busy does.
			now += 1000
			pos := cellAt(4, xArtist)
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: pos, Button: c.button, Time: now})
			tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: pos, Button: c.button, Time: now})
			tree.DispatchKey(core.KeyEvent{Key: input.KeyTab, Modifiers: c.mods})
			if _, ok := tree.Focused().(*renderTable); ok {
				t.Fatalf("the keyboard stopped on the table")
			}
			if _, ok := tree.Focused().(*layout.RenderFocus); c.past && !ok {
				t.Errorf("the keyboard on %T, not on the Focus after the table", tree.Focused())
			}
		})
	}
}

// withField puts the table in a dialog above a field of its own, Outside, at
// out, whose text goes to typed when typed is not nil: a press there gives
// the field the keyboard.
func withField(typed *string) func(core.Widget) core.Widget {
	return func(w core.Widget) core.Widget {
		return inDialog(basic.Column{Children: []core.Widget{
			basic.Expanded{Child: w},
			basic.SizedBox{Height: 2 * tableRowHeight, Child: field.Input{Label: "Outside", OnChange: func(s string) {
				if typed != nil {
					*typed = s
				}
			}}},
		}})
	}
}

// out is a point of the field of withField.
var out = geom.Offset{X: 50, Y: tableTestHeight - tableRowHeight}

// fieldText is the text of the text field labelled label, and whether there
// is one.
func fieldText(tree *core.Tree, label string) (string, bool) {
	var got *semantics.Node
	tree.Semantics().Walk(func(n *semantics.Node) bool {
		if n.Role == semantics.RoleTextField && n.Label == label {
			got = n
		}
		return got == nil
	})
	if got == nil {
		return "", false
	}
	return got.Value, true
}

// typedText is the text of the editor of a Title cell that is open, or ""
// with none.
func typedText(tree *core.Tree) string {
	s, _ := fieldText(tree, "Title")
	return s
}

func TestDataTable_RefusedCellKeepsItsTextOnAClick(t *testing.T) {
	for _, c := range []struct {
		name string
		at   geom.Offset
	}{
		{"another row", cellAt(3, xTitle)},
		{"another cell of the row", cellAt(1, xPlays)},
		{"a box of another row", cellAt(3, xBox)},
	} {
		t.Run(c.name, func(t *testing.T) {
			ctrl := &TableController{}
			var log rowEditLog
			tree := rowEditTableIn(t, ctrl, &log, withField(nil))
			var now uint32
			clickAt(tree, cellAt(1, xTitle), 0, &now)
			settle(tree)
			tableKey(tree, input.KeyF2, 0)
			tree.DispatchText("!")
			settle(tree)
			log.refuseCell = true
			clickAt(tree, c.at, 0, &now)
			settle(tree)
			if got := typedText(tree); got != "Track 1!" || editingRow(ctrl) != 1 || len(log.cancels) != 0 || len(log.rowCommits) != 0 {
				t.Fatalf("after the refused click: editor %q, row edit on %d, cancels %v, row commits %v", got, editingRow(ctrl), log.cancels, log.rowCommits)
			}
			// The click asked OnCommit once; the keyboard passing through the
			// dialog did not ask again.
			if len(log.edits) != 1 {
				t.Errorf("after the refused click: OnCommit asked %v", log.edits)
			}
			if row, col := ctrl.FocusedCell(); row != 1 || col != 0 || !ctrl.IsSelected(1) || ctrl.IsSelected(3) {
				t.Errorf("after the refused click: focus on %d, %d, selected %v", row, col, ctrl.Selection())
			}
			// The editor has the keyboard: typing adds to its text.
			tree.DispatchText("?")
			settle(tree)
			if got := typedText(tree); got != "Track 1!?" {
				t.Errorf("typed after the refused click: editor %q, the keyboard on %T", got, tree.Focused())
			}
		})
	}
}

func TestDataTable_RefusedCellIsKeptAsTheKeyboardLeaves(t *testing.T) {
	var outside string
	for _, c := range []struct {
		name string
		wrap func(core.Widget) core.Widget
		at   geom.Offset
	}{
		{"in a dialog", withField(&outside), out},
		{"alone", func(w core.Widget) core.Widget { return w }, below},
	} {
		open := func(t *testing.T) (*core.Tree, *TableController, *rowEditLog) {
			ctrl := &TableController{}
			log := &rowEditLog{}
			outside = ""
			tree := rowEditTableIn(t, ctrl, log, c.wrap)
			var now uint32
			clickAt(tree, cellAt(2, xTitle), 0, &now)
			settle(tree)
			tableKey(tree, input.KeyF2, 0)
			tree.DispatchText("!")
			settle(tree)
			log.refuseCell = true
			clickAt(tree, c.at, 0, &now)
			settle(tree)
			if got := typedText(tree); got != "Track 2!" || editingRow(ctrl) != 2 || len(log.cancels) != 0 || log.oldCancels != 0 || len(log.rowCommits) != 0 {
				t.Fatalf("the keyboard left: editor %q, row edit on %d, cancels %v, row commits %v", got, editingRow(ctrl), log.cancels, log.rowCommits)
			}
			if len(log.edits) != 1 {
				t.Fatalf("the keyboard left: OnCommit asked %v", log.edits)
			}
			if c.at == out {
				// The field outside took the keyboard.
				tree.DispatchText("abc")
				settle(tree)
				if outside != "abc" || typedText(tree) != "Track 2!" {
					t.Fatalf("typed after the keyboard left: field %q, editor %q", outside, typedText(tree))
				}
			}
			return tree, ctrl, log
		}
		// takesTheText checks that the editor opened anew on the cell with the
		// text and the keyboard.
		takesTheText := func(t *testing.T, tree *core.Tree, ctrl *TableController, log *rowEditLog) {
			t.Helper()
			settle(tree)
			if got := typedText(tree); got != "Track 2!" || editingRow(ctrl) != 2 || len(log.rowCommits) != 0 {
				t.Fatalf("editor %q, row edit on %d, row commits %v", got, editingRow(ctrl), log.rowCommits)
			}
			if row, col := ctrl.FocusedCell(); row != 2 || col != 0 {
				t.Errorf("focus on %d, %d", row, col)
			}
			tree.DispatchText("?")
			settle(tree)
			if got := typedText(tree); got != "Track 2!?" {
				t.Fatalf("typed: editor %q, the keyboard on %T", got, tree.Focused())
			}
		}
		t.Run(c.name+", EditCell on another row", func(t *testing.T) {
			tree, ctrl, log := open(t)
			ctrl.EditCell(5, 0)
			takesTheText(t, tree, ctrl, log)
		})
		t.Run(c.name+", EditCell on the row", func(t *testing.T) {
			tree, ctrl, log := open(t)
			ctrl.EditCell(2, 2)
			takesTheText(t, tree, ctrl, log)
		})
		t.Run(c.name+", CommitRow", func(t *testing.T) {
			tree, ctrl, log := open(t)
			if ctrl.CommitRow() {
				t.Fatalf("CommitRow with a refused cell reported the row closed")
			}
			takesTheText(t, tree, ctrl, log)
			// Escape cancels the cell, then the row.
			tableKey(tree, input.KeyEscape, 0)
			tableKey(tree, input.KeyEscape, 0)
			if !slices.Equal(log.cancels, []TableCancel{{Row: 2, Column: 0, Reason: TableCancelEscape}}) || !slices.Equal(log.rowCancel, []int{2}) {
				t.Errorf("Escape twice: cancels %v, row cancels %v", log.cancels, log.rowCancel)
			}
		})
		t.Run(c.name+", CancelRow", func(t *testing.T) {
			tree, ctrl, log := open(t)
			ctrl.CancelRow()
			settle(tree)
			if !slices.Equal(log.cancels, []TableCancel{{Row: 2, Column: 0, Reason: TableCancelRow}}) || !slices.Equal(log.rowCancel, []int{2}) {
				t.Errorf("CancelRow: cancels %v, row cancels %v", log.cancels, log.rowCancel)
			}
			if _, open := fieldText(tree, "Title"); open || editingRow(ctrl) != -1 {
				t.Errorf("CancelRow: editor open %v, row edit on %d", open, editingRow(ctrl))
			}
		})
	}
}

func TestDataTable_RefusedCellLeavesAFilterTheKeyboard(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	clickAt(tree, cellAt(2, xTitle), 0, &now)
	settle(tree)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	settle(tree)
	log.refuseCell = true
	away(tree, &now)
	settle(tree)
	// The filter of Artist opens and takes the keyboard. Its text asks to
	// end the row edit, which the refused cell holds back; the editor does
	// not take the keyboard from the filter.
	tree.PerformSemanticsAction(nodeOf(tree, semantics.RoleButton, "Filter"), semantics.ActionTap, core.SemanticsArg{})
	settle(tree)
	tree.DispatchText("7")
	settle(tree)
	tree.DispatchText("8")
	settle(tree)
	if got, _ := fieldText(tree, "Filter"); got != "78" || typedText(tree) != "Track 2!" || len(log.filters) != 0 || editingRow(ctrl) != 2 {
		t.Errorf("filter %q, editor %q, filters %v, row edit on %d", got, typedText(tree), log.filters, editingRow(ctrl))
	}
}

func TestDataTable_RefusedCellGoesWithItsKeyedRow(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	rows := tracks(10)
	var state *wtest.SwapState
	tree := tableTree(t, withField(nil)(wtest.Swap{State: &state, Build: func() core.Widget {
		return Table[track]{Rows: rows, Columns: trackColumns(), Controller: ctrl,
			RowKey:       func(r track) core.Key { return r.title },
			OnCommit:     func(e TableEdit) bool { log.edits = append(log.edits, e); return !log.refuseCell },
			OnCancelEdit: func(e TableCancel) { log.cancels = append(log.cancels, e) },
			OnRowCommit:  func(row int) bool { log.rowCommits = append(log.rowCommits, row); return true },
			OnRowCancel:  func(row int) { log.rowCancel = append(log.rowCancel, row) },
		}
	}}))
	var now uint32
	clickAt(tree, cellAt(2, xTitle), 0, &now)
	settle(tree)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	settle(tree)
	log.refuseCell = true
	clickAt(tree, out, 0, &now)
	settle(tree)
	if typedText(tree) != "Track 2!" || editingRow(ctrl) != 2 {
		t.Fatalf("the keyboard left: editor %q, row edit on %d", typedText(tree), editingRow(ctrl))
	}
	// The app takes the row away without CancelRow: the row edit and the
	// edit of its cell close without a callback.
	rows = slices.Delete(slices.Clone(rows), 2, 3)
	state.SetState(func() {})
	settle(tree)
	if _, open := fieldText(tree, "Title"); open || editingRow(ctrl) != -1 || len(log.cancels) != 0 || len(log.rowCancel) != 0 {
		t.Fatalf("the row gone: editor open %v, row edit on %d, cancels %v, row cancels %v", open, editingRow(ctrl), log.cancels, log.rowCancel)
	}
	if !ctrl.CommitRow() {
		t.Errorf("CommitRow with no row edit reported false")
	}
	// No commit later writes the text to the row now at its index.
	log.refuseCell = false
	clickAt(tree, cellAt(6, xTitle), 0, &now)
	settle(tree)
	if len(log.edits) != 1 || len(log.rowCommits) != 0 {
		t.Errorf("edits %v, row commits %v", log.edits, log.rowCommits)
	}
}

func TestDataTable_RefusedClickWithoutRowEditKeepsTheEditor(t *testing.T) {
	var cancels []TableCancel
	var edits int
	tree := tableTree(t, Table[track]{Rows: tracks(10), Columns: trackColumns(),
		OnCommit:     func(TableEdit) bool { edits++; return false },
		OnCancelEdit: func(e TableCancel) { cancels = append(cancels, e) },
	})
	var now uint32
	clickAt(tree, cellAt(1, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	settle(tree)
	clickAt(tree, cellAt(3, xTitle), 0, &now)
	settle(tree)
	tree.DispatchText("?")
	settle(tree)
	if got := typedText(tree); got != "Track 1!?" || len(cancels) != 0 || edits != 1 {
		t.Errorf("after the refused click: editor %q, cancels %v, OnCommit asked %d", got, cancels, edits)
	}
}

func TestDataTable_RefusedCellHoldsAPressOnAWidget(t *testing.T) {
	setup := func(t *testing.T, refuse, rows bool) (*core.Tree, *TableController, *[]int, *[]int, *uint32) {
		var pressed, commits []int
		refusing := false
		ctrl := &TableController{}
		tb := Table[station]{Rows: stations(30, nil), Columns: stationColumns(&pressed), Controller: ctrl,
			OnCommit: func(TableEdit) bool { return !refusing }}
		if rows {
			tb.OnRowCommit = func(row int) bool { commits = append(commits, row); return true }
		}
		tree := tableTree(t, tb)
		var now uint32
		clickAt(tree, rowPos(1), 0, &now)
		settle(tree)
		tableKey(tree, input.KeyF2, 0)
		tree.DispatchText("!")
		settle(tree)
		refusing = refuse
		// The button of row 4 is pressed and released, and Enter comes
		// before the next frame.
		at := wtest.Center(wtest.ByLabel(t, tree.Semantics(), "Open 4").Rect)
		now += 1000
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: at, Time: now})
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: at, Time: now})
		return tree, ctrl, &pressed, &commits, &now
	}
	t.Run("refused", func(t *testing.T) {
		tree, ctrl, pressed, commits, _ := setup(t, true, true)
		tree.DispatchKey(core.KeyEvent{Key: input.KeyEnter})
		settle(tree)
		name, _ := fieldText(tree, "Name")
		if len(*pressed) != 0 || name != "Station 1!" || editingRow(ctrl) != 1 || len(*commits) != 0 {
			t.Fatalf("button pressed %v, editor %q, row edit on %d, row commits %v", *pressed, name, editingRow(ctrl), *commits)
		}
		if row, col := ctrl.FocusedCell(); row != 1 || col != 0 {
			t.Errorf("focus on %d, %d", row, col)
		}
		tree.DispatchText("?")
		settle(tree)
		if name, _ := fieldText(tree, "Name"); name != "Station 1!?" {
			t.Errorf("typed: editor %q, the keyboard on %T", name, tree.Focused())
		}
		// The cell held the keyboard for that press only: once the edit
		// ends, Tab passes it as before.
		tableKey(tree, input.KeyEscape, 0)
		settle(tree)
		for i := range 5 {
			tree.DispatchKey(core.KeyEvent{Key: input.KeyTab})
			settle(tree)
			if cell, ok := tree.Focused().(*renderTableCell); ok {
				t.Fatalf("Tab %d after the edit: the keyboard on the cell of row %d, column %d", i+1, cell.dataRow(), cell.col)
			}
		}
	})
	t.Run("accepted", func(t *testing.T) {
		tree, ctrl, pressed, commits, _ := setup(t, false, true)
		settle(tree)
		if _, open := fieldText(tree, "Name"); open || !slices.Equal(*pressed, []int{4}) || !slices.Equal(*commits, []int{1}) || editingRow(ctrl) != -1 {
			t.Errorf("editor open %v, button pressed %v, row commits %v, row edit on %d", open, *pressed, *commits, editingRow(ctrl))
		}
	})
	t.Run("refused without row callbacks", func(t *testing.T) {
		// The button takes the press, and the keyboard, as before.
		tree, _, pressed, _, _ := setup(t, true, false)
		settle(tree)
		if _, open := fieldText(tree, "Name"); open || !slices.Equal(*pressed, []int{4}) {
			t.Errorf("editor open %v, button pressed %v", open, *pressed)
		}
	})
}

func TestDataTable_RowEditStaysOpenInsideTheRow(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32

	clickAt(tree, cellAt(1, xTitle), 0, &now)
	if r := editingRow(ctrl); r != -1 {
		t.Fatalf("a click opened the edit of row %d", r)
	}
	tableKey(tree, input.KeyF2, 0)
	frame(tree)
	if r := editingRow(ctrl); r != 1 {
		t.Fatalf("F2 opened the edit of row %d", r)
	}
	tree.DispatchText("!")
	tableKey(tree, input.KeyTab, 0)
	frame(tree)
	if f := editorOf(tree); f == nil || f.Value != "3" {
		t.Fatalf("after Tab %+v", f)
	}
	tree.DispatchText("0")
	tableKey(tree, input.KeyTab, input.ModShift)
	if f := editorOf(tree); f == nil || f.Value != "Track 1" {
		t.Fatalf("after Shift+Tab %+v", f)
	}
	clickAt(tree, cellAt(1, xArtist), 0, &now)
	frame(tree)
	clickAt(tree, cellAt(1, xBox), 0, &now)
	frame(tree)
	doubleClickAt(tree, cellAt(1, xPlays), &now)
	frame(tree)
	if f := editorOf(tree); f == nil || f.Value != "3" {
		t.Fatalf("after the double click %+v", f)
	}
	want := []TableEdit{{Row: 1, Column: 0, Text: "Track 1!"}, {Row: 1, Column: 2, Text: "30"}, {Row: 1, Column: 0, Text: "Track 1"}}
	if !slices.Equal(log.edits, want) || !slices.Equal(log.checks, []int{1}) {
		t.Errorf("edits %v, checks %v", log.edits, log.checks)
	}
	if len(log.rowCommits) != 0 || editingRow(ctrl) != 1 {
		t.Errorf("row commits %v, editing row %d", log.rowCommits, editingRow(ctrl))
	}
}

func TestDataTable_CheckOpensTheRowEdit(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	clickAt(tree, cellAt(4, xBox), 0, &now)
	if !slices.Equal(log.checks, []int{4}) || editingRow(ctrl) != 4 {
		t.Fatalf("checks %v, editing row %d", log.checks, editingRow(ctrl))
	}
	// The box of another row leaves the row first.
	clickAt(tree, cellAt(6, xBox), 0, &now)
	if !slices.Equal(log.rowCommits, []int{4}) || editingRow(ctrl) != 6 {
		t.Errorf("row commits %v, editing row %d", log.rowCommits, editingRow(ctrl))
	}
}

func TestDataTable_RowCommitsOnLeavingTheRow(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	// open edits row r and types into Title.
	open := func(t *testing.T, r int) {
		t.Helper()
		clickAt(tree, cellAt(r, xTitle), 0, &now)
		tableKey(tree, input.KeyF2, 0)
		tree.DispatchText("!")
		if editingRow(ctrl) != r {
			t.Fatalf("editing row %d", editingRow(ctrl))
		}
	}
	// left checks that leaving the edit of row r committed its last cell,
	// then the row, once each, and that the edit of row next, or none for
	// -1, is open.
	left := func(t *testing.T, r, next int) {
		t.Helper()
		n := len(log.edits)
		if n == 0 || log.edits[n-1].Row != r || !slices.Equal(log.rowCommits, []int{r}) {
			t.Errorf("edits %v, row commits %v", log.edits, log.rowCommits)
		}
		if editingRow(ctrl) != next {
			t.Errorf("editing row %d", editingRow(ctrl))
		}
		log.rowCommits = nil
	}

	t.Run("click", func(t *testing.T) {
		open(t, 1)
		clickAt(tree, cellAt(3, xArtist), 0, &now)
		left(t, 1, -1)
		if row, _ := ctrl.FocusedCell(); row != 3 || !ctrl.IsSelected(3) {
			t.Errorf("focus on row %d", row)
		}
	})
	t.Run("arrow", func(t *testing.T) {
		open(t, 2)
		tableKey(tree, input.KeyEnter, 0)
		tableKey(tree, input.KeyDown, 0)
		left(t, 2, -1)
	})
	t.Run("Tab past the last cell", func(t *testing.T) {
		open(t, 4)
		tableKey(tree, input.KeyTab, 0)
		if len(log.rowCommits) != 0 {
			t.Fatalf("Tab inside the row committed it: %v", log.rowCommits)
		}
		tableKey(tree, input.KeyTab, 0)
		left(t, 4, 5)
		if f := editorOf(tree); f == nil || f.Value != "Track 5" {
			t.Fatalf("editor %+v", f)
		}
		// Tab moved the cell in focus, not the selection: Shift+Space
		// selects from row 4, which reaches another row.
		tableKey(tree, input.KeyEscape, 0)
		tableKey(tree, input.KeySpace, input.ModShift)
		if !slices.Equal(log.rowCommits, []int{5}) || editingRow(ctrl) != -1 {
			t.Errorf("Shift+Space: row commits %v, editing row %d", log.rowCommits, editingRow(ctrl))
		}
		if got := selection(ctrl); !sameRanges(got, []RowRange{{4, 6}}) {
			t.Errorf("selection %v", got)
		}
		log.rowCommits = nil
	})
	t.Run("Tab past the last cell of the table", func(t *testing.T) {
		open(t, 9)
		tableKey(tree, input.KeyTab, 0)
		tableKey(tree, input.KeyTab, 0)
		left(t, 9, -1)
		if row, col := ctrl.FocusedCell(); row != 9 || col != 2 || editorOf(tree) != nil {
			t.Errorf("focus on %d, %d", row, col)
		}
	})
	t.Run("Ctrl+A", func(t *testing.T) {
		open(t, 3)
		tableKey(tree, input.KeyEnter, 0)
		tableKey(tree, input.KeyA, input.ModControl)
		left(t, 3, -1)
		if ctrl.SelectedCount() != 10 {
			t.Errorf("selection %v", selection(ctrl))
		}
	})
	t.Run("secondary press on a selected row", func(t *testing.T) {
		clickAt(tree, cellAt(0, xTitle), 0, &now)
		clickAt(tree, cellAt(2, xTitle), input.ModShift, &now)
		tableKey(tree, input.KeyF2, 0)
		tree.DispatchText("!")
		at := cellAt(0, xArtist)
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: at, Button: input.ButtonSecondary, Time: 50_000})
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: at, Button: input.ButtonSecondary, Time: 50_000})
		wtest.Ops(tree, tableScreen)
		left(t, 2, -1)
		if row, _ := ctrl.FocusedCell(); row != 0 {
			t.Errorf("focus on row %d", row)
		}
	})
	t.Run("keyboard leaves the table", func(t *testing.T) {
		open(t, 5)
		away(tree, &now)
		left(t, 5, -1)
	})
	t.Run("Select", func(t *testing.T) {
		open(t, 6)
		ctrl.Select(8)
		wtest.Ops(tree, tableScreen)
		left(t, 6, -1)
		if !ctrl.IsSelected(8) {
			t.Error("Select did not select")
		}
	})
	t.Run("EditCell", func(t *testing.T) {
		open(t, 7)
		ctrl.EditCell(9, 0)
		wtest.Ops(tree, tableScreen)
		tree.Tick(0)
		wtest.Ops(tree, tableScreen)
		left(t, 7, 9)
		if f := editorOf(tree); f == nil || f.Value != "Track 9" {
			t.Errorf("editor %+v", f)
		}
	})
}

func TestDataTable_RefusedRowCommitKeepsTheRow(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	clickAt(tree, cellAt(2, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	log.refuseRow = true
	stays := func(what string) {
		t.Helper()
		if row, col := ctrl.FocusedCell(); row != 2 || col != 0 {
			t.Errorf("%s: focus on %d, %d", what, row, col)
		}
		if got := selection(ctrl); !sameRanges(got, []RowRange{{2, 3}}) {
			t.Errorf("%s: selection %v", what, got)
		}
		if editingRow(ctrl) != 2 {
			t.Errorf("%s: editing row %d", what, editingRow(ctrl))
		}
	}

	clickAt(tree, cellAt(5, xTitle), 0, &now)
	stays("click")
	if len(log.edits) != 1 || len(log.rowCommits) != 1 || editorOf(tree) != nil {
		t.Errorf("edits %v, row commits %v", log.edits, log.rowCommits)
	}
	if wtest.FocusedLabel(tree) != "Track 2" {
		t.Errorf("the keyboard is on %q", wtest.FocusedLabel(tree))
	}
	tableKey(tree, input.KeyDown, 0)
	stays("arrow")
	ctrl.Select(7)
	wtest.Ops(tree, tableScreen)
	stays("Select")
	if len(log.rowCommits) != 3 {
		t.Errorf("row commits %v", log.rowCommits)
	}
	// Tab past the last cell of the row: the editor closed, and its cell
	// takes the keyboard back.
	tableKey(tree, input.KeyRight, 0)
	tableKey(tree, input.KeyRight, 0)
	tableKey(tree, input.KeyF2, 0)
	tableKey(tree, input.KeyTab, 0)
	if row, col := ctrl.FocusedCell(); row != 2 || col != 2 || editorOf(tree) != nil || len(log.rowCommits) != 4 {
		t.Errorf("Tab: focus on %d, %d, row commits %v", row, col, log.rowCommits)
	}
	if got := wtest.FocusedLabel(tree); got != "6" {
		t.Errorf("Tab: the keyboard is on %q", got)
	}

	// The keyboard leaving keeps the row edit, and the table does not take
	// the keyboard back.
	away(tree, &now)
	if editingRow(ctrl) != 2 || len(log.rowCommits) != 5 {
		t.Errorf("editing row %d, row commits %v", editingRow(ctrl), log.rowCommits)
	}
	if tree.Focused() != nil {
		t.Errorf("the keyboard went back to %q", wtest.FocusedLabel(tree))
	}
}

func TestDataTable_EscapeCancelsTheCellThenTheRow(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	clickAt(tree, cellAt(3, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	tableKey(tree, input.KeyEscape, 0)
	if !slices.Equal(log.cancels, []TableCancel{{Row: 3, Column: 0, Reason: TableCancelEscape}}) || log.oldCancels != 1 {
		t.Fatalf("cancels %v, OnCancel %d", log.cancels, log.oldCancels)
	}
	if editorOf(tree) != nil || editingRow(ctrl) != 3 || len(log.rowCancel) != 0 {
		t.Fatalf("editing row %d, row cancels %v", editingRow(ctrl), log.rowCancel)
	}
	tableKey(tree, input.KeyEscape, 0)
	if !slices.Equal(log.rowCancel, []int{3}) || editingRow(ctrl) != -1 {
		t.Errorf("row cancels %v, editing row %d", log.rowCancel, editingRow(ctrl))
	}
	if len(log.edits) != 0 || len(log.rowCommits) != 0 {
		t.Errorf("edits %v, row commits %v", log.edits, log.rowCommits)
	}
	if row, _ := ctrl.FocusedCell(); row != 3 || wtest.FocusedLabel(tree) != "Track 3" {
		t.Errorf("focus on row %d, %q", row, wtest.FocusedLabel(tree))
	}
}

func TestDataTable_CancelReasons(t *testing.T) {
	t.Run("without a row edit", func(t *testing.T) {
		var cancels []TableCancel
		refuse := false
		tree := tableTree(t, Table[track]{Rows: tracks(10), Columns: trackColumns(),
			OnCommit:     func(TableEdit) bool { return !refuse },
			OnCancelEdit: func(e TableCancel) { cancels = append(cancels, e) },
		})
		var now uint32
		clickAt(tree, cellAt(1, xPlays), 0, &now)
		tableKey(tree, input.KeyF2, 0)
		tableKey(tree, input.KeyEscape, 0)
		refuse = true
		tableKey(tree, input.KeyF2, 0)
		tree.DispatchText("x")
		away(tree, &now)
		want := []TableCancel{{Row: 1, Column: 2, Reason: TableCancelEscape}, {Row: 1, Column: 2, Reason: TableCancelDropped}}
		if !slices.Equal(cancels, want) {
			t.Errorf("cancels %v", cancels)
		}
	})
	t.Run("without a row edit, a refused click in a dialog", func(t *testing.T) {
		var cancels []TableCancel
		tree := tableTree(t, inDialog(Table[track]{Rows: tracks(10), Columns: trackColumns(),
			OnCommit:     func(TableEdit) bool { return false },
			OnCancelEdit: func(e TableCancel) { cancels = append(cancels, e) },
		}))
		var now uint32
		clickAt(tree, cellAt(1, xPlays), 0, &now)
		settle(tree)
		tableKey(tree, input.KeyF2, 0)
		tree.DispatchText("x")
		settle(tree)
		// The dialog takes the press that the table refused, and the
		// keyboard leaves the editor.
		clickAt(tree, cellAt(3, xPlays), 0, &now)
		settle(tree)
		if !slices.Equal(cancels, []TableCancel{{Row: 1, Column: 2, Reason: TableCancelDropped}}) || editorOf(tree) != nil {
			t.Errorf("cancels %v, editor %v", cancels, editorOf(tree))
		}
	})
}

func TestTableController_CommitRowAndCancelRow(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	if !ctrl.CommitRow() || len(log.rowCommits) != 0 {
		t.Fatalf("CommitRow without a row edit: row commits %v", log.rowCommits)
	}
	ctrl.CancelRow()
	if len(log.rowCancel) != 0 {
		t.Fatalf("CancelRow without a row edit: %v", log.rowCancel)
	}

	clickAt(tree, cellAt(2, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	log.refuseRow = true
	if ctrl.CommitRow() || editingRow(ctrl) != 2 {
		t.Fatalf("a refused CommitRow: editing row %d", editingRow(ctrl))
	}
	log.refuseRow = false
	if !ctrl.CommitRow() || editingRow(ctrl) != -1 || !slices.Equal(log.rowCommits, []int{2, 2}) {
		t.Fatalf("CommitRow: editing row %d, row commits %v", editingRow(ctrl), log.rowCommits)
	}
	if !slices.Equal(log.edits, []TableEdit{{Row: 2, Column: 0, Text: "Track 2!"}}) {
		t.Errorf("edits %v", log.edits)
	}
	wtest.Ops(tree, tableScreen)

	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("?")
	ctrl.CancelRow()
	wtest.Ops(tree, tableScreen)
	if !slices.Equal(log.cancels, []TableCancel{{Row: 2, Column: 0, Reason: TableCancelRow}}) || !slices.Equal(log.rowCancel, []int{2}) {
		t.Errorf("cancels %v, row cancels %v", log.cancels, log.rowCancel)
	}
	if editorOf(tree) != nil || editingRow(ctrl) != -1 || len(log.edits) != 1 {
		t.Errorf("editing row %d, edits %v", editingRow(ctrl), log.edits)
	}
}

func TestDataTable_RowEditNextToWidgetCells(t *testing.T) {
	for _, refuse := range []bool{false, true} {
		var pressed []int
		var commits []int
		ctrl := &TableController{}
		tree := tableTree(t, Table[station]{Rows: stations(30, nil), Columns: stationColumns(&pressed), Controller: ctrl,
			OnCommit:    func(TableEdit) bool { return true },
			OnRowCommit: func(row int) bool { commits = append(commits, row); return !refuse }})
		var now uint32
		clickAt(tree, rowPos(1), 0, &now)
		tableKey(tree, input.KeyF2, 0)
		tree.DispatchText("!")
		// The button of another row takes the keyboard: the cell in focus
		// goes to its row, which leaves the row of the edit.
		open := wtest.ByLabel(t, tree.Semantics(), "Open 4")
		clickAt(tree, wtest.Center(open.Rect), 0, &now)
		frame(tree)
		wantRow, wantCol, wantEditing := 4, 2, -1
		if refuse {
			wantRow, wantCol, wantEditing = 1, 0, 1
		}
		if !slices.Equal(commits, []int{1}) || editingRow(ctrl) != wantEditing {
			t.Errorf("refuse %v: row commits %v, editing row %d", refuse, commits, editingRow(ctrl))
		}
		if row, col := ctrl.FocusedCell(); row != wantRow || col != wantCol {
			t.Errorf("refuse %v: focused cell %d, %d", refuse, row, col)
		}
	}
}

func TestDataTable_WithoutRowCallbacksEscapeGoesOn(t *testing.T) {
	// Without OnRowCommit and OnRowCancel a cell commits alone, and Escape on
	// a cell goes on to what is around the table, as a dialog that closes.
	escapes := 0
	var edits []TableEdit
	tree := tableTree(t, interact.Focus{
		OnKey: func(e *core.KeyEvent) bool {
			if e.Key == input.KeyEscape {
				escapes++
				return true
			}
			return false
		},
		Child: Table[track]{Rows: tracks(10), Columns: trackColumns(),
			OnCommit: func(e TableEdit) bool { edits = append(edits, e); return true }},
	})
	var now uint32
	clickAt(tree, cellAt(1, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tableKey(tree, input.KeyEnter, 0)
	tableKey(tree, input.KeyEscape, 0)
	if escapes != 1 || len(edits) != 1 {
		t.Errorf("escapes %d, edits %v", escapes, edits)
	}
}

func TestDataTable_SortEndsTheRowEdit(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	tree := rowEditTable(t, ctrl, &log)
	var now uint32
	header := geom.Offset{X: xTitle, Y: tableHeaderHeight / 2}
	clickAt(tree, cellAt(2, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("!")
	clickAt(tree, header, 0, &now)
	if !slices.Equal(log.edits, []TableEdit{{Row: 2, Column: 0, Text: "Track 2!"}}) || !slices.Equal(log.rowCommits, []int{2}) {
		t.Fatalf("edits %v, row commits %v", log.edits, log.rowCommits)
	}
	if len(log.sorts) != 1 || editingRow(ctrl) != -1 {
		t.Fatalf("sorts %v, editing row %d", log.sorts, editingRow(ctrl))
	}

	// A refused row commit keeps the order and the row edit.
	clickAt(tree, cellAt(3, xTitle), 0, &now)
	tableKey(tree, input.KeyF2, 0)
	tree.DispatchText("?")
	log.refuseRow = true
	clickAt(tree, header, 0, &now)
	if len(log.sorts) != 1 || editingRow(ctrl) != 3 || !slices.Equal(log.rowCommits, []int{2, 3}) {
		t.Errorf("sorts %v, editing row %d, row commits %v", log.sorts, editingRow(ctrl), log.rowCommits)
	}
}

func TestDataTable_FilterEndsTheRowEdit(t *testing.T) {
	for _, c := range []struct {
		refuse, cancel bool
	}{{false, false}, {true, false}, {true, true}} {
		refuse := c.refuse
		ctrl := &TableController{}
		var log rowEditLog
		tree := rowEditTable(t, ctrl, &log)
		var now uint32
		clickAt(tree, cellAt(2, xArtist), 0, &now)
		clickAt(tree, cellAt(2, xBox), 0, &now)
		log.refuseRow = refuse
		tableKey(tree, input.KeyLeft, 0)
		tableKey(tree, input.KeyLeft, 0)
		tableKey(tree, input.KeyDown, input.ModAlt)
		if d := wtest.FindRole(tree.Semantics(), semantics.RoleDialog); d == nil {
			t.Fatalf("refuse %v: no filter", refuse)
		}
		tree.DispatchText("7")
		wtest.Ops(tree, tableScreen)
		wantFilters, wantEditing := 1, -1
		if refuse {
			wantFilters, wantEditing = 0, 2
		}
		if len(log.filters) != wantFilters || editingRow(ctrl) != wantEditing || !slices.Equal(log.rowCommits, []int{2}) {
			t.Errorf("refuse %v: filters %v, editing row %d, row commits %v", refuse, log.filters, editingRow(ctrl), log.rowCommits)
		}
		switch {
		case c.cancel:
			// The text the filter shows goes to OnFilter once the row edit
			// is canceled.
			ctrl.CancelRow()
			if len(log.filters) != 1 || log.filters[0].Text != "7" {
				t.Errorf("after the row cancel: filters %v", log.filters)
			}
		case refuse:
			// ... or commits.
			log.refuseRow = false
			if !ctrl.CommitRow() || len(log.filters) != 1 || log.filters[0].Text != "7" {
				t.Errorf("after the row commit: filters %v", log.filters)
			}
		}
	}
}

// sortedTable shows rows by RowKey and keeps them sorted by title, as an app
// that sorts on each commit, into a new slice.
func sortedTable(t *testing.T, ctrl *TableController, rows *[]track, edits *[]TableEdit, commits *[]string) (*core.Tree, **wtest.SwapState) {
	t.Helper()
	var state *wtest.SwapState
	tree := tableTree(t, wtest.Swap{State: &state, Build: func() core.Widget {
		return Table[track]{Rows: *rows, Columns: favColumns(), Controller: ctrl,
			RowKey: func(r track) core.Key { return r.plays },
			OnCommit: func(e TableEdit) bool {
				*edits = append(*edits, e)
				next := slices.Clone(*rows)
				if e.Column == 0 {
					next[e.Row].title = e.Text
				}
				slices.SortStableFunc(next, func(a, b track) int { return strings.Compare(a.title, b.title) })
				*rows = next
				state.SetState(func() {})
				return true
			},
			OnRowCommit: func(row int) bool { *commits = append(*commits, (*rows)[row].title); return true }}
	}})
	return tree, &state
}

func TestDataTable_RowEditFollowsItsKey(t *testing.T) {
	t.Run("Enter", func(t *testing.T) {
		ctrl := &TableController{}
		rows := tracks(10)
		var edits []TableEdit
		var commits []string
		tree, state := sortedTable(t, ctrl, &rows, &edits, &commits)
		var now uint32
		clickAt(tree, cellAt(2, xTitle), 0, &now)
		tree.DispatchText("Z")
		wtest.Ops(tree, tableScreen)
		tableKey(tree, input.KeyEnter, 0)
		frame(tree)
		if focus, _ := ctrl.FocusedCell(); focus != 9 || editingRow(ctrl) != 9 {
			t.Fatalf("after the sort: focus on row %d, row edit on %d", focus, editingRow(ctrl))
		}
		tableKey(tree, input.KeyRight, 0)
		tableKey(tree, input.KeyUp, 0)
		if !slices.Equal(commits, []string{"Z"}) {
			t.Errorf("row commits %v", commits)
		}

		// A row edit whose key is gone closes.
		clickAt(tree, cellAt(3, xBox), 0, &now)
		if editingRow(ctrl) != 3 {
			t.Fatalf("the check opened the edit of row %d", editingRow(ctrl))
		}
		rows = slices.Delete(slices.Clone(rows), 3, 4)
		(*state).SetState(func() {})
		wtest.Ops(tree, tableScreen)
		if r, ok := ctrl.EditingRow(); ok || !ctrl.CommitRow() {
			t.Errorf("row edit on %d after its row went", r)
		}
	})
	t.Run("Tab", func(t *testing.T) {
		// Tab opens the next cell of the row before the rows come back
		// sorted; the editor goes with the row.
		ctrl := &TableController{}
		rows := tracks(10)
		var edits []TableEdit
		var commits []string
		tree, _ := sortedTable(t, ctrl, &rows, &edits, &commits)
		var now uint32
		clickAt(tree, cellAt(2, xTitle), 0, &now)
		tree.DispatchText("Z")
		wtest.Ops(tree, tableScreen)
		tableKey(tree, input.KeyTab, 0)
		frame(tree)
		tableKey(tree, input.KeyEnter, 0)
		if len(edits) != 2 || edits[1].Row != 9 || edits[1].Column != 2 || editingRow(ctrl) != 9 {
			t.Errorf("edits %v, row edit on %d", edits, editingRow(ctrl))
		}
	})
}

func TestDataTable_RowEditOnRowsThatShrink(t *testing.T) {
	type commit struct{ row, rows int }
	for _, c := range []struct {
		name string
		row  int
		want []commit
	}{
		{"its row stays", 2, []commit{{2, 5}}},
		{"its row goes", 9, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, leave := range []bool{false, true} {
				ctrl := &TableController{}
				rows := tracks(10)
				var commits []commit
				var state *wtest.SwapState
				tree := tableTree(t, wtest.Swap{State: &state, Build: func() core.Widget {
					return Table[track]{Rows: rows, Columns: favColumns(), Controller: ctrl,
						OnCommit:    func(TableEdit) bool { return true },
						OnRowCommit: func(row int) bool { commits = append(commits, commit{row, len(rows)}); return true }}
				}})
				var now uint32
				clickAt(tree, cellAt(c.row, xBox), 0, &now)
				if leave {
					// The keyboard leaves for a button whose handler takes
					// rows away without CommitRow.
					clickAt(tree, below, 0, &now)
				}
				rows = rows[:5]
				state.SetState(func() {})
				frame(tree)
				frame(tree)
				want := c.want
				if !leave {
					want = nil
				}
				if !slices.Equal(commits, want) {
					t.Errorf("leave %v: row commits %v", leave, commits)
				}
				if !leave && c.row >= 5 {
					if r, ok := ctrl.EditingRow(); ok || !ctrl.CommitRow() {
						t.Errorf("row edit on %d of 5 rows", r)
					}
				}
			}
		})
	}
}

func TestDataTable_ContextMenuWaitsForTheRowCommit(t *testing.T) {
	ctrl := &TableController{}
	var log rowEditLog
	var menus []int
	refuse := true
	tree := tableTree(t, Table[track]{Rows: tracks(10), Columns: favColumns(), Controller: ctrl,
		OnCommit:      func(TableEdit) bool { return true },
		OnRowCommit:   func(row int) bool { log.rowCommits = append(log.rowCommits, row); return !refuse },
		OnContextMenu: func(row int, _ geom.Offset) { menus = append(menus, row) },
	})
	var now uint32
	clickAt(tree, cellAt(3, xBox), 0, &now)
	secondary := func() {
		at := cellAt(6, xArtist)
		now += 1000
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerDown, Pos: at, Button: input.ButtonSecondary, Time: now})
		tree.DispatchPointer(core.PointerEvent{Kind: core.PointerUp, Pos: at, Button: input.ButtonSecondary, Time: now})
		wtest.Ops(tree, tableScreen)
	}
	secondary()
	if row, _ := ctrl.FocusedCell(); row != 3 || editingRow(ctrl) != 3 {
		t.Fatalf("after the refused press: focus on row %d, row edit on %d", row, editingRow(ctrl))
	}
	refuse = false
	secondary()
	if !slices.Equal(menus, []int{6}) || !slices.Equal(log.rowCommits, []int{3, 3}) {
		t.Errorf("menus %v, row commits %v", menus, log.rowCommits)
	}
}

func TestDataTable_RowEditKeysOnItsOwnRow(t *testing.T) {
	t.Run("Shift+Space with the anchor on the row", func(t *testing.T) {
		ctrl := &TableController{}
		var log rowEditLog
		tree := rowEditTable(t, ctrl, &log)
		var now uint32
		clickAt(tree, cellAt(3, xTitle), 0, &now)
		tableKey(tree, input.KeyF2, 0)
		tree.DispatchText("!")
		tableKey(tree, input.KeyEnter, 0)
		tableKey(tree, input.KeySpace, input.ModShift)
		if len(log.rowCommits) != 0 || editingRow(ctrl) != 3 || !ctrl.IsSelected(3) {
			t.Errorf("row commits %v, row edit on %d", log.rowCommits, editingRow(ctrl))
		}
	})
	t.Run("Shift+Escape", func(t *testing.T) {
		ctrl := &TableController{}
		var log rowEditLog
		tree := rowEditTable(t, ctrl, &log)
		var now uint32
		clickAt(tree, cellAt(3, xBox), 0, &now)
		tableKey(tree, input.KeyEscape, input.ModShift)
		if len(log.rowCancel) != 0 || editingRow(ctrl) != 3 {
			t.Errorf("row cancels %v, row edit on %d", log.rowCancel, editingRow(ctrl))
		}
	})
}
