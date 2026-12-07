package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// IconButtonStyle selects an icon button's face.
)

type IconButtonStyle int

const (
	// IconButtonPlain tints a transparent face on hover and press.
	IconButtonPlain IconButtonStyle = iota
	// IconButtonToolbar raises the face, shadowed, as the chosen segment of a
	// segmented tab list is raised.
	IconButtonToolbar
	// IconButtonCompact is IconButtonPlain at a smaller square, for dense
	// rows such as a SidebarSectionWithActions heading.
	IconButtonCompact
)

// IconButton creates an icon-only button with an accessible label and a
// tooltip. It uses one theme-scaled square size. Applications own the label and
// handle Clicked on the result; MyGo owns its pointer, keyboard and focus
// behavior.
//
// IconButtonPlain keeps a transparent face and tints it on hover and press.
// IconButtonToolbar keeps the raised, shadowed face of ButtonToolbar, matching
// TabsSegmented's chosen segment. IconButtonCompact shrinks the plain face;
// under a coarse pointer every style still takes TouchMin's square, keeping
// its smaller glyph.
func IconButton(icon *ui.SVG, label string, style IconButtonStyle) ui.Element {
	c := ui.Current()
	t := c.Theme()
	size, glyph := max(32, t.Rem(2), TouchMin()), t.Rem(1.25)
	if style == IconButtonCompact {
		size, glyph = max(20, t.Rem(1.25), TouchMin()), t.Rem(.875)
	}
	var b ui.Element
	switch style {
	case IconButtonToolbar:
		// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b = Button("", ButtonToolbar).Label(label).Style(s.Width(size), s.Height(size), s.Padding(0))
		b.Children(func() {
			// TODO(mygo 1.0): .Size(t.Rem(1.125)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			Icon(icon).Style(s.Width(t.Rem(1.125)), s.Height(t.Rem(1.125)))
		})
	default:
		// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b = ui.ButtonBase().Style(s.Width(size), s.Height(size), s.Radius(t.Radius), s.TextColor(s.Palette.TextMuted)).Label(label)
		// Resolve the face in the build pass's paint, after the caller applies
		// properties such as Disabled; later paint-only passes, such as an
		// exiting Dialog's copy, reuse it rather than the expired handle.
		var face s.Color
		resolved := false
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			if !resolved {
				resolved = true
				// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
				// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				switch {
				case b.IsDisabled():
				case b.Pressed():
					face = s.Palette.Text.Alpha(0.14)
				case b.Hovered():
					face = s.Palette.Text.Alpha(0.08)
				}
			}
			if face.A > 0 {
				p.Fill(r, face, t.Radius)
			}
		}).Children(func() {
			// TODO(mygo 1.0): .Size(glyph) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			Icon(icon).Style(s.Width(glyph), s.Height(glyph))
		})
	}
	Tooltip(b, label)
	return b
}
