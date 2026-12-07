package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// Radio creates a radio button that selects value into *selected, with a
	// label. The label is also the accessible name.
)

func Radio[T comparable](selected *T, value T, label string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.RadioBase(selected, value).Style(s.Gap(t.Space(2))).FocusRing(false)
	on, focus := *selected == value, row.FocusVisible()
	row.Children(func() {
		// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		dot := ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)), s.NoShrink(true))
		border := t.Border.Mix(t.Text, 0.25)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if !on && row.Hovered() {
			border = s.Palette.Accent
		}
		if on {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			dot.Background(s.Palette.Accent)
		} else {
			// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			dot.Background(s.Palette.Surface).Border(1, border)
		}
		dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if on {
				d := t.Space(1.5)
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, s.Palette.AccentText, d/2)
			}
			if focus {
				// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
				p.FocusRing(r, [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
			}
		})
		if label != "" {
			row.Label(label)
			Text(label)
		}
	})
	return dimmed(row)
}
