package collection

import (
	"strings"

	"github.com/bankai-tensei/gowaku/widgets/field"
	"github.com/bankai-tensei/gowaku/widgets/internal/kit"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
)

// editKey handles a key while the editor of a cell is open, after the editor
// let it go.
func (c *tableCore) editKey(e *core.KeyEvent) bool {
	switch e.Key {
	case input.KeyEscape:
		c.cancelEdit()
		return true
	case input.KeyEnter:
		if e.Modifiers != 0 {
			return false
		}
		c.commitEdit(true)
		return true
	case input.KeyTab:
		if e.Modifiers&^input.ModShift != 0 {
			return false
		}
		c.tabEdit(e.Modifiers&input.ModShift != 0)
		return true
	}
	return false
}

// startEdit opens the editor of the cell of row and column j, in the order
// they show, if the column is editable.
func (c *tableCore) startEdit(row, j int) {
	if row < 0 || row >= c.cfg.rows || j < 0 || j >= len(c.cols) || !c.cols[j].editable {
		return
	}
	if c.rowEditing && row != c.rowEdit {
		if !c.endRow(false) {
			// The editor of the row may have closed; the cell takes the
			// keyboard it had.
			c.refocus = true
			c.changed()
			c.reopenRefused()
			return
		}
	} else if c.editing && !c.commitEdit(false) {
		c.reopenRefused()
		return
	}
	h := c.cols[j]
	c.ctrl.row, c.ctrl.col = row, h.model
	c.reveal(row, j)
	c.openRow(row)
	c.editing = true
	c.editRow, c.editCol = row, h.model
	c.editText = c.src.cellText(row, h.model)
	c.editStart = c.editText
	c.editSeq++
	c.changed()
}

// editAsked implements editListener. It asks for a layout rather than a
// build: the layout comes after any build already due, which may bring the
// row the editor is for, and a layout may be asked for during a build.
func (c *tableCore) editAsked() { c.relayout() }

// postAsked hands the editor that TableController.EditCell asked for to the
// start of the next frame, from a layout, which comes after the build that
// has the rows and columns of the table. Opening it commits the edit that is
// open and scrolls, which a layout must not do.
func (c *tableCore) postAsked() {
	if !c.ctrl.asked || c.posted {
		return
	}
	c.posted, c.postedSeq = true, c.ctrl.askSeq
	c.post(c.openAsked)
}

// openAsked opens the editor that TableController.EditCell asked for. A
// request made since the layout that posted it waits for the layout after
// the build it may need, which posts it again.
func (c *tableCore) openAsked() {
	c.posted = false
	if c.ctrl.askSeq != c.postedSeq {
		c.relayout()
		return
	}
	row, model, ok := c.ctrl.takeEdit()
	if !ok {
		return
	}
	c.startEdit(row, c.displayOf(model))
}

// typed takes text typed while a cell, not an editor, has the keyboard. Text
// typed on an editable cell starts editing it with that text in place of its
// own, as in a spreadsheet; text typed after Enter or F2 but before the editor
// took the keyboard goes into the editor.
func (c *tableCore) typed(s string) {
	if c.editing {
		c.editStart += s
		c.editText += s
		c.changed()
		return
	}
	if strings.TrimSpace(s) == "" {
		// Space selects; it does not start an edit.
		return
	}
	row, j := c.focusRow(), c.focusCol()
	if row < 0 || j < 0 || !c.cols[j].editable {
		return
	}
	c.startEdit(row, j)
	if c.editing {
		c.editStart, c.editText = s, s
	}
}

// editor builds the editor of the open cell.
func (c *tableCore) editor() core.Widget {
	j := c.displayOf(c.editCol)
	ed := TableEditor{
		Row: c.editRow, Column: c.editCol, Text: c.editStart,
		Change: func(s string) { c.editText = s },
		Commit: func() { c.commitEdit(true) },
		Cancel: c.cancelEdit,
	}
	if j >= 0 && c.cols[j].editor != nil {
		return c.cols[j].editor(ed)
	}
	// The title of the column names the field to a screen reader; the
	// header above already shows it.
	var title string
	if j >= 0 {
		title = c.cols[j].title
	}
	return field.Input{Value: c.editStart, Label: title, HideLabel: true, OnChange: ed.Change, OnSubmit: func(string) { c.commitEdit(true) }}
}

// commitEdit hands the edit to OnCommit and closes the editor, unless OnCommit
// refuses it. It reports whether the editor closed. refocus gives the keyboard
// back to the cell.
func (c *tableCore) commitEdit(refocus bool) bool {
	if !c.editing {
		return true
	}
	e := TableEdit{Row: c.editRow, Column: c.editCol, Text: c.editText}
	if c.cfg.onCommit != nil && !c.cfg.onCommit(e) {
		return false
	}
	c.editing = false
	c.refocus = refocus
	c.changed()
	return true
}

// cancelEdit closes the editor without a change.
func (c *tableCore) cancelEdit() { c.closeEdit(TableCancelEscape) }

