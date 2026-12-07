// Table behavior is adapted from MyGo v0.4.1 (MIT); see LICENSE.mygo.
package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// TableVirtualizedState keeps a virtualized table's column layout, sort order,
	// row selection and scrolling. Use one state per table and do not copy it after
	// first use. List follows ListState's selection and activation contract: a nil
	// List.Selected and List.Selection disables selection.
)

type TableVirtualizedState struct {
	TableState
	List ListState
}

// TableVirtualized builds Onevra table rows in MyGo's virtual scrolling
// container, under a header that scrolls sideways with them when the columns
// are wider than the table. Give it a height or fill a bounded parent. cell
// builds the content of a row's column, by its index in columns; it may run
// during layout and must not perform application work. Rows are at least as
// high as the header, grow to their tallest cell and alternate with a faint
// stripe, as in Table.
//
// Clicks, Up/Down, Home/End and Page Up/Down choose rows; Enter and double
// clicks report List.OnSubmit. Header dragging, resizing and sorting follow
// Table. All row styling is local; the frame theme is untouched.
func TableVirtualized(state *TableVirtualizedState, columns []ui.TableColumn, count int, cell func(row, col int)) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("components.TableVirtualized: nil state")
	}
	t := c.Theme()
	layout := newTableColumns(&state.TableState, columns)
	e := ui.Column().Role(ui.RoleTable).Style(s.Overflow(s.Clip))
	e.Children(func() {
		head := layout.header()
		list := collection(&state.List, count, ui.RoleNone, func(i int, item ui.Element) {
			item.Role(ui.RoleRow)
			tableRowBackground(item, i, state.List.chosen(i))
		}, nil, func(i int) {
			// TODO(mygo 1.0): .MinHeight(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(t.Space(8)), s.Align(s.Stretch)).Children(func() {
				layout.cells(ui.RoleCell, func(j int) {
					if cell != nil {
						cell(i, j)
					}
				})
			})
		}).Style(s.Grow(1), s.MinHeight(0)).RowWidth(layout.least)
		head.ScrollWith(list)
	})
	return e
}
