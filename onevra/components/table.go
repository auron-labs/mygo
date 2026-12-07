// Table behavior is adapted from MyGo v0.4.1 (MIT); see LICENSE.mygo.
package components

import (
	"maps"
	"slices"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TableState keeps the column layout and sort order of a Table or
// TableVirtualized. Keep one state per table and do not share it. Columns
// holds the order and widths chosen by dragging headers, keyed by column ID,
// and can be persisted by the application; make it with
// ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal). Nil keeps the
// layout on the table alone. Sort, when set, lets a click on a Sortable header
// choose the order; the application sorts its rows and OnSort reports the
// user's change.
type TableState struct {
	Columns *ui.Signal[ui.TableLayout]
	Sort    *ui.Signal[ui.SortOrder]
	OnSort  func()
}

// tableDrag is a header press: the column by ID, its pointer offset and
// whether the drag has started moving the column.
type tableDrag struct {
	id     *ui.Signal[string]
	dx     *ui.Signal[float32]
	moving *ui.Signal[bool]
}

// tableColumns is one build's arrangement of the application's columns.
type tableColumns struct {
	state   *TableState
	columns []ui.TableColumn
	layout  *ui.Signal[ui.TableLayout]
	// order holds the columns' indexes in display order, least the width the
	// columns need, both following the layout.
	order *ui.Memo[[]int]
	least *ui.Memo[float32]
	drag  tableDrag
	heads map[int]ui.Element
}

func tableColumnID(col *ui.TableColumn) string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

func newTableColumns(s *TableState, columns []ui.TableColumn) *tableColumns {
	l := &tableColumns{state: s, columns: columns, layout: s.Columns, heads: map[int]ui.Element{},
		drag: tableDrag{id: ui.NewSignal(""), dx: ui.NewSignal(float32(0)), moving: ui.NewSignal(false)}}
	if l.layout == nil {
		l.layout = ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
	}
	l.order = ui.NewMemoFunc(l.arrange, slices.Equal)
	l.least = ui.NewMemo(func() float32 {
		var least float32
		for _, j := range l.order.Get() {
			if w, ok := l.width(&columns[j]); ok {
				least += w
			} else {
				least += l.flexMin(&columns[j])
			}
		}
		return least
	})
	return l
}

// arrange returns the columns' indexes in display order: fixed columns keep
// their places; movable ones follow the layout order, then the application's
// order.
func (l *tableColumns) arrange() []int {
	columns := l.columns
	var movable, order []int
	for _, id := range l.layout.Get().Order {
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
			order = append(order, j)
		} else {
			order = append(order, movable[0])
			movable = movable[1:]
		}
	}
	return order
}

func (l *tableColumns) flexMin(col *ui.TableColumn) float32 {
	return max(col.MinWidth, ui.Current().Theme().Space(15))
}

