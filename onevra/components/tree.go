// Collection behavior is adapted from MyGo v0.3.3 (MIT); see LICENSE.mygo.
package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

type (
	treeScopeKey struct{}
	treeScope    struct {
		depth, parent int
		items         []treeNode
	}
)

type treeNode struct {
	element ui.Element
	parent  int
	open    *bool
	branch  bool
}

// Tree builds a non-virtualized tree from Onevra rows and MyGo primitives.
// Applications own expansion and selection. Place it in a ScrollView when
// scrolling is needed. Up/Down and Home/End move focus; Left/Right navigate
// parents and children or collapse/expand branches. MyGo owns input dispatch,
// focus, layout and rendering, not the tree's appearance.
func Tree(children func()) ui.Element {
	c := ui.Current()
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleTree)
	// A context-local build scope, restored before returning, permits nested
	// trees without global state or retaining pass-local Elements across frames.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	slot := ui.Local(c.Root(), treeScopeKey{}, func() *treeScope { return nil })
	previous := *slot
	scope := &treeScope{parent: -1}
	*slot = scope
	defer func() { *slot = previous }()
	e.Children(children)
	for i, item := range scope.items {
		focus := func(j int) {
			if j >= 0 && j < len(scope.items) {
				// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
				// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
				scope.items[j].element.Focus().ScrollIntoView()
			}
		}
		item.element.OnShortcut(0, ui.KeyUp, func() { focus(i - 1) }).
			OnShortcut(0, ui.KeyDown, func() { focus(i + 1) }).
			OnShortcut(0, ui.KeyHome, func() { focus(0) }).
			OnShortcut(0, ui.KeyEnd, func() { focus(len(scope.items) - 1) }).
			OnShortcut(0, ui.KeyRight, func() {
				if item.branch && !*item.open {
					*item.open = true
				} else if item.branch && i+1 < len(scope.items) && scope.items[i+1].parent == i {
					focus(i + 1)
				}
			}).OnShortcut(0, ui.KeyLeft, func() {
			if item.branch && *item.open {
				*item.open = false
			} else {
				focus(item.parent)
			}
		})
	}
	return e
}

// TreeItem builds a text row and, when open, its nested TreeItems. A nil open
// or children makes a leaf. Clicking the arrow or double-clicking the row
// toggles expansion; Clicked lets the application select or activate the row.
// Selection uses the Sidebar's neutral tint, without a hover face.
func TreeItem(label string, open *bool, selected bool, children func()) ui.Element {
	return TreeItemWithLeading(label, open, selected, nil, children)
}

// TreeItemWithLeading is a TreeItem with an application-built leading slot
// between its disclosure arrow and label, for example a file type or host
// mark. A nil builder leaves no leading space. The builder receives the
// theme-scaled icon size as a suggestion and owns its content's size and
// appearance. Keep it non-interactive and free of I/O or background work.
func TreeItemWithLeading(label string, open *bool, selected bool, leading func(size float32), children func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	slot := ui.Local(c.Root(), treeScopeKey{}, func() *treeScope { return nil })
	scope := *slot
	if scope == nil {
		scope = &treeScope{parent: -1}
	}
	branch := open != nil && children != nil
	// TODO(mygo 1.0): .MinHeight(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.ButtonBase().Key(label).Label(label).Role(ui.RoleTreeItem).
		Level(scope.depth+1).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(t.Space(7)), s.Justify(s.Start), s.Gap(t.Space(.5)), s.Radius(t.Radius), s.Padding(0, t.Space(2), 0, t.Space(1+4*float32(scope.depth))), s.Background(s.Transparent), s.TextColor(s.Palette.
		Text)).FocusRing(true).
		Selected(selected)
	if selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		e.Background(s.Palette.Text.Alpha(.1))
	}
	if branch {
		e.Expanded(*open)
		// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
		if e.DoubleClicked() {
			*open = !*open
		}
	}
	index := len(scope.items)
	scope.items = append(scope.items, treeNode{element: e, parent: scope.parent, open: open, branch: branch})
	e.Children(func() {
		treeDisclosureArrow(branch, branch && *open, func() { *open = !*open })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if leading != nil {
			// The mark sits nearer its label than the arrow does.
			// TODO(mygo 1.0): .Margin(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.NoShrink(true), s.Margin(0, t.Space(1), 0, t.Space(.5))).Children(func() { leading(t.Space(3.5)) })
		}
		Text(label).SingleLine()
	})
	if branch && *open {
		parent := scope.parent
		scope.depth++
		scope.parent = index
		children()
		scope.parent = parent
		scope.depth--
	}
	return e
}

// The arrow is a separate pointer target, not another Tab stop. Its click does
// not activate/select the row, and leaves keyboard navigation with the tree.
func treeDisclosureArrow(branch, open bool, toggle func()) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	arrow := ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4)), s.NoShrink(true)).Role(ui.RoleNone)
	if !branch {
		return
	}
	arrow.OnClick(toggle).Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		if open {
			path.MoveTo(r.X+r.W/4, r.Y+r.H*3/8).LineTo(r.X+r.W/2, r.Y+r.H*5/8).LineTo(r.X+r.W*3/4, r.Y+r.H*3/8)
		} else {
			path.MoveTo(r.X+r.W*3/8, r.Y+r.H/4).LineTo(r.X+r.W*5/8, r.Y+r.H/2).LineTo(r.X+r.W*3/8, r.Y+r.H*3/4)
		}
		p.StrokePath(&path, 1.5, s.Palette.TextMuted)
	})
}
