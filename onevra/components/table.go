// Table behavior is adapted from MyGo v0.4.1 (MIT); see LICENSE.mygo.
package components

import (
	"maps"
	"slices"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TableState keeps the column layout and sort order of a Table or
// TableVirtualized. Keep one state per table and do not copy it after first
// use. Columns holds the order and widths chosen by dragging headers, keyed by
// column ID, and can be persisted by the application. Sort, when set, lets a
// click on a Sortable header choose the order; the application sorts its rows
// and OnSort reports the user's change.
type TableState struct {
	Columns ui.TableLayout
	Sort    *ui.SortOrder
	OnSort  func()

	drag tableDrag
}

// tableDrag is a header press: the column by ID, its pointer offset and
// whether the drag has started moving the column.
type tableDrag struct {
	id     string
	dx     float32
	moving bool
}

// tableColumns is one build's arrangement of the application's columns.
type tableColumns struct {
	state   *TableState
	columns []ui.TableColumn
	order   []int
	least   float32
}

func tableColumnID(col *ui.TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

func newTableColumns(s *TableState, columns []ui.TableColumn) *tableColumns {
	l := &tableColumns{state: s, columns: columns}
	// Fixed columns keep their places; movable ones follow the layout order,
	// then the application's order.
	var movable []int
	for _, id := range s.Columns.Order {
		j := slices.IndexFunc(columns, func(col ui.TableColumn) bool { return tableColumnID(&col) == id })
		if j >= 0 && !columns[j].Fixed && !slices.Contains(movable, j) {
			movable = append(movable, j)
		}
	}
	for j := range columns {
		if !columns[j].Fixed && !slices.Contains(movable, j) {
			movable = append(movable, j)
		}
	}
	for j := range columns {
		if columns[j].Fixed {
			l.order = append(l.order, j)
		} else {
			l.order = append(l.order, movable[0])
			movable = movable[1:]
		}
	}
	for _, j := range l.order {
		if w, ok := l.width(&columns[j]); ok {
			l.least += w
		} else {
			l.least += l.flexMin(&columns[j])
		}
	}
	return l
}

func (l *tableColumns) flexMin(col *ui.TableColumn) float32 {
	c := ui.Current()
	return max(col.MinWidth, c.Theme().Space(15))
}

// width reports the user's or application's width, or false for a column
// sharing the remaining room.
func (l *tableColumns) width(col *ui.TableColumn) (float32, bool) {
	w := col.Width
	if v, ok := l.state.Columns.Widths[tableColumnID(col)]; ok && !col.Fixed {
		w = v
	}
	if w <= 0 {
		return 0, false
	}
	return clampTableWidth(col, w), true
}

func clampTableWidth(col *ui.TableColumn, w float32) float32 {
	if col.MaxWidth > 0 {
		w = min(w, col.MaxWidth)
	}
	return max(w, col.MinWidth, 16)
}

func (l *tableColumns) setWidth(col *ui.TableColumn, w float32) {
	// Clone rather than mutate a map the application may have restored.
	widths := maps.Clone(l.state.Columns.Widths)
	if widths == nil {
		widths = map[string]float32{}
	}
	widths[tableColumnID(col)] = clampTableWidth(col, w)
	l.state.Columns.Widths = widths
}

// cells builds a row's cells in display order. Shared flex bases keep
// variable cell content aligned with the header.
func (l *tableColumns) cells(role ui.AccessRole, fill func(col int)) []ui.Element {
	c := ui.Current()
	t := c.Theme()
	boxes := make([]ui.Element, 0, len(l.order))
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, j := range l.order {
		col := &l.columns[j]
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Row().Key(tableColumnID(col)).Style(style.Padding(t.Space(1.5), t.Space(2.5)), style.Align(style.Center), style.NoShrink(true), style.MinWidth(0), style.Overflow(style.Clip)).Role(role)
		if w, ok := l.width(col); ok {
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			box.Width(w)
		} else {
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
			box.Basis(0).Grow(1).Shrink(1).MinWidth(l.flexMin(col))
		}
		switch col.Align {
		case style.Center:
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			box.Justify(style.Center)
		case style.End:
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			box.Justify(style.End)
		}
		box.Children(func() {
			if fill != nil {
				fill(j)
			}
		})
		boxes = append(boxes, box)
	}
	return boxes
}

// header builds the column titles. Sorting, moving and resizing respond to the
// pointer only, matching MyGo's table; disabled ancestors suppress them.
func (l *tableColumns) header() ui.Element {
	c := ui.Current()
	t := c.Theme()
	s := l.state
	// TODO(mygo 1.0): .MinHeight(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	head := ui.Row().Style(style.Width(style.Fill), style.MinHeight(t.Space(8)), style.NoShrink(true), style.Align(style.Stretch), style.Overflow(style.Clip)).Role(ui.RoleRow)
	head.Children(func() {
		heads := l.cells(ui.RoleColumnHeader, func(j int) {
			col := &l.columns[j]
			sorted := s.Sort != nil && col.Sortable && s.Sort.Column == tableColumnID(col)
			title := Text(col.Title).SingleLine().FontWeight(600).TextColor(style.Palette.TextMuted)
			if sorted {
				title.TextColor(style.Palette.Text)
				tableSortArrow(s.Sort.Descending)
			}
		})
		for k, j := range l.order {
			l.headerInput(heads, k, &l.columns[j])
		}
	})
	ui.Box().Style(style.Width(style.Fill), style.Height(1), style.NoShrink(true), style.Background(style.Palette.Border)).Role(ui.RoleNone)
	return head
}

func (l *tableColumns) headerInput(heads []ui.Element, k int, col *ui.TableColumn) {
	c := ui.Current()
	t := c.Theme()
	s, h, id := l.state, heads[k], tableColumnID(col)
	enabled := !h.IsDisabled()
	moved, held, dx := false, false, float32(0)
	if enabled && !col.Fixed {
		dx, _, held = h.Dragged()
	}
	if held {
		if s.drag.id != id {
			s.drag = tableDrag{id: id}
		}
		s.drag.dx += dx
		s.drag.moving = s.drag.moving || max(s.drag.dx, -s.drag.dx) > 4
		if s.drag.moving {
			l.move(heads)
			h.Left(s.drag.dx).Background(style.Palette.Text.Alpha(.1)).Style(ui.LiveOpacity(.9))
		}
	} else if s.drag.id == id && !held {
		// The release frame also reports the click that ends a move.
		moved = s.drag.moving
		s.drag = tableDrag{}
	}
	if s.Sort != nil && col.Sortable && h.Clicked() && !moved {
		if s.Sort.Column == id {
			s.Sort.Descending = !s.Sort.Descending
		} else {
			*s.Sort = ui.SortOrder{Column: id}
		}
		if s.OnSort != nil {
			s.OnSort()
		}
	}
	if col.Fixed {
		return
	}
	h.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		edge := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Right(0), style.Width(t.Space(2))).Role(ui.RoleNone)
		if enabled {
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			edge.Cursor(style.CursorResizeEW)
		}
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		if dx, _, held := edge.Dragged(); held && enabled && dx != 0 {
			// Earlier flexible columns keep their widths so the edge follows
			// the pointer; later columns or sideways scrolling absorb the rest.
			for m, j := range l.order[:k] {
				if _, ok := l.width(&l.columns[j]); !ok {
					l.setWidth(&l.columns[j], heads[m].LayoutBounds().W)
				}
			}
			w, ok := l.width(col)
			if !ok {
				w = h.LayoutBounds().W
			}
			l.setWidth(col, w+dx)
		}
		// Read the state while building: paint-only passes, such as an exiting
		// Dialog's copy, cannot use the handle.
		color := style.Palette.Border
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		if enabled && (edge.Hovered() || edge.Pressed()) {
			color = style.Palette.TextMuted
		}
		edge.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + r.W - 1, Y: r.Y + r.H/4, W: 1, H: r.H / 2}, color, 0)
		})
	})
}

