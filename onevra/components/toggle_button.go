package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// ToggleButton creates a button that toggles *on by click or focused Space.
	// Changed reports user changes. The label is also the accessible name; for
	// custom content, pass an empty label and use Label and Children.
	// It uses one standard size, a quiet off face and an accent-filled on face.
	// Key a parent container for stable identity, as styling is resolved here.
)

func ToggleButton(on *bool, label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ToggleBase(on).Style(s.Padding(t.Space(1.5), t.Space(3.5)))
	bg, hover, pressed, fg, border := s.Color{}, s.Palette.SurfaceHover, s.Palette.SurfacePressed, s.Palette.Text, s.Palette.Border
	if *on {
		bg, hover, pressed, fg = s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed, s.Palette.AccentText
	}
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	if !b.IsDisabled() {
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case b.Pressed():
			bg = pressed
		case b.Hovered():
			bg = hover
		}
	}
	if *on {
		border = bg
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	b.Radius(t.Radius).Background(bg).TextColor(fg).Border(1, border)
	if label != "" {
		b.Label(label)
		b.Children(func() { Text(label).SingleLine() })
	}
	return dimmed(b)
}