// width reports the user's or application's width, or false for a column
// sharing the remaining room.
func (l *tableColumns) width(col *ui.TableColumn) (float32, bool) {
	w := col.Width
	if v, ok := l.layout.Get().Widths[tableColumnID(col)]; ok && !col.Fixed {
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
	layout := l.layout.Peek()
	// Clone rather than mutate a map the application may have restored.
	widths := maps.Clone(layout.Widths)
	if widths == nil {
		widths = map[string]float32{}
	}
	widths[tableColumnID(col)] = clampTableWidth(col, w)
	layout.Widths = widths
	l.layout.Set(layout)
}

// cells builds a row's cells in display order, following the layout as columns
// move. Shared flex bases keep variable cell content aligned with the header.
// decorate, when set, receives each cell's box and column index as it is made.
func (l *tableColumns) cells(role ui.AccessRole, decorate func(box ui.Element, col int), fill func(col int)) {
	ui.For(l.order.Get, func(j int) string { return tableColumnID(&l.columns[j]) }, func(j int) {
		col := &l.columns[j]
		box := ui.Row().Key(tableColumnID(col)).Style(style.Padding(6, 10), style.Align(style.Center), style.NoShrink(true), style.MinWidth(0), style.Overflow(style.Clip)).Role(role)
		box.Style(style.Dynamic(func() style.Attr {
			if w, ok := l.width(col); ok {
				return style.Width(w)
			}
			return style.Of(style.Basis(0), style.Grow(1), style.Shrink(1), style.MinWidth(l.flexMin(col)))
		}))
		switch col.Align {
		case style.Center:
			box.Style(style.Justify(style.Center))
		case style.End:
			box.Style(style.Justify(style.End))
		}
		if decorate != nil {
			decorate(box, j)
		}
		box.Children(func() {
			if fill != nil {
				fill(j)
			}
		})
	})
}

// layoutScale returns how much larger than its layout h shows, as a transform
// above it scales it.
func layoutScale(h ui.Element) float32 {
	if lay := h.LayoutBounds().W; lay > 0 {
		return max(h.Bounds().W/lay, 0.01)
	}
	return 1
}

// header builds the column titles. Sorting, moving and resizing respond to the
// pointer only, matching MyGo's table; disabled ancestors suppress them.
func (l *tableColumns) header() ui.Element {
	head := ui.Row().Style(style.Width(style.Fill), style.NoShrink(true), style.Align(style.Stretch), style.Overflow(style.Clip),
		themed(func(t *ui.Theme) style.Attr { return style.MinHeight(t.Space(8)) })).Role(ui.RoleRow)
	head.Children(func() {
		l.cells(ui.RoleColumnHeader, l.headerInput, func(j int) {
			col := &l.columns[j]
			id := tableColumnID(col)
			sorted := func() bool {
				return l.state.Sort != nil && col.Sortable && l.state.Sort.Get().Column == id
			}
			Text(col.Title).Style(style.SingleLine(true), style.FontWeight(600), style.TextColor(func() style.Color {
				if sorted() {
					return style.Palette.Text
				}
				return style.Palette.TextMuted
			}))
			ui.Show(sorted, func() { tableSortArrow(l.state.Sort) })
		})
	})
	ui.Box().Style(style.Width(style.Fill), style.Height(1), style.NoShrink(true), style.Background(style.Palette.Border)).Role(ui.RoleNone)
	return head
}

// headerInput gives a header cell its sorting and moving, and its resize
// edge, with the pointer.
func (l *tableColumns) headerInput(h ui.Element, j int) {
	col := &l.columns[j]
	s, id := l.state, tableColumnID(col)
	l.heads[j] = h
	h.Style(style.Dynamic(func() style.Attr {
		if l.drag.id.Get() == id && l.drag.moving.Get() {
			return style.Of(style.X(l.drag.dx.Get()), style.Background(style.Palette.Text.Alpha(.1)), style.Opacity(.9))
		}
		return style.Attr{}
	}))
	var pressed bool
	var last float32
	h.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressed, last = true, ev.Window.X
			l.drag.id.Set(id)
			l.drag.dx.Set(0)
			l.drag.moving.Set(false)
		case ui.PointerMove:
			if !pressed || col.Fixed {
				return
			}
			dx := (ev.Window.X - last) / layoutScale(h)
			last = ev.Window.X
			l.drag.dx.Set(l.drag.dx.Peek() + dx)
			if abs32(l.drag.dx.Peek()) > 4 {
				l.drag.moving.Set(true)
			}
			if l.drag.moving.Peek() {
				l.move(id)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !pressed {
				return
			}
			pressed = false
			moved := l.drag.moving.Peek()
			l.drag.id.Set("")
			l.drag.dx.Set(0)
			l.drag.moving.Set(false)
			lay := h.LayoutBounds()
			inside := ev.X >= 0 && ev.Y >= 0 && ev.X <= lay.W && ev.Y <= lay.H
			if ev.Kind != ui.PointerRelease || moved || !inside || s.Sort == nil || !col.Sortable {
				return
			}
			if order := s.Sort.Peek(); order.Column == id {
				order.Descending = !order.Descending
				s.Sort.Set(order)
			} else {
				s.Sort.Set(ui.SortOrder{Column: id})
			}
			if s.OnSort != nil {
				s.OnSort()
			}
		}
	})
	if col.Fixed {
		return
	}
	h.Children(func() { l.resizeEdge(h, j) })
}

