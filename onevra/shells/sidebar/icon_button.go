package sidebar

import (
	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// IconButton creates an icon-only button with a tooltip and accessible
// label. It uses MyGo's pointer, keyboard and focus behavior and can be placed
// in ui.Toolbar. Applications own the label and handle OnClick on the result.
// The face is transparent at rest; hover and press use translucent text color.
func IconButton(icon *ui.SVG, label string) ui.Element {
	return components.IconButton(icon, label, components.IconButtonPlain)
}

// iconButton varies the glyph size without shrinking the hit target, which
// takes the coarse pointer's minimum.
func iconButton(icon *ui.SVG, label string, iconSize func(t *ui.Theme) float32) ui.Element {
	b := ui.ButtonBase().Label(label)
	b.Style(
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.Text.Alpha(0.08))),
		s.Pressed(s.Background(s.Palette.Text.Alpha(0.14))),
		themed(func(t *ui.Theme) s.Attr {
			size := max(32, t.Rem(2), components.TouchMin())
			return s.Of(s.Width(size), s.Height(size), s.Radius(t.Radius))
		}))
	b.Children(func() {
		components.Icon(icon).Style(themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Width(iconSize(t)), s.Height(iconSize(t)))
		}))
	})
	components.Tooltip(b, label)
	return b
}
