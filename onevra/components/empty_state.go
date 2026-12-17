package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// EmptyStateOptions configures an EmptyState. Only the title is required.
type EmptyStateOptions struct {
	// Icon is drawn in the tinted tile; the tile is omitted when nil.
	Icon *ui.SVG
	// Description explains the state under the title, wrapping at a readable
	// width.
	Description string
	// Actions builds the buttons shown under the text.
	Actions func()
	// Tone tints the tile. BadgeNeutral, the default, is a quiet surface; use
	// BadgeDanger for a view that failed to load.
	Tone BadgeTone
	// Compact shrinks the tile and spacing for lists and popovers.
	Compact bool
	// Details is technical text, such as an error message, kept behind a
	// disclosure. It is selectable and set in a monospace font.
	Details string
	// DetailsLabel names the disclosure; empty means the localized "Details".
	DetailsLabel string
}

// EmptyState creates a centered placeholder for a view with nothing to show,
// because it is empty, filtered or failed to load: an icon in a round tile, a
// title, an optional description and optional actions. It fills the space its
// parent gives it and centers its content there; Style it to change that.
func EmptyState(title string, options ...EmptyStateOptions) ui.Element {
	if len(options) > 1 {
		panic("components.EmptyState: at most one options value")
	}
	var o EmptyStateOptions
	if len(options) == 1 {
		o = options[0]
	}
	// Spacing, tile and icon sizes in theme units.
	pad, gap, tile, glyph := float32(8), float32(2), float32(14), float32(6)
	if o.Compact {
		pad, gap, tile, glyph = 4, 1.5, float32(9), float32(4.5)
	}
	label := o.DetailsLabel
	if label == "" {
		label = localized().Details
	}
	e := ui.Column().Style(
		s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center), s.TextAlign(s.Center),
		themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(gap)), s.Padding(t.Space(pad))) }))
	e.Children(func() {
		if o.Icon != nil {
			ui.Row().Style(
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				themed(func(t *ui.Theme) s.Attr {
					return s.Of(s.Width(t.Space(tile)), s.Height(t.Space(tile)), s.Radius(t.Space(tile)), emptyStateTile(t, o.Tone))
				})).Children(func() {
				Icon(o.Icon).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(glyph)), s.Height(t.Space(glyph))) }))
			})
		}
		Text(title).Style(
			s.FontWeight(600), s.TextAlign(s.Center), s.MaxWidth(s.Percent(100)),
			themed(func(t *ui.Theme) s.Attr {
				if o.Compact {
					return s.FontSize(t.Rem(.9))
				}
				return s.FontSize(t.Rem(1.1))
			}))
		if o.Description != "" {
			Text(o.Description).Style(
				s.TextAlign(s.Center), s.TextColor(s.Palette.TextMuted),
				themed(func(t *ui.Theme) s.Attr {
					return s.Of(s.MaxWidth(t.Rem(28)), s.FontSize(t.Rem(.9)))
				}))
		}
		if o.Details != "" {
			open := ui.NewSignal(false)
			Collapsible(label, open, CollapsibleOptions{}, func() {
				Text(o.Details).Style(
					s.Font("monospace"), s.TextAlign(s.Start), s.TextColor(s.Palette.TextMuted),
					themed(func(t *ui.Theme) s.Attr {
						return s.Of(s.MaxWidth(t.Rem(32)), s.FontSize(t.Rem(.8)))
					}))
			}).Root.Style(s.Align(s.Center))
		}
		if o.Actions != nil {
			ui.Row().Style(
				s.Align(s.Center), s.Justify(s.Center), s.Wrap(true),
				themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(2)), s.Margin(t.Space(1), 0, 0, 0)) })).Children(o.Actions)
		}
	})
	return e
}

// emptyStateTile returns the tile's fill and icon color: a quiet tint of the
// text, which stands out from any surface the state sits on, or the tone's
// tint as Badge draws it.
func emptyStateTile(t *ui.Theme, tone BadgeTone) s.Attr {
	if tone == BadgeNeutral {
		return s.Of(s.Background(t.Background.Mix(t.Text, .07)), s.TextColor(s.Palette.TextMuted))
	}
	return badgeColors(t, tone)
}
