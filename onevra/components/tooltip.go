package components

import (
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Tooltip attaches a non-interactive text hint to anchor. Call it each frame
// after building the anchor; both handles belong to the current build pass.
// MyGo owns hover delay, keyboard-focus activation, dismissal and positioning
// above the anchor (or below when space is limited).
//
// The text also becomes anchor's accessible description. To provide a different
// description, call anchor.Description after Tooltip. Empty text does nothing.
// The returned tip is invalid while hidden. Use Popover for interactive content.
func Tooltip(anchor ui.Element, text string) ui.Element {
	if text == "" || !anchor.Valid() {
		return ui.Element{}
	}
	anchor.Description(text)
	// TODO(mygo 1.0): ui.TooltipBase takes the tip's text in 1.0, which also names the anchor for assistive technology: ui.TooltipBase(anchor, text, fn)
	return ui.TooltipBase(anchor, func(tip ui.Element) {
		styleTip(tip).Children(func() { Text(text) })
	})
}

// styleTip gives a tip from ui.TooltipBase Tooltip's face.
func styleTip(tip ui.Element) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
	// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .MaxWidth is an attribute now: put s.MaxWidth(…) in the element's Style, given a signal or a function of the state
	return tip.MaxWidth(t.Space(80)).Padding(t.Space(1.5), t.Space(2)).
		Radius(t.Radius).Material(glass.Glass{Style: glass.Clear, Tint: s.Palette.Text}).TextColor(s.Palette.Background).
		FontSize(t.FontSize-1).
		Shadow(0, t.Space(.5), t.Space(2), 0, s.RGBA(0, 0, 0, .14))
}
