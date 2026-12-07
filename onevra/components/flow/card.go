package flow

import (
	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CardRadius rounds Card's corners; the selection ring follows it.
const CardRadius = 14

// CardOptions describes a Card; every region is a slot. Width defaults to
// 240 DIPs. Header builds a small row at the top, such as a status;
// Leading builds content before the body, such as an icon tile; Body
// builds the main content, or else Title and Description show, each on one
// line; Trailing builds content after the body, such as a badge or menu;
// Footer builds a small muted row at the bottom, such as counts. A nonzero
// Border replaces the theme's soft border color, as for a status.
type CardOptions struct {
	Width                   float32
	Title, Description      string
	Header, Leading, Footer func()
	Body, Trailing          func()
	Border                  s.Color
}

// Card builds the default node face for Node.Content: a softly shadowed,
// rounded surface with optional header, leading, body, trailing and footer
// content.
func Card(opts CardOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	width := opts.Width
	if width <= 0 {
		width = 240
	}
	border := opts.Border
	if border == (s.Color{}) {
		border = s.Palette.Border.Alpha(.7)
	}
	small := t.Rem(.85)
	body := opts.Body
	if body == nil && (opts.Title != "" || opts.Description != "") {
		body = func() {
			if opts.Title != "" {
				components.Text(opts.Title).SingleLine().FontWeight(600)
			}
			if opts.Description != "" {
				components.Text(opts.Description).SingleLine().FontSize(small).TextColor(s.Palette.TextMuted)
			}
		}
	}
	// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Shadow(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Width(width), s.Padding(t.Space(3)), s.Gap(t.Space(2.5)), s.Radius(CardRadius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(border), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(.5), Blur: t.Space(3), Spread: 0, Color: s.RGBA(0, 0, 0, .05)})).Children(func() {
		if opts.Header != nil {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FontSize(small) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.FontSize(small)).Children(func() { opts.Header() })
		}
		if opts.Leading != nil || body != nil || opts.Trailing != nil {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2.5))).Children(func() {
				if opts.Leading != nil {
					opts.Leading()
				}
				// TODO(mygo 1.0): .Gap(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(.5))).Children(func() {
					if body != nil {
						body()
					}
				})
				if opts.Trailing != nil {
					opts.Trailing()
				}
			})
		}
		if opts.Footer != nil {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .FontSize(small) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(3)), s.FontSize(small), s.TextColor(s.Palette.TextMuted)).Children(func() { opts.Footer() })
		}
	})
}
