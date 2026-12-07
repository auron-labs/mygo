// Collection behavior is adapted from MyGo v0.3.3 (MIT); see LICENSE.mygo.
package components

import (
	"slices"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// treeScope is what TreeItem finds while a Tree builds its items: how deep the
// next item goes and whose child it is, and the items shown, for the keys that
// move among them.
type treeScope struct {
	depth  int
	parent *treeNode
	nodes  []*treeNode
}

type treeNode struct {
	element ui.Element
	parent  *treeNode
	open    *ui.Signal[bool]
	branch  bool
}

// treeBuilding is the scope of the tree whose items are being built.
var treeBuilding *treeScope

// shown returns the items shown from top to bottom.
func (t *treeScope) shown() []*treeNode {
	nodes := slices.Clone(t.nodes)
	slices.SortStableFunc(nodes, func(a, b *treeNode) int {
		ay, by := a.element.LayoutBounds().Y, b.element.LayoutBounds().Y
		switch {
		case ay < by:
			return -1
		case ay > by:
			return 1
		}
		return 0
	})
	return nodes
}

func (t *treeScope) focus(n *treeNode) {
	if n != nil {
		n.element.Focus()
		n.element.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
}

// navigate gives the keys of item n: Up, Down, Home and End move among the
// items shown, Right opens a branch or goes to its first child, Left closes it
// or goes to its parent.
func (t *treeScope) navigate(n *treeNode) {
	step := func(by int) func() {
		return func() {
			nodes := t.shown()
			if j := slices.Index(nodes, n) + by; j >= 0 && j < len(nodes) {
				t.focus(nodes[j])
			}
		}
	}
	n.element.OnShortcut(0, ui.KeyUp, step(-1)).
		OnShortcut(0, ui.KeyDown, step(1)).
		OnShortcut(0, ui.KeyHome, func() { t.focus(t.shown()[0]) }).
		OnShortcut(0, ui.KeyEnd, func() { nodes := t.shown(); t.focus(nodes[len(nodes)-1]) }).
		OnShortcut(0, ui.KeyRight, func() {
			switch {
			case n.branch && !n.open.Peek():
				n.open.Set(true)
			case n.branch:
				for _, child := range t.shown() {
					if child.parent == n {
						t.focus(child)
						return
					}
				}
			}
		}).
		OnShortcut(0, ui.KeyLeft, func() {
			if n.branch && n.open.Peek() {
				n.open.Set(false)
			} else {
				t.focus(n.parent)
			}
		})
}

// Tree builds a non-virtualized tree from Onevra rows and MyGo primitives.
// Applications own expansion and selection. Place it in a ScrollView when
// scrolling is needed. Up/Down and Home/End move focus; Left/Right navigate
// parents and children or collapse/expand branches. MyGo owns input dispatch,
// focus, layout and rendering, not the tree's appearance.
func Tree(children func()) ui.Element {
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleTree)
	// A build scope of the tree's own, restored before returning, permits
	// nested trees without sharing their items.
	previous := treeBuilding
	treeBuilding = &treeScope{}
	defer func() { treeBuilding = previous }()
	e.Children(children)
	return e
}

// TreeItem builds a text row and, when open, its nested TreeItems. A nil open
// or children makes a leaf. Clicking the arrow or double-clicking the row
// toggles expansion; OnClick lets the application select or activate the row.
// Selection uses the Sidebar's neutral tint, without a hover face.
func TreeItem[V ui.BoolValue](label string, open *ui.Signal[bool], selected V, children func()) ui.Element {
	return TreeItemWithLeading(label, open, selected, nil, children)
}

// TreeItemWithLeading is a TreeItem with an application-built leading slot
// between its disclosure arrow and label, for example a file type or host
// mark. A nil builder leaves no leading space. The builder receives the
// theme-scaled icon size as a suggestion and owns its content's size and
// appearance. Keep it non-interactive and free of I/O or background work.
func TreeItemWithLeading[V ui.BoolValue](label string, open *ui.Signal[bool], selected V, leading func(size float32), children func()) ui.Element {
	scope := treeBuilding
	if scope == nil {
		scope = &treeScope{}
	}
	branch := open != nil && children != nil
	depth := float32(scope.depth)
	e := ui.ButtonBase().Key(label).Label(label).Role(ui.RoleTreeItem).Level(scope.depth + 1).Checked(selected).FocusRing(true)
	e.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(28), s.Gap(2),
		s.Padding(0, 8, 0, 4+16*depth), s.Cursor(s.CursorDefault))
	e.Style(s.Background(s.Transparent), s.TextColor(s.Palette.Text), s.Checked(s.Background(s.Palette.Text.Alpha(.1))),
		themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }))
	if branch {
		e.Expanded(open)
		toggle := func() { open.Set(!open.Peek()) }
		e.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
				toggle()
			}
		})
	}
	node := &treeNode{element: e, parent: scope.parent, open: open, branch: branch}
	scope.nodes = append(scope.nodes, node)
	ui.OnCleanup(func() { scope.nodes = slices.DeleteFunc(scope.nodes, func(n *treeNode) bool { return n == node }) })
	scope.navigate(node)
	e.Children(func() {
		var isOpen func() bool
		if branch {
			isOpen = open.Get
		}
		treeDisclosureArrow(branch, isOpen, func() { open.Set(!open.Peek()) })
		if leading != nil {
			// The mark sits nearer its label than the arrow does.
			size := ui.Untrack(func() float32 { return ui.Current().Theme().Space(3.5) })
			ui.Box().Style(s.NoShrink(true), s.Margin(0, 4, 0, 2)).Children(func() { leading(size) })
		}
		Text(label).Style(s.SingleLine(true))
	})
	if branch {
		ui.Show(open, func() {
			depth, parent := scope.depth, scope.parent
			previous := treeBuilding
			scope.depth, scope.parent, treeBuilding = depth+1, node, scope
			children()
			scope.depth, scope.parent, treeBuilding = depth, parent, previous
		})
	}
	return e
}

// treeDisclosureArrow draws a branch's arrow, pointing with open; a leaf has
// none. The arrow is a separate pointer target, not another Tab stop. Its
// click does not activate/select the row, and leaves keyboard navigation with
// the tree.
func treeDisclosureArrow(branch bool, open func() bool, toggle func()) {
	arrow := ui.Box().Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(4)), s.Height(t.Space(4))) })).Role(ui.RoleNone)
	if !branch {
		return
	}
	arrow.OnClick(toggle).Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		if ui.Untrack(open) {
			path.MoveTo(r.X+r.W/4, r.Y+r.H*3/8).LineTo(r.X+r.W/2, r.Y+r.H*5/8).LineTo(r.X+r.W*3/4, r.Y+r.H*3/8)
		} else {
			path.MoveTo(r.X+r.W*3/8, r.Y+r.H/4).LineTo(r.X+r.W*5/8, r.Y+r.H/2).LineTo(r.X+r.W*3/8, r.Y+r.H*3/4)
		}
		p.StrokePath(&path, 1.5, s.Palette.TextMuted)
	})
	ui.Effect(func() {
		open()
		arrow.Repaint()
	})
}
