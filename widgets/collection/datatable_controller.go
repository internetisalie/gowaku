package collection

import "slices"

// RowRange is the rows of a Table from Start up to End, which it does not
// include.
type RowRange struct {
	Start, End int
}

// Len returns the number of rows of r.
func (r RowRange) Len() int { return max(r.End-r.Start, 0) }

// TableController holds what a Table lets the user change about how it
// shows the rows: which rows are selected, the cell with the keyboard focus,
// and the width and order of the columns. The zero value is ready to use: no
// selection, the focus on the first cell, and the columns as the table lists
// them.
//
// A table without a Controller keeps one of its own. Give it one to read or
// set the selection from outside, or to keep the widths and order of the
// columns across rebuilds that replace the table, as a settings file would.
//
// The selection holds indexes into Table.Rows (GridView items). With
// Table.RowKey (GridView.ItemKey) it follows the rows: when the table builds
// with rows in another order, or with rows taken out, the selected rows, the
// cell in focus and the start of the Shift range move to where the same keys
// now are, and rows that are gone leave the selection. Without a key the
// indexes keep pointing at the same places, not at the same rows: clear the
// selection, or set it again, when the rows change. The methods that change
// the selection or the focus take indexes into the rows the table builds with
// next. The selection is a set of ranges, so that selecting all of a million
// rows costs one range.
//
// A controller belongs to one table at a time. Its methods run on the UI
// goroutine, and those that change it repaint the table.
type TableController struct {
	// ranges is the selection, sorted, apart and never touching.
	ranges []RowRange
	// anchor is where the range of a Shift click or Shift arrow starts.
	anchor int
	// row and col are the cell in focus; row -1 is the header. col counts
	// the columns of Table.Columns, whatever their order on screen.
	row, col int
	// widths holds the width the user gave each column, or zero, and sized
	// the width an Auto or Fill column without one took at the last layout.
	widths, sized []float32
	// order lists the columns of Table.Columns in the order they show.
	order []int
	// rows is the number of rows at the last build of the table.
	rows int
	// view is the table that shows the controller.
	view tableListener
	// keys follow the selected rows, for a table with keys.
	keys rowKeys
	// asked says EditCell asked for the editor of the cell askRow, askCol,
	// which the next layout of the table opens. askSeq counts the requests,
	// so that a table tells a request from the one before it.
	asked          bool
	askRow, askCol int
	askSeq         int
}

// tableListener is what a controller tells about its changes.
type tableListener interface {
	controllerChanged()
}

// editListener is a listener with editors, which a Table is and a GridView
// is not: it hears that EditCell asked for one.
type editListener interface {
	editAsked()
}

// rowEditListener is a listener that edits rows, which a Table is: see
// Table.OnRowCommit.
type rowEditListener interface {
	leaveRow(row int) bool
	commitRow() bool
	cancelRowAsked()
	editingRow() (int, bool)
}

func (c *TableController) changed() {
	if c.view != nil {
		c.view.controllerChanged()
	}
}

// IsSelected reports whether row is selected.
func (c *TableController) IsSelected(row int) bool {
	i, found := c.search(row)
	return found || i > 0 && c.ranges[i-1].End > row
}

// search returns the index of the first range that starts at or after row, and
// whether it starts at row.
func (c *TableController) search(row int) (int, bool) {
	return slices.BinarySearchFunc(c.ranges, row, func(r RowRange, row int) int { return r.Start - row })
}

// Selection returns the selected rows as sorted ranges that neither overlap
// nor touch. The slice belongs to the controller: read it, do not change it,
// and do not keep it past the next change.
func (c *TableController) Selection() []RowRange { return c.ranges }

// SelectedCount returns the number of selected rows.
func (c *TableController) SelectedCount() int {
	n := 0
	for _, r := range c.ranges {
		n += r.Len()
	}
	return n
}

// SelectedRows calls fn for each selected row, in order, until fn returns
// false.
func (c *TableController) SelectedRows(fn func(row int) bool) {
	for _, r := range c.ranges {
		for i := r.Start; i < r.End; i++ {
			if !fn(i) {
				return
			}
		}
	}
}

// Select selects row alone, and starts the range of the next Shift click there.
// On a row other than that of the row edit of the table (Table.OnRowCommit)
// it ends the row edit first, and does nothing if OnRowCommit refuses.
func (c *TableController) Select(row int) {
	if v, ok := c.view.(rowEditListener); ok && !v.leaveRow(row) {
		return
	}
	c.ranges = append(c.ranges[:0], RowRange{row, row + 1})
	c.anchor = row
	c.dropKeys()
	c.changed()
}