// closeEdit closes the editor without a change, for reason, and gives the
// keyboard back to the cell.
func (c *tableCore) closeEdit(reason TableCancelReason) {
	if !c.editing {
		return
	}
	c.editing = false
	c.refocus = true
	c.changed()
	c.canceled(reason)
}

// canceled tells the caller that the edit of the cell closed without a commit.
func (c *tableCore) canceled(reason TableCancelReason) {
	if c.cfg.onCancel != nil {
		c.cfg.onCancel(c.editRow, c.editCol)
	}
	if c.cfg.onCancelEdit != nil {
		c.cfg.onCancelEdit(TableCancel{Row: c.editRow, Column: c.editCol, Reason: reason})
	}
}

// reopenRefused opens anew, with its text, the editor of a row edit whose
// edit OnCommit refused when the cell in focus was to move: the new editor
// takes the keyboard back from wherever it went, such as a Focus around the
// table that took the press.
func (c *tableCore) reopenRefused() {
	if !c.rowMode() {
		return
	}
	c.editStart = c.editText
	c.editSeq++
	c.changed()
}

// editorLeft follows the keyboard out of the editor opened as seq, to
// elsewhere in the window: the edit is committed. If OnCommit refuses it, a
// row edit keeps it, with its text, until CommitRow or the row asks for it
// again; without one, the edit is dropped. Either keeps the row edit open as
// the keyboard leaves the table. An editor that has since opened anew has
// the edit.
func (c *tableCore) editorLeft(seq int) {
	if !c.editing || seq != c.editSeq || c.commitEdit(false) {
		return
	}
	c.keepRow = c.rowEditing && !c.focusInside()
	if c.rowMode() && c.rowEditing {
		return
	}
	c.editing = false
	c.changed()
	c.canceled(TableCancelDropped)
}

// focusInside reports whether the keyboard is on the table or below it.
func (c *tableCore) focusInside() bool {
	if c.ro == nil {
		return false
	}
	for ro := core.RenderObject(c.ro.Focused()); ro != nil; ro = ro.Parent() {
		if ro == core.RenderObject(c.ro) {
			return true
		}
	}
	return false
}

// rowMode reports whether the table edits rows: Table.OnRowCommit or
// OnRowCancel is set.
func (c *tableCore) rowMode() bool { return c.cfg.onRowCommit != nil || c.cfg.onRowCancel != nil }

// openRow opens the edit of row, when the table edits rows and none is open.
func (c *tableCore) openRow(row int) {
	if !c.rowMode() || c.rowEditing {
		return
	}
	c.rowEditing, c.rowEdit = true, row
	c.rowKeyed, c.rowKey = c.cfg.key != nil && row < c.cfg.rows, nil
	if c.rowKeyed {
		c.rowKey = c.cfg.key(row)
	}
}

// followRow keeps the row edit on its row as the rows of a build come in: by
// its key, with RowKey, as the focus follows it, else by its index. The edit
// of a cell of the row moves with it. A row edit whose row is gone closes
// without a callback, and so does the edit of its cell.
func (c *tableCore) followRow() {
	n := c.cfg.rows
	switch {
	case !c.rowMode():
		c.rowEditing = false
	case c.rowKeyed && c.cfg.key != nil:
		if c.rowEdit < n && c.cfg.key(c.rowEdit) == c.rowKey {
			return
		}
		for i := range n {
			if c.cfg.key(i) == c.rowKey {
				if c.editing && c.editRow == c.rowEdit {
					c.editRow = i
				}
				c.rowEdit = i
				return
			}
		}
		// The edit of a cell of the row goes with it, as the editor of a row
		// past the end does.
		if c.editing && c.editRow == c.rowEdit {
			c.editing = false
		}
		c.rowEditing = false
	case c.rowEdit >= n:
		c.rowEditing = false
	}
}

// endRow ends the row edit: it commits the editor that is open, then asks
// OnRowCommit. It reports whether the row edit is closed, true when none was
// open. refocus gives the keyboard back to the cell when the editor closes,
// and to the editor, opened anew, when OnCommit refuses its edit.
func (c *tableCore) endRow(refocus bool) bool {
	if !c.rowEditing {
		return true
	}
	if c.editing && !c.commitEdit(refocus) {
		if refocus {
			c.reopenRefused()
		}
		return false
	}
	if c.cfg.onRowCommit != nil && !c.cfg.onRowCommit(c.rowEdit) {
		return false
	}
	c.rowEditing = false
	c.changed()
	c.applyDue()
	return true
}

// applyDue hands OnFilter the text the filter took while a refused row edit
// held it back, once the row edit has closed.
func (c *tableCore) applyDue() {
	if c.filterDue {
		c.filterDue = false
		c.applyFilter()
	}
}

// leaveRow ends the row edit before the cell in focus or the selection goes to
// row, and reports whether they may go. They may always stay on the row of
// the edit.
func (c *tableCore) leaveRow(row int) bool {
	if !c.rowEditing || row == c.rowEdit {
		return true
	}
	return c.endRow(true)
}

