// Collection behavior is adapted from MyGo v0.3.3 (MIT); see LICENSE.mygo.
package components

import (
	"runtime"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TreeVirtualizedState keeps keyed expansion, list selection and scrolling.
// Use one state per tree and do not share it. Keys must be unique throughout
// an acyclic tree. Open holds the keys of the expanded branches; it is made
// when the tree builds if nil. List.Selected exposes the cursor as an index of
// the shown rows; unset, the tree makes its own, starting on the first row.
// List.Selection enables multi-selection.
type TreeVirtualizedState[K comparable] struct {
	List ListState
	Open *ui.Set[K]

	rows *ui.Memo[[]treeRow[K]]
}

type treeRow[K comparable] struct {
	item          K
	depth, parent int
	branch        bool
}

// Rows reports the number of expanded rows in the last build.
func (s *TreeVirtualizedState[K]) Rows() int         { return len(s.rows.Peek()) }
func (s *TreeVirtualizedState[K]) Item(row int) K    { return s.rows.Peek()[row].item }
func (s *TreeVirtualizedState[K]) Depth(row int) int { return s.rows.Peek()[row].depth }

// flatten lists the rows the open branches show under roots, in order.
func (s *TreeVirtualizedState[K]) flatten(roots []K, children func(K) []K) []treeRow[K] {
	var rows []treeRow[K]
	var walk func([]K, int, int)
	walk = func(items []K, depth, parent int) {
		for _, item := range items {
			kids := children(item)
			i := len(rows)
			rows = append(rows, treeRow[K]{item: item, depth: depth, parent: parent, branch: kids != nil})
			if kids != nil && s.Open.Has(item) {
				walk(kids, depth+1, i)
			}
		}
	}
	walk(roots, 0, -1)
	return rows
}

func (s *TreeVirtualizedState[K]) setOpen(i int, open, recursive bool, children func(K) []K) {
	rows := s.rows.Peek()
	if i < 0 || i >= len(rows) || !rows[i].branch {
		return
	}
	if !open {
		// Keep the cursor visible when an ancestor is collapsed by its arrow.
		for j := s.List.cursor(); j > i && j < len(rows); j = rows[j].parent {
			if rows[j].parent == i {
				s.List.choose(i)
				break
			}
		}
	}
	var apply func(K)
	apply = func(item K) {
		if open {
			s.Open.Add(item)
		} else {
			s.Open.Delete(item)
		}
		if recursive {
			for _, child := range children(item) {
				if children(child) != nil {
					apply(child)
				}
			}
		}
	}
	apply(rows[i].item)
}

// TreeVirtualized builds Onevra tree rows in MyGo's virtual scrolling container.
// Give it a height or fill a bounded parent. roots is a slice, or a function,
// signal or memo giving one; children returns nil for leaves; row builds
// content after the arrow. Row builders may run during layout and must not
// perform application work. Only row UI is virtualized: expanded nodes are
// still traversed when the tree changes.
//
// An arrow click or row double click toggles a branch. Enter activates the
// current row (and toggles branches); List.OnSubmit also reports activation.
// Left/Right close/open branches or select parents/children. Option on macOS,
// Shift elsewhere, with Left/Right applies expansion recursively. Alt-clicking
// an arrow does the same. All row styling is local; the frame theme is untouched.
func TreeVirtualized[K comparable, V ui.ListValue[K]](state *TreeVirtualizedState[K], roots V, children func(K) []K, row func(K)) ui.Element {
	if state == nil {
		panic("components.TreeVirtualized: nil state")
	}
	if children == nil {
		children = func(K) []K { return nil }
	}
	if state.Open == nil {
		state.Open = ui.NewSet[K]()
	}
	if state.List.Selected == nil {
		state.List.Selected = ui.NewSignal(0)
	}
	rootList := listOf[K](roots)
	state.rows = ui.NewMemoFunc(func() []treeRow[K] { return state.flatten(rootList(), children) }, nil)
	state.List.Key = func(i int) any { return state.rows.Peek()[i].item }
	toggle := func(i int) {
		state.setOpen(i, !state.Open.PeekHas(state.rows.Peek()[i].item), false, children)
	}
	l := collection(&state.List, func() int { return len(state.rows.Get()) }, ui.RoleTree, func(i int, r ui.ListRow) {
		tr := state.rows.Peek()[i]
		item := r.Element().Role(ui.RoleTreeItem).Level(tr.depth + 1)
		if tr.branch {
			item.Expanded(func() bool { return state.Open.Has(tr.item) })
		}
	}, toggle, func(i int) {
		tr := state.rows.Peek()[i]
		ui.Row().BaseStyle(style.Direction(style.Horizontal), style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(4),
			style.Padding(4, 8, 4, 8+16*float32(tr.depth))).Children(func() {
			treeDisclosureArrow(tr.branch, func() bool { return state.Open.Has(tr.item) }, func() {
				state.List.Focus()
				at := state.List.rowOf(tr.item)
				state.setOpen(at, !state.Open.PeekHas(tr.item), ui.Current().Modifiers()&ui.Alt != 0, children)
			})
			if row != nil {
				row(tr.item)
			}
		})
	})
	recursiveModifier := ui.Shift
	if runtime.GOOS == "darwin" {
		recursiveModifier = ui.Alt
	}
	for _, mods := range []ui.Modifiers{0, recursiveModifier} {
		for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight} {
			l.OnShortcut(mods, key, func() {
				rows := state.rows.Peek()
				i := state.List.cursor()
				if i < 0 || i >= len(rows) {
					return
				}
				r := rows[i]
				open := state.Open.PeekHas(r.item)
				switch {
				case key == ui.KeyRight && r.branch && (!open || mods != 0):
					state.setOpen(i, true, mods != 0, children)
				case key == ui.KeyRight && r.branch && open && i+1 < len(rows) && rows[i+1].parent == i:
					state.List.choose(i + 1)
				case key == ui.KeyLeft && r.branch && open:
					state.setOpen(i, false, mods != 0, children)
				case key == ui.KeyLeft && r.parent >= 0:
					state.List.choose(r.parent)
				}
			})
		}
	}
	return l.Element
}

// listOf returns a function reading a ui.ListValue, which follows it as it
// changes.
func listOf[T any, V ui.ListValue[T]](v V) func() []T {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case *ui.Signal[[]T]:
		return x.Get
	case *ui.Memo[[]T]:
		return x.Get
	}
	return func() []T { return nil }
}
