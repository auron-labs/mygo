package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Checkbox creates a check box toggling checked, with a label. The label is
// also the accessible name. Under a coarse pointer its row is at least
// TouchMin high.
func Checkbox(checked *ui.Signal[bool], label string) ui.Element {
	// The row is a group, so the box lights up as the pointer comes over its
	// label too, and the box rings the focus.
	row := ui.CheckboxBase(checked).Group().FocusRing(false)
	row.Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(2)), s.MinHeight(TouchMin())) }))
	row.Children(func() {
		box := ui.Box().PassThrough(true).Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr {
			face := s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(t.Border.Mix(t.Text, 0.25)),
				s.GroupHover(s.BorderColor(s.Palette.Accent)))
			if checked.Get() {
				face = s.Background(s.Palette.Accent)
			}
			return s.Of(s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(t.Space(1)), face)
		}))
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			if ui.Untrack(checked.Get) {
				var path ui.Path
				path.MoveTo(r.X+r.W*0.22, r.Y+r.H*0.52).
					LineTo(r.X+r.W*0.42, r.Y+r.H*0.71).
					LineTo(r.X+r.W*0.78, r.Y+r.H*0.31)
				p.StrokePath(&path, t.Space(0.5), s.Palette.AccentText)
			}
			if row.FocusVisible() {
				p.FocusRing(r, t.Radius)
			}
		})
		ui.Effect(func() { checked.Get(); row.FocusVisible(); box.Repaint() })
		if label != "" {
			row.Label(label)
			Text(label)
		}
	})
	return dimmed(row)
}
