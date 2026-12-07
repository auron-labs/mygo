// Table behavior is adapted from MyGo v0.4.1 (MIT); see LICENSE.mygo.
package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TableVirtualizedState keeps a virtualized table's column layout, sort order,
// row selection and scrolling. Use one state per table and do not share it.
// List follows ListState's selection and activation contract: a nil
// List.Selected and List.Selection disables selection.
type TableVirtualizedState struct {
	TableState
	List ListState
}

// TableVirtualized builds Onevra table rows in MyGo's virtual scrolling
// container, under a header that scrolls sideways with them when the columns
// are wider than the table. Give it a height or fill a bounded parent. count
// is a number, or a function, signal or memo giving one. cell builds the
// content of a row's column, by its index in columns; it may run during layout
// and must not perform application work. Rows are at least as high as the
// header, grow to their tallest cell and alternate with a faint stripe, as in
// Table.
//
// Clicks, Up/Down, Home/End and Page Up/Down choose rows; Enter and double
// clicks report List.OnSubmit. Header dragging, resizing and sorting follow
// Table. All row styling is local; the frame theme is untouched.
func TableVirtualized[C CountValue](state *TableVirtualizedState, columns []ui.TableColumn, count C, cell func(row, col int)) ui.Element {
	if state == nil {
		panic("components.TableVirtualized: nil state")
	}
	layout := newTableColumns(&state.TableState, columns)
	e := ui.Column().Style(s.Overflow(s.Clip)).Role(ui.RoleTable)
	e.Children(func() {
		head := layout.header()
		list := collection(&state.List, countOf(count), ui.RoleNone, func(i int, r ui.ListRow) {
			r.Element().Role(ui.RoleRow).Style(tableRowLook(func() bool { return r.Index()%2 == 1 }))
		}, nil, func(i int) {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch),
				themed(func(t *ui.Theme) s.Attr { return s.MinHeight(t.Space(8)) })).Children(func() {
				layout.cells(ui.RoleCell, nil, func(j int) {
					if cell != nil {
						cell(i, j)
					}
				})
			})
		})
		list.Style(s.Grow(1), s.MinHeight(0)).RowWidth(func() float64 { return float64(layout.least.Get()) }).ScrollWith(head)
	})
	return e
}