// SetSelection selects the rows of r and no others.
func (c *TableController) SetSelection(r ...RowRange) {
	c.ranges = c.ranges[:0]
	for _, x := range r {
		c.add(x)
	}
	c.dropKeys()
	c.changed()
}

// AddRange adds the rows of r to the selection.
func (c *TableController) AddRange(r RowRange) {
	c.add(r)
	c.dropKeys()
	c.changed()
}

// RemoveRange takes the rows of r out of the selection.
func (c *TableController) RemoveRange(r RowRange) {
	c.remove(r)
	c.dropKeys()
	c.changed()
}

// Toggle selects row if it is not, and the other way around. It moves the
// start of the next Shift range to row.
func (c *TableController) Toggle(row int) {
	if c.IsSelected(row) {
		c.remove(RowRange{row, row + 1})
	} else {
		c.add(RowRange{row, row + 1})
	}
	c.anchor = row
	c.dropKeys()
	c.changed()
}

// SelectAll selects every row the table showed at its last build.
func (c *TableController) SelectAll() {
	c.ranges = c.ranges[:0]
	c.add(RowRange{0, c.rows})
	c.dropKeys()
	c.changed()
}

// ClearSelection selects nothing.
func (c *TableController) ClearSelection() {
	c.ranges = c.ranges[:0]
	c.dropKeys()
	c.changed()
}

// FocusedCell returns the cell that has, or will have, the keyboard focus. Row
// -1 is the header; column is an index into Table.Columns.
func (c *TableController) FocusedCell() (row, column int) { return c.row, c.col }

// SetFocusedCell moves the focus to a cell. The table brings it into view at
// its next layout only when the user moves it; call it before the table
// appears, or scroll by moving it with the keyboard.
func (c *TableController) SetFocusedCell(row, column int) {
	c.row, c.col = row, column
	c.dropKeys()
	c.changed()
}

// EditCell opens the editor of a cell, as F2 does: it commits the edit that is
// open, moves the focus to the cell, scrolls it into view and gives the editor
// the keyboard. Row is an index into the rows, column one into Table.Columns,
// as for TableEdit. It does nothing for a column that is not editable or a row
// that is not there.
//
// The table opens the editor at the start of the frame after its next
// layout, which comes after the build that is due: a button that adds a row
// can call EditCell for that row in the same callback that adds it, before
// the table has built with it. A later call replaces the request. A table
// that leaves the tree first drops the request, also when the same callback
// replaces the table with a new one on this controller: the request was for
// the table that left. Like the other methods, it runs on the UI goroutine.
func (c *TableController) EditCell(row, column int) {
	c.asked, c.askRow, c.askCol = true, row, column
	c.askSeq++
	if v, ok := c.view.(editListener); ok {
		v.editAsked()
	}
}

// CommitRow ends the row edit of the table (Table.OnRowCommit) as leaving the
// row does: it commits the editor that is open, then asks OnRowCommit. It
// reports whether no row edit is left open: false when OnCommit or
// OnRowCommit refused, true when none was open. When OnCommit refuses the
// edit of the cell, the editor opens anew with its text and takes the
// keyboard. A Save button calls it before it saves.
func (c *TableController) CommitRow() bool {
	if v, ok := c.view.(rowEditListener); ok {
		return v.commitRow()
	}
	return true
}

// CancelRow cancels the row edit of the table (Table.OnRowCommit) as Escape
// does: it closes the editor that is open, whose OnCancel says TableCancelRow,
// then calls OnRowCancel. It does nothing when no row edit is open.
func (c *TableController) CancelRow() {
	if v, ok := c.view.(rowEditListener); ok {
		v.cancelRowAsked()
	}
}

// EditingRow returns the row whose edit is open, an index into the rows, and
// whether one is.
func (c *TableController) EditingRow() (row int, ok bool) {
	if v, is := c.view.(rowEditListener); is {
		return v.editingRow()
	}
	return 0, false
}

// takeEdit returns the cell that EditCell asked for, once.
func (c *TableController) takeEdit() (row, column int, ok bool) {
	if !c.asked {
		return 0, 0, false
	}
	c.asked = false
	return c.askRow, c.askCol, true
}

// ColumnWidth returns the width the user gave a column of Table.Columns by
// dragging its edge, or SetColumnWidth did. For an Auto or Fill column
// without one, it returns the width the column took at the last layout of the
// table, which OnColumnsChange already sees. Otherwise it returns zero.
//
// To save the widths, save UserColumnWidth instead: giving the width of an
// Auto or Fill column back to SetColumnWidth fixes the column there.
func (c *TableController) ColumnWidth(column int) float32 {
	if w := c.UserColumnWidth(column); w > 0 {
		return w
	}
	if column < 0 || column >= len(c.sized) {
		return 0
	}
	return c.sized[column]
}

