package sidebar

import (
	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// IconButton creates an icon-only button with a tooltip and accessible
// label. It uses MyGo's pointer, keyboard and focus behavior and can be placed
// in ui.Toolbar. Applications own the label and handle Clicked on the result.
// The face is transparent at rest; hover and press use translucent text color.
func IconButton(icon *ui.SVG, label string) ui.Element {
	return components.IconButton(icon, label, components.IconButtonPlain)
}

// iconButton varies the glyph size without shrinking the hit target, which
// takes the coarse pointer's minimum.
func iconButton(icon *ui.SVG, label string, iconSize float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	size := max(32, t.Rem(2), components.TouchMin())
	// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(size), s.Height(size), s.Radius(t.Radius), s.TextColor(s.Palette.
		TextMuted)).Label(label)
	// Paint after properties such as Disabled have been applied by the caller.
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
		if b.IsDisabled() {
			return
		}
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Pressed() {
			p.Fill(r, s.Palette.Text.Alpha(0.14), t.Radius)
		} else if b.Hovered() {
			p.Fill(r, s.Palette.Text.Alpha(0.08), t.Radius)
		}
	}).Children(func() {
		components.Icon(icon).Size(iconSize, iconSize)
	})
	components.Tooltip(b, label)
	return b
}
