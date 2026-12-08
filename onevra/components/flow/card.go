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
	width := opts.Width
	if width <= 0 {
		width = 240
	}
	border := opts.Border
	if border == (s.Color{}) {
		border = s.Palette.Border.Alpha(.7)
	}
	small := func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.85)) }
	body := opts.Body
	if body == nil && (opts.Title != "" || opts.Description != "") {
		body = func() {
			if opts.Title != "" {
				components.Text(opts.Title).Style(s.SingleLine(true), s.FontWeight(600))
			}
			if opts.Description != "" {
				components.Text(opts.Description).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted), themed(small))
			}
		}
	}
	return ui.Column().Style(s.Width(width), s.Radius(CardRadius), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(border),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Padding(t.Space(3)), s.Gap(t.Space(2.5)),
				s.Shadow(s.BoxShadow{X: 0, Y: t.Space(.5), Blur: t.Space(3), Spread: 0, Color: s.RGBA(0, 0, 0, .05)}))
		})).Children(func() {
		if opts.Header != nil {
			ui.Row().Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(1.5)), small(t)) })).Children(func() { opts.Header() })
		}
		if opts.Leading != nil || body != nil || opts.Trailing != nil {
			ui.Row().Style(themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(2.5)) })).Children(func() {
				if opts.Leading != nil {
					opts.Leading()
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(.5)) })).Children(func() {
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
			ui.Row().Style(s.TextColor(s.Palette.TextMuted), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(3)), small(t)) })).Children(func() { opts.Footer() })
		}
	})
}

// themed gives style attributes that depend on the theme's metrics, which a
// style made once could not follow.
func themed(attrs func(t *ui.Theme) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return attrs(ui.Current().Theme()) })
}
