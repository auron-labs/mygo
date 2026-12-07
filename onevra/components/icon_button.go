package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// IconButtonStyle selects an icon button's face.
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
// handle OnClick on the result; MyGo owns its pointer, keyboard and focus
// behavior.
//
// IconButtonPlain keeps a transparent face and tints it on hover and press.
// IconButtonToolbar keeps the raised, shadowed face of ButtonToolbar, matching
// TabsSegmented's chosen segment. IconButtonCompact shrinks the plain face;
// under a coarse pointer every style still takes TouchMin's square, keeping
// its smaller glyph.
func IconButton(icon *ui.SVG, label string, style IconButtonStyle) ui.Element {
	// The square and glyph sizes follow the theme and the pointer.
	compact := style == IconButtonCompact
	square := func(t *ui.Theme) float32 {
		if compact {
			return max(20, t.Rem(1.25), TouchMin())
		}
		return max(32, t.Rem(2), TouchMin())
	}
	glyph := func(t *ui.Theme) float32 {
		switch {
		case compact:
			return t.Rem(.875)
		case style == IconButtonToolbar:
			return t.Rem(1.125)
		}
		return t.Rem(1.25)
	}
	var b ui.Element
	if style == IconButtonToolbar {
		b = Button("", ButtonToolbar).Label(label)
		b.Style(s.Padding(0))
	} else {
		b = ui.ButtonBase().Label(label)
		b.Style(
			s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorDefault),
			s.Hover(s.Background(s.Palette.Text.Alpha(0.08))),
			s.Pressed(s.Background(s.Palette.Text.Alpha(0.14))),
			themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }))
	}
	b.Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(square(t)), s.Height(square(t))) }))
	b.Children(func() {
		Icon(icon).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(glyph(t)), s.Height(glyph(t))) }))
	})
	Tooltip(b, label)
	return b
}