// move swaps the dragged column with a movable neighbor whose middle it has
// passed, keeping the header under the pointer.
func (l *tableColumns) move(heads []ui.Element) {
	s := l.state
	at := slices.IndexFunc(l.order, func(j int) bool { return tableColumnID(&l.columns[j]) == s.drag.id })
	if at < 0 {
		return
	}
	to := at
	switch {
	case s.drag.dx > 0 && at+1 < len(l.order):
		if next := heads[at+1].LayoutBounds(); next.W > 0 && s.drag.dx > next.W/2 {
			to = at + 1
		}
	case s.drag.dx < 0 && at > 0:
		if prev := heads[at-1].LayoutBounds(); prev.W > 0 && -s.drag.dx > prev.W/2 {
			to = at - 1
		}
	}
	if to == at || l.columns[l.order[to]].Fixed {
		return
	}
	if to > at {
		s.drag.dx -= heads[to].LayoutBounds().W
	} else {
		s.drag.dx += heads[to].LayoutBounds().W
	}
	ids := make([]string, len(l.order))
	for k, j := range l.order {
		ids[k] = tableColumnID(&l.columns[j])
	}
	ids[at], ids[to] = ids[to], ids[at]
	s.Columns.Order = ids
}

func tableSortArrow(descending bool) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Size(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5)), style.NoShrink(true), style.Margin(0, 0, 0, t.Space(1))).Role(ui.RoleNone).Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		if descending {
			path.MoveTo(r.X+r.W*.1, r.Y+r.H*.3).LineTo(r.X+r.W*.5, r.Y+r.H*.7).LineTo(r.X+r.W*.9, r.Y+r.H*.3)
		} else {
			path.MoveTo(r.X+r.W*.1, r.Y+r.H*.7).LineTo(r.X+r.W*.5, r.Y+r.H*.3).LineTo(r.X+r.W*.9, r.Y+r.H*.7)
		}
		p.StrokePath(&path, 1.5, style.Palette.TextMuted)
	})
}

