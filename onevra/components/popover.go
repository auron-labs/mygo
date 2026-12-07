package components

import (
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Popover shows a non-modal panel anchored below anchor while open is true,
// flipping above it when needed. Applications own open and trigger
// activation. MyGo owns positioning, focus order and Escape/outside-press
// dismissal, which set open to false; outside presses continue to the
// underlying control. Pressing the anchor does not dismiss the panel, so an
// anchor that toggles open closes it.
//
// build runs each time the panel opens, to style the panel and create its
// children. place overrides the placement. The panel is never taller than
// the window; put long content in a ScrollView with Shrink(1) so it scrolls
// inside the panel. Label the panel in build when an accessible name is needed.
func Popover(anchor ui.Element, open *ui.Signal[bool], build func(panel ui.Element), place ...ui.Placement) {
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(
			s.Direction(s.Vertical), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			themed(func(t *ui.Theme) s.Attr {
				return s.Of(s.Padding(t.Space(4)), s.Gap(t.Space(3)), s.Radius(t.Radius*1.5),
					s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(4), Color: s.RGBA(0, 0, 0, .14)}))
			}),
		).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)})
		if build != nil {
			build(panel)
		}
	}, place...)
}
