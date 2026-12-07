package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ContextMenu gives target a menu, drawn in the window with the look of the
// other popovers, that opens where target is right-clicked (Control-clicked
// on macOS), on a long press, or for the menu key or Shift+F10 while it or an
// element inside it has the focus, below it. It leaves target's clicks to it
// and its parents. Call it once, when building target. build fills the menu
// each time it opens, and the item chosen runs its OnClick, which closes it:
//
//	components.ContextMenu(row, func(m *components.Menu) {
//		m.Item("Rename").OnClick(func() { renaming.Set(i) })
//		m.Group("Move to", func(m *components.Menu) {
//			for _, f := range folders {
//				m.Item(f.Name).OnClick(func() { move(i, f) })
//			}
//		})
//		m.Separator()
//		m.Item("Delete").Disabled(note.Locked).OnClick(func() { remove(i) })
//	})
//
// Up and Down move among the items, past the disabled ones, Enter and Space
// choose one, and Escape or a press outside closes the menu.
func ContextMenu(target ui.Element, build func(m *Menu)) {
	target.PopoverMenu(menuBuilder(build))
}

// MenuButton makes button open a menu below it, as ContextMenu's, when it
// is clicked or activated with Enter or Space, and close it when clicked
// again. Call it once, when building button:
//
//	more := components.IconButton(lucide.Ellipsis(), "More", components.IconButtonPlain)
//	components.MenuButton(more, func(m *components.Menu) {
//		m.Item("Duplicate").OnClick(duplicate)
//	})
func MenuButton(button ui.Element, build func(m *Menu)) {
	button.PopoverMenuButton(menuBuilder(build))
}

// menuBuilder makes the build function of a MyGo menu from one of Onevra's,
// and gives the menu Onevra's look.
func menuBuilder(build func(m *Menu)) func(*ui.Menu) {
	return func(um *ui.Menu) {
		t := ui.Current().Theme()
		um.MaxWidth(360).Style(
			s.MinWidth(180), s.Radius(t.Radius*1.5),
			s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(4), Color: s.RGBA(0, 0, 0, .14)}),
		)
		item := s.Of(s.Padding(6, 8), s.Radius(6))
		if h := TouchMin(); h > 0 {
			item = s.Of(item, s.MinHeight(h))
		}
		um.ItemStyle(item)
		build(&Menu{m: um})
	}
}

// Menu is a menu being built, by the function given to ContextMenu or
// MenuButton. Its items show in the order they are added.
type Menu struct {
	m *ui.Menu
	// divide is set when a separator goes before the next row; shown, once
	// any row showed.
	divide, shown bool
}

// MenuItem is an item of a Menu. Its options are set with the methods
// below; OnClick runs when it is chosen.
type MenuItem struct{ it *ui.MenuItem }

// Item adds an item showing label.
func (m *Menu) Item(label string) *MenuItem {
	m.row()
	return &MenuItem{m.m.Item(label)}
}

// Separator adds a line between groups of items. It shows only between
// items, once.
func (m *Menu) Separator() { m.divide = true }

// Group adds the items build adds under a heading of label, which sets
// them apart without a separator. The heading cannot be chosen.
func (m *Menu) Group(label string, build func(m *Menu)) {
	m.row()
	m.m.Item(label).Disabled(true).Content(func(ui.MenuItemContent) {
		ui.Text(label).Style(s.FontSize(fontDIPs(11.5)), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	})
	build(m)
}

// row draws the separator asked for before a row, unless it would lead the
// menu.
func (m *Menu) row() {
	if m.divide && m.shown {
		m.m.Separator()
	}
	m.divide, m.shown = false, true
}

// Disabled shows the item grayed out when d is true: it cannot be chosen.
func (it *MenuItem) Disabled(d bool) *MenuItem {
	it.it.Disabled(d)
	return it
}

// Checked shows a check mark by the item when on is true, as for a setting
// that choosing the item toggles. The menu leaves room for it either way.
func (it *MenuItem) Checked(on bool) *MenuItem {
	it.it.Checked(on)
	return it
}

// Shortcut shows a key hint, such as "⌘B", after the item's label. It only
// shows the key; the application handles it.
func (it *MenuItem) Shortcut(hint string) *MenuItem {
	it.it.Trailing(hint)
	return it
}

// OnClick runs fn when the item is chosen, after the menu closed.
func (it *MenuItem) OnClick(fn func()) *MenuItem {
	it.it.OnClick(fn)
	return it
}