// Odd rows carry a faint neutral stripe, as in macOS tables; selection
// replaces it with the stronger tint. Neither depends on hover.
func tableRowBackground(row ui.Element, i int, selected bool) {
	switch {
	case selected:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(style.Palette.Text.Alpha(.1))
	case i%2 == 1:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(style.Palette.Text.Alpha(.025))
	}
}

type (
	tableScopeKey struct{}
	tableScope    struct {
		layout *tableColumns
		rows   []ui.Element
	}
)

// Table builds a non-virtualized table of TableRows under a header of columns.
// Applications own rows, selection and sorting; a nil state keeps the column
// layout on the table without sorting. The table is at least as wide as its
// columns; place it in a ScrollView when scrolling is needed. Up/Down and
// Home/End move focus between rows. Dragging a header moves its column and
// dragging its right edge resizes it, unless the column is Fixed.
func Table(state *TableState, columns []ui.TableColumn, rows func()) ui.Element {
	c := ui.Current()
	e := ui.Column().Style(style.Width(style.Fill), style.Overflow(style.Clip)).Role(ui.RoleTable)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if state == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		state = ui.Local(e, "table", func() TableState { return TableState{} })
	}
	layout := newTableColumns(state, columns)
	// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
	e.MinWidth(layout.least)
	// As in Tree, a restored build scope permits nested tables without
	// retaining pass-local Elements across frames.
	slot := ui.Local(c.Root(), tableScopeKey{}, func() *tableScope { return nil })
	previous := *slot
	scope := &tableScope{layout: layout}
	*slot = scope
	defer func() { *slot = previous }()
	e.Children(func() {
		layout.header()
		if rows != nil {
			rows()
		}
	})
	for i, row := range scope.rows {
		focus := func(j int) {
			if j >= 0 && j < len(scope.rows) {
				scope.rows[j].Focus().ScrollIntoView()
			}
		}
		row.OnShortcut(0, ui.KeyUp, func() { focus(i - 1) }).
			OnShortcut(0, ui.KeyDown, func() { focus(i + 1) }).
			OnShortcut(0, ui.KeyHome, func() { focus(0) }).
			OnShortcut(0, ui.KeyEnd, func() { focus(len(scope.rows) - 1) })
	}
	return e
}

// TableRow builds a row of a Table, cell building the content of each column
// by its index in the Table's columns. key identifies the row among its
// siblings and label names it for assistive technology. Clicked lets the
// application select or activate the row. Rows alternate with a faint stripe
// and selection uses the Tree's neutral tint, without a hover face. Call it
// only while building a Table's rows.
func TableRow(key any, label string, selected bool, cell func(col int)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	scope := *ui.Local(c.Root(), tableScopeKey{}, func() *tableScope { return nil })
	if scope == nil {
		panic("components.TableRow: outside Table")
	}
	// TODO(mygo 1.0): .MinHeight(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.ButtonBase().Key(key).Label(label).Role(ui.RoleRow).Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(t.Space(8)), style.Justify(style.Start), style.Align(style.Stretch), style.Gap(0), style.Radius(t.Radius), style.Background(style.Transparent), style.TextColor(style.Palette.
		Text)).FocusRing(true).Selected(selected)
	tableRowBackground(e, len(scope.rows), selected)
	scope.rows = append(scope.rows, e)
	e.Children(func() { scope.layout.cells(ui.RoleCell, cell) })
	return e
}
