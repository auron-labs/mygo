package components

import (
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// GridState links a GridView to the application's selection and exposes
// scrolling. Keep one state per grid; do not share it. Keys must be unique and
// comparable. A nil Selected and Selection disables selection. Selection holds
// item keys; Selected optionally exposes the keyboard cursor as an item index,
// -1 for none. OnChange and OnSubmit report selection and activation.
// Drag reordering and MyGo's private collection accessibility actions are not
// exposed by this composition.
type GridState struct {
	Selected  *ui.Signal[int]
	Selection *ui.Set[any]
	Key       func(int) any
	Label     func(int) string
	OnChange  func()
	OnSubmit  func(int)

	grid *ui.GridElement[int, any]
}

func (s *GridState) ScrollTo(item int, align style.Alignment) {
	if s.grid != nil {
		s.grid.ScrollTo(item, align)
	}
}

// ScrollIntoView scrolls as little as shows item whole.
func (s *GridState) ScrollIntoView(item int) { s.ScrollTo(item, 0) }

// Focus gives the grid the keyboard focus. Call it from a handler.
func (s *GridState) Focus() {
	if s.grid != nil {
		s.grid.Focus()
	}
}

func (s *GridState) Focused() bool     { return s.grid != nil && s.grid.Focused() }
func (s *GridState) FocusWithin() bool { return s.grid != nil && s.grid.FocusWithin() }

// GridView builds a virtualized, responsive grid with neutral, hover-free
// selection. minWidth and height describe each cell's content area in DIPs;
// a transparent two-DIP inset on each side is reserved by MyGo. Values below
// one are clamped to one. Item spacing follows MyGo's theme-scaled grid gap.
// count is a number, or a function, signal or memo giving one. Give the grid a
// height or fill a bounded parent. Builders may run during layout and must not
// perform application work. A nil state scrolls without selection. MyGo owns
// layout, virtualization, scrolling and stable cell keys.
func GridView[C CountValue](s *GridState, count C, minWidth, height float32, item func(int)) ui.Element {
	rows := rowIndexes(countOf(count))
	var keyOf func(int) any = s.itemKey
	grid := ui.GridView(rows, keyOf, func(i int, r ui.ListRow) {
		r.Element().Style(style.Padding(2), themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) }),
			style.Checked(style.Background(style.Palette.Text.Alpha(.1)), style.TextColor(style.Palette.Text)))
		if item != nil {
			item(i)
		}
	}).CellSize(max(1, minWidth)+4, max(1, height)+4)
	if s == nil {
		return grid.Element
	}
	s.grid = grid
	if s.Label != nil {
		grid.ItemLabel(s.Label)
	}
	if s.OnChange != nil {
		grid.OnChange(s.OnChange)
	}
	if s.OnSubmit != nil {
		grid.OnActivate(s.OnSubmit)
	}
	if s.Selected != nil || s.Selection != nil {
		cursor := ui.NewSignal[any](nil)
		grid.Select(cursor)
		if s.Selection != nil {
			grid.SelectMany(s.Selection)
		}
		if s.Selected != nil {
			linkCursor(s.Selected, cursor, s.itemKey, rows, s.Key != nil)
		}
	}
	return grid.Element
}

func (s *GridState) itemKey(i int) any {
	if s != nil && s.Key != nil {
		return s.Key(i)
	}
	return i
}
