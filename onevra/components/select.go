package components

import (
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/plugins/glass"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SelectParts composes MyGo's select behavior with a themed popup and an
// optional search field. Applications own the query, filtering and option text.
// Embedded MyGo parts retain trigger, item and open-state behavior.
type SelectParts[T comparable] struct {
	ui.SelectParts[T]
	c         *ui.Context
	selected  *T
	searching bool
	options   []selectOption[T]
}

// selectOption is an option built in the current Popup pass.
type selectOption[T comparable] struct {
	value T
	item  ui.Element
}

// Popup shows a themed, shadowed panel while the select is open. The callback
// can override its appearance and build a SearchField followed by filtered Items.
// The panel is never taller than the window: build a long list of Items in a
// ScrollView with Shrink(1) so it scrolls inside the panel. It returns an
// absent Element when closed.
func (s *SelectParts[T]) Popup(build func(panel ui.Element)) ui.Element {
	t := s.c.Theme()
	s.options = s.options[:0]
	popup := s.SelectParts.Popup(func(panel ui.Element) {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		panel.Padding(t.Space(1)).Radius(t.Radius*1.5).Material(glass.Glass{Tint: t.Background.Alpha(.92)}).Border(1, t.Border).
			Shadow(0, t.Space(1), t.Space(4), 0, style.RGBA(0, 0, 0, 0.14))
		build(panel)
	})
	if s.searching {
		s.highlightResult()
	}
	return popup
}

// highlightResult keeps the highlight on a filtered option: MyGo's arrows move
// from the highlighted option and do not bring back one the query filtered out.
func (s *SelectParts[T]) highlightResult() {
	first := -1
	for i, option := range s.options {
		if option.item.Highlighted() {
			return
		}
		if first < 0 && !option.item.IsDisabled() {
			first = i
		}
	}
	if first >= 0 {
		s.Highlight(s.options[first].value)
	}
}

// Item creates a themed option with the same neutral selected face as SidebarItem.
// Unselected options use a weaker neutral face while hovered. The caller
// supplies its label and children.
func (s *SelectParts[T]) Item(value T) ui.Element {
	t := s.c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(t.Text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	item := s.SelectParts.Item(value).Style(style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), style.Background(style.Transparent), style.TextColor(t.Text))
	s.options = append(s.options, selectOption[T]{value, item})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if value == *s.selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		item.Background(t.Text.Alpha(.1))
	} else if item.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		item.Background(t.Text.Alpha(.04))
	}
	return item
}

// SearchField adds an optional search input inside Popup. Give it an accessible
// Label and localized Placeholder. Build only matching Items after it; an empty
// result message and query reset policy belong to the caller. The highlight
// moves to the first enabled result when filtering removes its option. Down or
// Up returns focus to the trigger, where MyGo handles option navigation and
// selection.
func (s *SelectParts[T]) SearchField(query *string) ui.Element {
	t := s.c.Theme()
	s.searching = true
	// TODO(mygo 1.0): TextBox reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
	// TODO(mygo 1.0): .Border(t.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Radius) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Margin(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	input := TextBox(query, TextBoxOptions{LeadingIcon: lucide.Search()}).
		Style(style.Width(style.Fill), style.BorderWidth(1), style.BorderColor(t.Border), style.Radius(t.Radius), style.Margin(0, 0, t.Space(1.5), 0)).AutoFocus()
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	if input.Shortcut(0, ui.KeyDown) || input.Shortcut(0, ui.KeyUp) {
		// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
		s.Trigger.Focus()
	}
	return input
}

// Select creates a drop-down choosing *selected from options the caller
// builds in Popup with Item. The trigger, popup and items have Onevra styling:
//
//	sel := components.Select(c, &choice)
//	sel.Trigger.Children(func() { components.Text(c, string(choice)).SingleLine() })
//	sel.Popup(func(panel ui.Element) {
//		for _, opt := range options {
//			item := sel.Item(opt)
//			item.Children(func() { components.Text(c, string(opt)).SingleLine() })
//		}
//	})
//
// The trigger's Changed reports a new choice.
func Select[T comparable](selected *T) *SelectParts[T] {
	c := ui.Current()
	sel := ui.SelectBase(selected)
	styleSelectTrigger(sel.Trigger)
	return &SelectParts[T]{SelectParts: sel, c: c, selected: selected}
}

func styleSelectTrigger(b ui.Element) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	b.Padding(t.Space(1.5), t.Space(6), t.Space(1.5), t.Space(2.5)).Radius(t.Radius)
	// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
	b.Justify(style.Start)
	bg := style.Palette.Surface
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	if !b.IsDisabled() {
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case b.Pressed():
			bg = style.Palette.SurfacePressed
		case b.Hovered():
			bg = style.Palette.SurfaceHover
		}
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Background(bg).TextColor(style.Palette.Text).Border(1, style.Palette.Border)
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		s := t.Space(2)
		cx := r.X + r.W - t.Space(3)
		cy := r.Y + r.H/2
		var path ui.Path
		path.MoveTo(cx-s*0.35, cy-s*0.15).LineTo(cx, cy+s*0.2).LineTo(cx+s*0.35, cy-s*0.15)
		p.StrokePath(&path, 1.5, style.Palette.TextMuted)
	})
	dimmed(b)
}