// resizeEdge is the right edge of header h of column j, which drags the
// column's width.
func (l *tableColumns) resizeEdge(h ui.Element, j int) {
	col := &l.columns[j]
	edge := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Right(0), style.Cursor(style.CursorResizeEW),
		themed(func(t *ui.Theme) style.Attr { return style.Width(t.Space(2)) })).Role(ui.RoleNone)
	var pressed bool
	var last float32
	edge.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressed, last = ev.Button == 0, ev.Window.X
		case ui.PointerMove:
			if !pressed {
				return
			}
			dx := (ev.Window.X - last) / layoutScale(h)
			last = ev.Window.X
			if dx == 0 {
				return
			}
			// Earlier flexible columns keep their widths so the edge follows
			// the pointer; later columns or sideways scrolling absorb the rest.
			order := l.order.Peek()
			for _, k := range order[:slices.Index(order, j)] {
				if _, ok := l.width(&l.columns[k]); !ok {
					l.setWidth(&l.columns[k], l.heads[k].LayoutBounds().W)
				}
			}
			w, ok := l.width(col)
			if !ok {
				w = h.LayoutBounds().W
			}
			l.setWidth(col, w+dx)
		case ui.PointerRelease, ui.PointerCancel:
			pressed = false
		}
	})
	edge.Draw(func(p *ui.Painter, r ui.Rect) {
		color := style.Palette.Border
		if p.Hovered() || p.Pressed() {
			color = style.Palette.TextMuted
		}
		p.Fill(ui.Rect{X: r.X + r.W - 1, Y: r.Y + r.H/4, W: 1, H: r.H / 2}, color, 0)
	})
}

// move swaps the dragged column with a movable neighbor whose middle it has
// passed, keeping the header under the pointer.
func (l *tableColumns) move(id string) {
	order := l.order.Peek()
	at := slices.IndexFunc(order, func(j int) bool { return tableColumnID(&l.columns[j]) == id })
	if at < 0 {
		return
	}
	dx := l.drag.dx.Peek()
	to := at
	switch {
	case dx > 0 && at+1 < len(order):
		if next := l.heads[order[at+1]].LayoutBounds(); next.W > 0 && dx > next.W/2 {
			to = at + 1
		}
	case dx < 0 && at > 0:
		if prev := l.heads[order[at-1]].LayoutBounds(); prev.W > 0 && -dx > prev.W/2 {
			to = at - 1
		}
	}
	if to == at || l.columns[order[to]].Fixed {
		return
	}
	if to > at {
		l.drag.dx.Set(dx - l.heads[order[to]].LayoutBounds().W)
	} else {
		l.drag.dx.Set(dx + l.heads[order[to]].LayoutBounds().W)
	}
	ids := make([]string, len(order))
	for k, j := range order {
		ids[k] = tableColumnID(&l.columns[j])
	}
	ids[at], ids[to] = ids[to], ids[at]
	layout := l.layout.Peek()
	layout.Order = ids
	l.layout.Set(layout)
}

