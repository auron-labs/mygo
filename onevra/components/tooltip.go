package components

import (
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Tooltip attaches a non-interactive text hint to anchor. Call it once, when
// building the anchor. MyGo owns hover delay, keyboard-focus activation,
// dismissal and positioning above the anchor (or below when space is limited).
//
// The text also becomes anchor's accessible description. text is a string, or
// a function, signal or memo giving one; the tip shows only while it is not
// empty. Use Popover for interactive content.
func Tooltip[V ui.StringValue](anchor ui.Element, text V) {
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(
			s.TextColor(s.Palette.Background),
			themed(func(t *ui.Theme) s.Attr {
				return s.Of(s.MaxWidth(t.Space(80)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius), s.FontSize(t.FontSize-1),
					s.Shadow(s.BoxShadow{Y: t.Space(.5), Blur: t.Space(2), Color: s.RGBA(0, 0, 0, .14)}))
			}),
		).Material(glass.Glass{Style: glass.Clear, Tint: s.Palette.Text})
		ui.Text(text)
	})
}
