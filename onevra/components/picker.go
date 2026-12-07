package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// pickerTrigger shares the TextBox-like face of date and time pickers.
func pickerTrigger(icon *ui.SVG) ui.Element {
	e := ui.ButtonBase().Role(ui.RolePopUpButton)
	e.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.NoShrink(true), s.Cursor(s.CursorDefault))
	e.Style(
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text), s.Background(s.Palette.Surface.Alpha(0.5)),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.MinWidth(t.Space(36)), s.Padding(t.Space(1.5), t.Space(2.5), t.Space(1.5), t.Space(8)), s.Radius(t.Radius),
				s.Hover(s.BorderColor(t.Border.Mix(t.Text, .25))))
		}),
		s.Focused(s.BorderColor(s.Palette.Accent)),
	)
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		size := t.Space(4)
		p.Icon(icon, ui.Rect{X: r.X + t.Space(2.5), Y: r.Y + (r.H-size)/2, W: size, H: size}, s.Palette.TextMuted)
	})
	return dimmed(e)
}