// tableSortArrow draws the arrow of the sorted column's header, pointing with
// the order sort holds.
func tableSortArrow(sort *ui.Signal[ui.SortOrder]) {
	arrow := ui.Box().Style(style.NoShrink(true), themed(func(t *ui.Theme) style.Attr {
		return style.Of(style.Width(t.Space(2.5)), style.Height(t.Space(2.5)), style.Margin(0, 0, 0, t.Space(1)))
	})).Role(ui.RoleNone)
	arrow.Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		if sort.Peek().Descending {
			path.MoveTo(r.X+r.W*.1, r.Y+r.H*.3).LineTo(r.X+r.W*.5, r.Y+r.H*.7).LineTo(r.X+r.W*.9, r.Y+r.H*.3)
		} else {
			path.MoveTo(r.X+r.W*.1, r.Y+r.H*.7).LineTo(r.X+r.W*.5, r.Y+r.H*.3).LineTo(r.X+r.W*.9, r.Y+r.H*.7)
		}
		p.StrokePath(&path, 1.5, style.Palette.TextMuted)
	})
	ui.Effect(func() {
		sort.Get()
		arrow.Repaint()
	})
}

// Odd rows carry a faint neutral stripe, as in macOS tables; selection
// replaces it with the stronger tint. Neither depends on hover. odd, when
// given, is whether the row is odd, which may change as rows move.
func tableRowLook(odd func() bool) style.Attr {
	return style.Of(
		style.Background(func() style.Color {
			if odd() {
				return style.Palette.Text.Alpha(.025)
			}
			return style.Transparent
		}),
		style.Checked(style.Background(style.Palette.Text.Alpha(.1))))
}

// tableScope is what TableRow finds while a Table builds its rows.
type tableScope struct {
	layout *tableColumns
	rows   []ui.Element
}

// building is the table whose rows are being built.
var building *tableScope

// Table builds a non-virtualized table of TableRows under a header of columns.
// Applications own rows, selection and sorting; a nil state keeps the column
// layout on the table without sorting. The table is at least as wide as its
// columns; place it in a ScrollView when scrolling is needed. Up/Down and
// Home/End move focus between rows. Dragging a header moves its column and
// dragging its right edge resizes it, unless the column is Fixed. Build the
// rows inside rows itself: the TableRows of rows built later, as by a ui.For,
// are outside the table.
func Table(state *TableState, columns []ui.TableColumn, rows func()) ui.Element {
	if state == nil {
		state = &TableState{}
	}
	e := ui.Column().Style(style.Width(style.Fill), style.Overflow(style.Clip)).Role(ui.RoleTable)
	layout := newTableColumns(state, columns)
	e.Style(style.MinWidth(layout.least.Get))
	scope, previous := &tableScope{layout: layout}, building
	building = scope
	defer func() { building = previous }()
	e.Children(func() {
		layout.header()
		if rows != nil {
			rows()
		}
	})
	for i, row := range scope.rows {
		focus := func(j int) {
			if j >= 0 && j < len(scope.rows) {
				scope.rows[j].Focus()
				scope.rows[j].ScrollIntoView(ui.ScrollIntoViewOptions{})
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
// siblings and label names it for assistive technology. OnClick lets the
// application select or activate the row; selected is whether it is chosen.
// Rows alternate with a faint stripe and selection uses the Tree's neutral
// tint, without a hover face. Call it only while building a Table's rows.
func TableRow[V ui.BoolValue](key any, label string, selected V, cell func(col int)) ui.Element {
	scope := building
	if scope == nil {
		panic("components.TableRow: outside Table")
	}
	index := len(scope.rows)
	e := ui.ButtonBase().Key(key).Label(label).Role(ui.RoleRow).Checked(selected).FocusRing(true)
	e.BaseStyle(style.Direction(style.Horizontal), style.Align(style.Stretch), style.Justify(style.Start), style.NoShrink(true),
		style.Width(style.Fill), style.MinWidth(0), style.MinHeight(32), style.Cursor(style.CursorDefault))
	e.Style(style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) }),
		tableRowLook(func() bool { return index%2 == 1 }))
	scope.rows = append(scope.rows, e)
	e.Children(func() { scope.layout.cells(ui.RoleCell, nil, cell) })
	return e
}
