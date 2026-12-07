package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// pickerTrigger shares the TextBox-like face of date and time pickers.
)

func pickerTrigger(icon *ui.SVG) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .MinWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.ButtonBase().Style(s.MinWidth(t.Space(36)), s.Justify(s.Start)).Role(ui.RolePopUpButton)
	border := s.Palette.Border
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	if !e.IsDisabled() {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case e.Focused():
			border = s.Palette.Accent
		case e.Hovered():
			border = t.Border.Mix(t.Text, .25)
		}
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	e.Padding(t.Space(1.5), t.Space(2.5), t.Space(1.5), t.Space(8)).
		Radius(t.Radius).Background(s.Palette.Surface.Alpha(0.5)).Border(1, border).TextColor(s.Palette.Text)
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		size := t.Space(4)
		p.Icon(icon, ui.Rect{X: r.X + t.Space(2.5), Y: r.Y + (r.H-size)/2, W: size, H: size}, s.Palette.TextMuted)
	})
	return dimmed(e)
}