// commitFor commits what is open before the cell in focus goes to row: the
// row edit when row is another row, else the editor of a cell, giving the
// keyboard back to the cell. It reports whether the focus may go.
func (c *tableCore) commitFor(row int) bool {
	if c.rowEditing && row != c.rowEdit {
		return c.endRow(true)
	}
	if !c.editing || c.commitEdit(true) {
		return true
	}
	c.reopenRefused()
	return false
}

// cancelRow cancels the row edit: it closes the editor that is open, for
// reason, and calls OnRowCancel.
func (c *tableCore) cancelRow(reason TableCancelReason) {
	if !c.rowEditing {
		return
	}
	c.closeEdit(reason)
	c.rowEditing = false
	c.changed()
	if c.cfg.onRowCancel != nil {
		c.cfg.onRowCancel(c.rowEdit)
	}
	c.applyDue()
}

// tableLeft follows the keyboard out of the table, to elsewhere in the
// window. The keyboard also passes through nothing inside the table, as when
// the editor of a cell opens and the cell no longer takes it, so whether it
// left is settled at the start of the next frame, by leftSettled.
func (c *tableCore) tableLeft() {
	if !c.rowEditing || c.leftPosted {
		return
	}
	c.leftPosted = true
	c.post(c.leftSettled)
}

// leftSettled keeps the row edit open after a refused edit of a cell dropped
// as the keyboard left. Otherwise the handler that took the keyboard may have
// changed the rows, which the build of this frame brings, so whether the
// keyboard is out of the table, and the end of the row edit, wait for the
// start of the frame after, in leftEnd.
func (c *tableCore) leftSettled() {
	keep := c.keepRow
	c.keepRow = false
	if keep {
		c.leftPosted = false
		return
	}
	c.post(c.leftEnd)
}

// leftEnd ends the row edit, on the row it follows to, if the keyboard is
// still out of the table, or keeps it open if OnRowCommit refuses, without
// taking the keyboard back.
func (c *tableCore) leftEnd() {
	c.leftPosted = false
	if c.focusInside() {
		return
	}
	c.endRow(false)
}

// commitRow implements rowEditListener.
func (c *tableCore) commitRow() bool { return c.endRow(true) }

// cancelRowAsked implements rowEditListener.
func (c *tableCore) cancelRowAsked() { c.cancelRow(TableCancelRow) }

// editingRow implements rowEditListener.
func (c *tableCore) editingRow() (int, bool) {
	if !c.rowEditing {
		return 0, false
	}
	return c.rowEdit, true
}

// tabEdit commits the edit and opens the next editable cell, or the one
// before with back, along the row and then the rows.
func (c *tableCore) tabEdit(back bool) {
	row, j := c.editRow, c.displayOf(c.editCol)
	step := 1
	if back {
		step = -1
	}
	for range 2 {
		for j += step; j >= 0 && j < len(c.cols); j += step {
			if c.cols[j].editable {
				if c.commitEdit(false) {
					c.startEdit(row, j)
				}
				return
			}
		}
		row += step
		if row < 0 || row >= c.cfg.rows {
			break
		}
		j = -1
		if back {
			j = len(c.cols)
		}
	}
	if c.rowEditing {
		// Tab past the last editable cell leaves the row.
		c.endRow(true)
		return
	}
	c.commitEdit(true)
}

// focusFirst gives the keyboard to the first object below it that takes it,
// when it first lays out, and reports when the keyboard leaves it. It holds
// the editor of a cell, which may be any widget, and the filter of a column.
type focusFirst struct {
	onLeave func()
	child   core.Widget
}

// Key implements core.Widget.
func (focusFirst) Key() core.Key { return nil }

// CreateRenderObject implements core.RenderWidget.
func (f focusFirst) CreateRenderObject() core.RenderObject {
	return &renderFocusFirst{onLeave: f.onLeave}
}

// UpdateRenderObject implements core.RenderWidget.
func (f focusFirst) UpdateRenderObject(ro core.RenderObject) {
	ro.(*renderFocusFirst).onLeave = f.onLeave
}

// ChildWidget implements core.SingleChildWidget.
func (f focusFirst) ChildWidget() core.Widget { return f.child }

type renderFocusFirst struct {
	layout.RenderProxy
	onLeave func()
	done    bool
}

// Layout implements core.RenderObject.
func (r *renderFocusFirst) Layout(cs layout.Constraints) geom.Size {
	sz := r.RenderProxy.Layout(cs)
	if !r.done && r.ChildCount() > 0 {
		r.done = true
		if f := kit.FirstFocusable(r.ChildAt(0)); f != nil {
			core.RestoreFocus(f)
			if e, ok := f.(*field.RenderEditable); ok {
				// The caret goes to the end, so that typing adds to the text.
				e.MoveTo(len(e.Content), false)
			}
		}
	}
	return sz
}

// FocusWithinChanged implements core.FocusWithinListener.
func (r *renderFocusFirst) FocusWithinChanged(within bool) {
	if !within && r.onLeave != nil {
		r.onLeave()
	}
}
