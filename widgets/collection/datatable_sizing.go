package collection

import (
	"github.com/bankai-tensei/gowaku/geom"
	"github.com/bankai-tensei/gowaku/theme"
	"github.com/bankai-tensei/gowaku/widgets/internal/kit"
)

// tableWidgetMax is as wide as a widget may be when an Auto column measures
// it, so that a widget that takes all the width it gets measures as that.
const tableWidgetMax = 480

// arrange gives the Auto and Fill columns their widths in a table w wide, and
// places the columns. The fixed and Auto columns take their widths first, and
// the Fill columns share the rest. See TableColumn.Sizing.
func (c *tableCore) arrange(w float32) {
	rest, fills := w, 0
	for j := range c.cols {
		col := &c.cols[j]
		switch col.sizing {
		case ColumnFill:
			fills++
			continue
		case ColumnAuto:
			// Whole pixels, so that the columns after it start on one.
			col.width = max(geom.Ceil32(c.autoWidth(col.model)), col.min)
		}
		rest -= col.width
	}
	if fills > 0 {
		c.fill(rest, fills)
	}
	c.placeColumns()
	for j := range c.cols {
		col := &c.cols[j]
		var sized float32
		if col.sizing != ColumnFixed {
			sized = col.width
		}
		c.ctrl.setSized(col.model, sized)
	}
}

// fill shares rest among the n Fill columns: equally, in whole pixels but for
// the last, which takes what is left; but for a column whose MinWidth is more
// than its share, which takes its MinWidth out of rest before the others
// share what is left.
func (c *tableCore) fill(rest float32, n int) {
	for j := range c.cols {
		if c.cols[j].sizing == ColumnFill {
			// Zero marks a column still to share; MinWidth is never zero.
			c.cols[j].width = 0
		}
	}
	for n > 0 {
		share := geom.Floor32(max(rest, 0) / float32(n))
		pinned := false
		for j := range c.cols {
			col := &c.cols[j]
			if col.sizing == ColumnFill && col.width == 0 && col.min > share {
				col.width = col.min
				rest -= col.min
				n--
				pinned = true
			}
		}
		if !pinned {
			break
		}
	}
	for j := range c.cols {
		col := &c.cols[j]
		if col.sizing == ColumnFill && col.width == 0 {
			// Each share is at least the one before, so no less than
			// MinWidth. The last takes what the others leave, so that no
			// gap is left at the end of the view.
			col.width = max(rest, 0)
			if n > 1 {
				col.width = geom.Floor32(col.width / float32(n))
			}
			rest -= col.width
			n--
		}
	}
}

// autoWidth returns the width an Auto column of Table.Columns measured, or
// zero.
func (c *tableCore) autoWidth(model int) float32 {
	if model < 0 || model >= len(c.autoW) {
		return 0
	}
	return c.autoW[model]
}

// widen makes the Auto column of Table.Columns at model at least w wide, and
// reports whether it grew.
func (c *tableCore) widen(model int, w float32) bool {
	if model < 0 || model >= len(c.autoW) || w <= c.autoW[model] {
		return false
	}
	c.autoW[model] = w
	return true
}

// measureAuto widens each Auto column to its header and to the cells of the
// rows in view, and never looks at the other rows. A widget measures as it
// lays out, in layoutWidget.
func (r *renderTable) measureAuto() {
	c := r.c
	first, last := c.visibleRows()
	for j := range c.cols {
		col := &c.cols[j]
		if col.sizing != ColumnAuto {
			continue
		}
		c.widen(col.model, r.headWidth(col))
		if col.kind == CellWidget {
			continue
		}
		for i := first; i < last; i++ {
			c.widen(col.model, r.cellWidth(col, i))
		}
	}
}

// headWidth returns how wide the header of col must be to show its title
// whole, with room for its sort arrow and its filter button.
func (r *renderTable) headWidth(col *tableCol) float32 {
	var w float32
	if col.title != "" {
		w = r.layoutOf(col.title, styleHead).Size().W
	}
	if col.sortable {
		w += sortChevronWidth + tableSortGap
	}
	if col.filterable {
		// As paintHeadContent keeps it: the button, and the title up to it.
		w += tableFilterInset + tableFilterButton - tablePadding + theme.Space4
	}
	return w + 2*tablePadding
}

// cellWidth returns how wide the cell of row i in col must be to show it
// whole, as paintRow draws it.
func (r *renderTable) cellWidth(col *tableCol, i int) float32 {
	s := r.c.src.cellText(i, col.model)
	var tw float32
	if s != "" {
		tw = r.layoutOf(s, styleCell).Size().W
	}
	var w float32
	switch col.kind {
	case CellText:
		w = tw
	case CellBadge:
		if s != "" {
			w = r.layoutOf(s, styleBadge).Size().W + 2*tableBadgePad
		}
	case CellDot:
		w = tableDot
		if s != "" {
			w += tableKindGap + tw
		}
	case CellProgress:
		// paintRow keeps 44 for the bar at the least, and 44 for its text
		// whatever its width.
		w = tableBarLabel
		if col.hasText {
			w += tableKindGap + tableBarLabel
		}
	case CellCheck:
		w = kit.CheckboxBox
		if s != "" {
			w += tableKindGap + tw
		}
	}
	return w + 2*tablePadding
}