// UserColumnWidth returns the width the user gave a column of Table.Columns
// by dragging its edge, or SetColumnWidth did, and zero for a column that
// takes the width of its TableColumn.Sizing. It is what to save of the widths:
// giving it back to SetColumnWidth, the zeros included, restores the
// columns the user sized and leaves an Auto or Fill column to its sizing.
func (c *TableController) UserColumnWidth(column int) float32 {
	if column < 0 || column >= len(c.widths) {
		return 0
	}
	return c.widths[column]
}

// SetColumnWidth sets the width of a column of Table.Columns, which fixes
// it at that width whatever its TableColumn.Sizing. Zero goes back to
// TableColumn.Width, or to the sizing of the column.
func (c *TableController) SetColumnWidth(column int, width float32) {
	c.setWidth(column, width)
	c.changed()
}

// setSized records the width an Auto or Fill column took at a layout, or
// zero for another column.
func (c *TableController) setSized(column int, width float32) {
	for len(c.sized) <= column {
		c.sized = append(c.sized, 0)
	}
	c.sized[column] = width
}

// setWidth is SetColumnWidth without the rebuild, for a drag that moves the
// columns itself.
func (c *TableController) setWidth(column int, width float32) {
	if column < 0 {
		return
	}
	for len(c.widths) <= column {
		c.widths = append(c.widths, 0)
	}
	c.widths[column] = max(width, 0)
}

// ColumnOrder returns the indexes of Table.Columns in the order they
// show, or nil if they show in their own order. The slice belongs to the
// controller.
func (c *TableController) ColumnOrder() []int { return c.order }

// SetColumnOrder shows the columns of Table.Columns in the order of the
// indexes. Nil, or a list that is not an ordering of the columns, shows them in
// their own order.
func (c *TableController) SetColumnOrder(order []int) {
	c.order = append(c.order[:0], order...)
	if len(order) == 0 {
		c.order = nil
	}
	c.changed()
}

// add puts r into the selection, joining the ranges it touches.
func (c *TableController) add(r RowRange) {
	if r.Len() == 0 {
		return
	}
	// lo is the first range that ends at or after r starts; hi the first that
	// starts after r ends. Both touch r when they meet it.
	lo := 0
	for lo < len(c.ranges) && c.ranges[lo].End < r.Start {
		lo++
	}
	hi := lo
	for hi < len(c.ranges) && c.ranges[hi].Start <= r.End {
		r.Start = min(r.Start, c.ranges[hi].Start)
		r.End = max(r.End, c.ranges[hi].End)
		hi++
	}
	c.ranges = slices.Replace(c.ranges, lo, hi, r)
}

// remove takes r out of the selection, splitting a range that holds it.
func (c *TableController) remove(r RowRange) {
	if r.Len() == 0 {
		return
	}
	var out []RowRange
	for _, x := range c.ranges {
		if x.End <= r.Start || x.Start >= r.End {
			out = append(out, x)
			continue
		}
		if x.Start < r.Start {
			out = append(out, RowRange{x.Start, r.Start})
		}
		if x.End > r.End {
			out = append(out, RowRange{r.End, x.End})
		}
	}
	c.ranges = append(c.ranges[:0], out...)
}

// clip drops the selection past the last of rows, after the rows shrank.
func (c *TableController) clip(rows int) {
	c.rows = rows
	for len(c.ranges) > 0 && c.ranges[len(c.ranges)-1].Start >= rows {
		c.ranges = c.ranges[:len(c.ranges)-1]
	}
	if n := len(c.ranges); n > 0 && c.ranges[n-1].End > rows {
		c.ranges[n-1].End = rows
	}
}

// displayOrder writes into dst the indexes of n columns in the order they
// show: the stored order if it is one of the n columns, else their own.
func (c *TableController) displayOrder(dst []int, n int) []int {
	dst = dst[:0]
	if len(c.order) == n && isOrdering(c.order) {
		return append(dst, c.order...)
	}
	for i := range n {
		dst = append(dst, i)
	}
	return dst
}

// isOrdering reports whether order holds each of 0 to len(order)-1 once.
func isOrdering(order []int) bool {
	for i, m := range order {
		if m < 0 || m >= len(order) || slices.Index(order[:i], m) >= 0 {
			return false
		}
	}
	return true
}
