package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Radio creates a radio button that selects value into selected, with a
// label. The label is also the accessible name. Under a coarse pointer its
// row is at least TouchMin high.
func Radio[T comparable](selected *ui.Signal[T], value T, label string) ui.Element {
	on := ui.NewMemo(func() bool { return selected.Get() == value })
	// The row is a group, so the dot lights up as the pointer comes over its
	// label too, and the dot rings the focus.
	row := ui.RadioBase(selected, value).Group().FocusRing(false)
	row.Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(2)), s.MinHeight(TouchMin())) }))
	row.Children(func() {
		dot := ui.Box().Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr {
			face := s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(t.Border.Mix(t.Text, 0.25)),
				s.GroupHover(s.BorderColor(s.Palette.Accent)))
			if on.Get() {
				face = s.Background(s.Palette.Accent)
			}
			return s.Of(s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(2)), face)
		}))
		dot.DrawOver(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			if on.Peek() {
				d := t.Space(1.5)
				p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, s.Palette.AccentText, d/2)
			}
			if row.FocusVisible() {
				p.FocusRing(r, t.Radius)
			}
		})
		ui.Effect(func() { on.Get(); row.FocusVisible(); dot.Repaint() })
		if label != "" {
			row.Label(label)
			Text(label)
		}
	})
	return dimmed(row)
}
