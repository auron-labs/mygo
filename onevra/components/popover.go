package components

import (
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Popover builds a non-modal panel anchored below anchor, flipping above it when
// needed. Applications own open and trigger activation and call Popover every
// frame after building the anchor. The returned Element is absent while closed.
// MyGo owns positioning, focus order and Escape/outside-press dismissal; outside
// presses continue to the underlying control. Pressing the anchor does not
// dismiss the panel automatically.
//
// build styles the panel and creates its children. It may override placement
// with AttachTo. The panel is never taller than the window; put long content
// in a ScrollView with Shrink(1) so it scrolls inside the panel. Keep anchor and panel
// handles within the current build pass and use keyed parents for independent
// popovers. Label the panel in build when an accessible name is needed.
func Popover(anchor ui.Element, open *bool, build func(panel ui.Element)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.PopoverBase(anchor, open, func(panel ui.Element) {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Column is an attribute now: put s.Direction(s.Vertical) in the element's Style, given a signal or a function of the state
		panel.Column().Padding(t.Space(4)).Gap(t.Space(3)).
			Margin(t.Space(1), 0, 0, 0).Radius(t.Radius*1.5).
			Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)}).TextColor(s.Palette.Text).Border(1, s.Palette.Border).
			Shadow(0, t.Space(1), t.Space(4), 0, s.RGBA(0, 0, 0, .14))
		if build != nil {
			build(panel)
		}
	})
}
