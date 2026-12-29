package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ToggleButton creates a button that toggles on by click or focused Space.
// OnChange reports user changes. The label is also the accessible name; for
// custom content, pass an empty label and use Label and Children.
// It uses one standard size, at least TouchMin high under a coarse pointer, a
// quiet off face and an accent-filled on face.
func ToggleButton(on *ui.Signal[bool], label string) ui.Element {
	b := ui.ToggleBase(on)
	b.Style(themed(func(t *ui.Theme) s.Attr {
		face := s.Of(s.Background(s.Transparent), s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
		if on.Get() {
			// The border follows the fill, so it follows the press too.
			face = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.Accent),
				s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover)),
				s.Pressed(s.Background(s.Palette.AccentPressed), s.BorderColor(s.Palette.AccentPressed)))
		}
		return s.Of(s.Padding(t.Space(1.5), t.Space(3.5)), s.Radius(t.Radius), s.BorderWidth(1), s.MinHeight(TouchMin()), face)
	}))
	if label != "" {
		b.Label(label)
		b.Children(func() { Text(label).Style(s.SingleLine(true)) })
	}
	return dimmed(b)
}
