package components

import (
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SelectParts composes MyGo's select behavior with a themed popup and an
// optional search field. Applications own the query, filtering and option text.
// Embedded MyGo parts retain trigger, item and open-state behavior.
type SelectParts[T comparable] struct {
	*ui.SelectParts[T]
}

// Popup shows a themed, shadowed panel while the select is open. The callback
// runs each time it opens, can override the panel's appearance and build a
// SearchField followed by Items; filter them with ui.For over the query signal.
// The panel is never taller than the window: build a long list of Items in a
// ScrollView with Shrink(1) so it scrolls inside the panel.
func (sel *SelectParts[T]) Popup(build func(panel ui.Element), place ...ui.Placement) {
	sel.SelectParts.Popup(func(panel ui.Element) {
		panel.Style(
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			themed(func(t *ui.Theme) s.Attr {
				return s.Of(s.Padding(t.Space(1)), s.Radius(t.Radius*1.5),
					s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(4), Color: s.RGBA(0, 0, 0, 0.14)}))
			}),
		).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)})
		build(panel)
	}, place...)
}

// Item creates a themed option with the same neutral selected face as SidebarItem.
// Unselected options use a weaker neutral face while hovered or highlighted by
// the keys. The caller supplies its label and children.
func (sel *SelectParts[T]) Item(value T) ui.Element {
	return sel.SelectParts.Item(value).Style(
		s.Background(s.Transparent), s.TextColor(s.Palette.Text),
		themed(func(t *ui.Theme) s.Attr { return s.Of(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)) }),
		s.Hover(s.Background(s.Palette.Text.Alpha(.04))),
		s.Focused(s.Background(s.Palette.Text.Alpha(.04))),
		s.Checked(s.Background(s.Palette.Text.Alpha(.1))),
	)
}

// SearchField adds an optional search input inside Popup. Give it an accessible
// Label and localized Placeholder. Build only matching Items after it; an empty
// result message and query reset policy belong to the caller. Down or Up moves
// from the input to the options, where MyGo handles navigation and selection.
func (sel *SelectParts[T]) SearchField(query *ui.Signal[string]) *TextBoxControl {
	box := TextBox(query, TextBoxOptions{LeadingIcon: lucide.Search()}).AutoFocus()
	box.Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		themed(func(t *ui.Theme) s.Attr { return s.Of(s.Radius(t.Radius), s.Margin(0, 0, t.Space(1.5), 0)) }))
	return box
}

// Select creates a drop-down choosing selected from options the caller
// builds in Popup with Item. The trigger, popup and items have Onevra styling:
//
//	sel := components.Select(choice)
//	sel.Trigger.Children(func() { components.Text(string(choice.Get())).Style(s.SingleLine(true)) })
//	sel.Popup(func(panel ui.Element) {
//		for _, opt := range options {
//			sel.Item(opt).Children(func() { components.Text(string(opt)).Style(s.SingleLine(true)) })
//		}
//	})
//
// The trigger's OnChange reports a new choice.
func Select[T comparable](selected *ui.Signal[T]) *SelectParts[T] {
	sel := ui.SelectBase(selected)
	styleSelectTrigger(sel.Trigger)
	return &SelectParts[T]{SelectParts: sel}
}

func styleSelectTrigger(b ui.Element) ui.Element {
	b.Style(
		s.Justify(s.Start), s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Padding(t.Space(1.5), t.Space(6), t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))
		}),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	b.DrawOver(selectTriggerChevron)
	return dimmed(b)
}

func selectTriggerChevron(p *ui.Painter, r ui.Rect) {
	t := p.Theme()
	size := t.Space(2)
	cx := r.X + r.W - t.Space(3)
	cy := r.Y + r.H/2
	var path ui.Path
	path.MoveTo(cx-size*0.35, cy-size*0.15).LineTo(cx, cy+size*0.2).LineTo(cx+size*0.35, cy-size*0.15)
	p.StrokePath(&path, 1.5, s.Palette.TextMuted)
}
