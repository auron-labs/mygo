// Collection behavior is adapted from MyGo v0.3.3 (MIT); see LICENSE.mygo.
package components

import (
	"runtime"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CountValue is what the collections take as their number of rows: a number,
// or a function, signal or memo giving one, which the collection follows.
type CountValue interface {
	int | func() int | *ui.Signal[int] | *ui.Memo[int]
}

func countOf[C CountValue](count C) func() int {
	switch x := any(count).(type) {
	case int:
		return func() int { return x }
	case func() int:
		return x
	case *ui.Signal[int]:
		return x.Get
	default:
		return any(count).(*ui.Memo[int]).Get
	}
}

// rowIndexes gives the indexes 0..count-1 that stand for a collection's rows,
// as one slice while the count stays. Calling it follows what count reads, so
// rows that move without a change of count refresh when count's own signals do.
func rowIndexes(count func() int) func() []int {
	var rows []int
	return func() []int {
		n := max(0, count())
		if len(rows) != n {
			rows = make([]int, n)
			for i := range rows {
				rows[i] = i
			}
		}
		return rows
	}
}

// ListState links a Onevra list to the application's selection and exposes
// MyGo's scrolling. Keep one state per list and do not share it. Keys must be
// comparable and unique. Without Key, selection identifies rows by index.
// Selection, when set, holds the chosen rows by key; Selected optionally
// exposes the keyboard cursor as a row index, -1 for none. A nil Selected and
// Selection disables selection. FollowEnd keeps the end in view as rows come,
// as a log does.
//
// OnChange and OnSubmit report user selection and activation respectively.
// MyGo still owns virtualization, variable-height measurement and scrolling.
// This state intentionally does not expose table sorting, reordering or headers.
type ListState struct {
	Selected  *ui.Signal[int]
	Selection *ui.Set[any]
	Key       func(int) any
	Label     func(int) string
	// TODO(mygo 1.0): needs a list that keeps its scroll offset, not its top row, as keyed rows reorder (KeepOffset)
	FollowEnd bool
	OnChange  func()
	OnSubmit  func(int)

	list *ui.ListElement[int, any]
	rows func() []int
}

func (s *ListState) ScrollTo(row int, align style.Alignment) {
	if s.list != nil {
		s.list.ScrollTo(row, align)
	}
}

// ScrollIntoView scrolls as little as shows row whole.
func (s *ListState) ScrollIntoView(row int) { s.ScrollTo(row, 0) }

func (s *ListState) ScrollToEnd() {
	if s.list != nil {
		s.list.ScrollToEnd()
	}
}

func (s *ListState) Visible() (first, last int) {
	if s.list == nil {
		return 0, 0
	}
	return s.list.Visible()
}

// Focus gives the list the keyboard focus. Call it from a handler.
func (s *ListState) Focus() {
	if s.list != nil {
		s.list.Focus()
	}
}

func (s *ListState) Focused() bool     { return s.list != nil && s.list.Focused() }
func (s *ListState) FocusWithin() bool { return s.list != nil && s.list.FocusWithin() }

func (s *ListState) selecting() bool { return s != nil && (s.Selected != nil || s.Selection != nil) }

func (s *ListState) itemKey(i int) any {
	if s != nil && s.Key != nil {
		return s.Key(i)
	}
	return i
}

// List builds neutral, hover-free rows inside MyGo's virtual list. Give it a
// height or fill a bounded parent. count is a number, or a function, signal or
// memo giving one. Applications own row content and spacing; builders can run
// during layout and must not perform application work. A nil state uses MyGo's
// local scrolling state, without selection.
func List[C CountValue](state *ListState, count C, row func(int)) ui.Element {
	return collection(state, countOf(count), ui.RoleList, nil, nil, row).Element
}

// collection is MyGo's list in Onevra's look: rows without hover, chosen rows
// tinted neutrally, selection kept in the state's indexes and keys. decorate
// may add to each row's element and activate runs on Enter and double click
// before the state's OnSubmit.
func collection(s *ListState, count func() int, role ui.AccessRole, decorate func(i int, row ui.ListRow), activate func(int), row func(int)) *ui.ListElement[int, any] {
	rows := rowIndexes(count)
	l := ui.List(rows, s.itemKey, func(i int, r ui.ListRow) {
		if decorate != nil {
			decorate(i, r)
		}
		if row != nil {
			row(i)
		}
	})
	// RowStyle takes constants, so the rows keep the radius the list was built with.
	l.Role(role).SelectionColor(style.Palette.Text.Alpha(.1)).RowStyle(style.Radius(ui.Untrack(func() float32 { return ui.Current().Theme().Radius })))
	if s == nil {
		return l
	}
	s.list, s.rows = l, rows
	if s.Label != nil {
		l.RowLabel(s.Label)
	}
	if s.FollowEnd {
		l.FollowEnd()
	}
	if s.OnChange != nil {
		l.OnChange(s.OnChange)
	}
	if activate != nil || s.OnSubmit != nil {
		l.OnActivate(func(i int) {
			if activate != nil {
				activate(i)
			}
			if s.OnSubmit != nil {
				s.OnSubmit(i)
			}
		})
	}
	if s.selecting() {
		cursor := ui.NewSignal[any](nil)
		l.Select(cursor)
		if s.Selection != nil {
			l.SelectMany(s.Selection)
		}
		if s.Selected != nil {
			linkCursor(s.Selected, cursor, s.itemKey, rows, s.Key != nil)
		}
	}
	return l
}

// linkCursor keeps a cursor row index and MyGo's cursor key equal: the index
// follows the key as rows move or go, and the key follows an index the
// application sets. The index is -1 when no row has the key.
func linkCursor(index *ui.Signal[int], key *ui.Signal[any], keyOf func(int) any, rows func() []int, keyed bool) {
	ui.Watch(index.Get, func(i, _ int) {
		var k any
		if i >= 0 && i < len(ui.Untrack(rows)) {
			k = keyOf(i)
		}
		if key.Peek() != k {
			key.Set(k)
		}
	})
	ui.WatchFunc(func() any {
		rows()
		return key.Get()
	}, func(k, _ any) {
		at := -1
		if k != nil {
			at = rowOf(k, index.Peek(), len(ui.Untrack(rows)), keyOf, keyed)
		}
		if index.Peek() != at {
			index.Set(at)
		}
	}, nil)
}

// rowOf returns the index of the row whose key is k, trying hint first, or -1.
func rowOf(k any, hint, n int, keyOf func(int) any, keyed bool) int {
	if !keyed {
		if i, ok := k.(int); ok && i >= 0 && i < n {
			return i
		}
		return -1
	}
	if hint >= 0 && hint < n && keyOf(hint) == k {
		return hint
	}
	for i := range n {
		if keyOf(i) == k {
			return i
		}
	}
	return -1
}

// cursor returns the cursor row's index, -1 for none.
func (s *ListState) cursor() int {
	if s.Selected == nil {
		return -1
	}
	return s.Selected.Peek()
}

// rowOf returns the index of the row with key k, -1 for none.
func (s *ListState) rowOf(k any) int {
	return rowOf(k, s.cursor(), len(ui.Untrack(s.rows)), s.itemKey, s.Key != nil)
}

// choose chooses row i alone, as a click does, and shows it.
func (s *ListState) choose(i int) {
	if s.Selection != nil {
		s.Selection.Replace(s.itemKey(i))
	}
	if s.Selected != nil {
		s.Selected.Set(i)
	}
	s.ScrollIntoView(i)
	if s.OnChange != nil {
		s.OnChange()
	}
}

// selectionModifier is the key that adds to a selection: Cmd on macOS, Ctrl
// elsewhere.
func selectionModifier() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Cmd
	}
	return ui.Ctrl
}
