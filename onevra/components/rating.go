package components

import (
	"math"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// RatingControl retains value changes separately from Element styling.
type RatingControl struct {
	ui.Element
	changed bool
}

// Changed reports a user-driven value change, not initial clamping.
func (r *RatingControl) Changed() bool { return r.changed }

// Rating creates max stars bound to an application-owned integer. Values are
// clamped to [0, max]; a negative max means zero stars. A nil value is invalid.
// Clicking the selected star clears the rating. Arrows, Home and End operate
// on the focused control. Label supplies its accessible name. Keep the control
// to query Changed after applying Element methods. Key a parent for identity.
func Rating(value *int, maximum int) *RatingControl {
	c := ui.Current()
	if value == nil {
		panic("components.Rating: nil value")
	}
	maximum = max(0, maximum)
	*value = min(maximum, max(0, *value))
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	r := &RatingControl{Element: ui.Row().Style(s.Gap(t.Space(.5)), s.NoShrink(true)).Focusable().Role(ui.RoleSlider)}
	set := func(v int) {
		v = min(maximum, max(0, v))
		if v != *value {
			*value, r.changed = v, true
		}
	}
	if !r.IsDisabled() {
		switch {
		case r.Shortcut(0, ui.KeyRight), r.Shortcut(0, ui.KeyUp):
			set(*value + 1)
		case r.Shortcut(0, ui.KeyLeft), r.Shortcut(0, ui.KeyDown):
			set(*value - 1)
		case r.Shortcut(0, ui.KeyHome):
			set(0)
		case r.Shortcut(0, ui.KeyEnd):
			set(maximum)
		}
	}
	hover := -1
	r.Element.Children(func() {
		for i := range maximum {
			// TODO(mygo 1.0): .Size(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			star := ui.Box().Style(s.Width(t.Rem(1.5)), s.Height(t.Rem(1.5)), s.NoShrink(true)).Role(ui.RoleNone)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if star.Clicked() && !r.IsDisabled() {
				if *value == i+1 {
					set(0)
				} else {
					set(i + 1)
				}
				r.Focus()
			}
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if star.Hovered() && !r.IsDisabled() {
				hover = i
			}
			star.Draw(func(p *ui.Painter, bounds ui.Rect) {
				filled := i < *value
				color := s.Palette.Warning
				if hover >= 0 {
					filled, color = i <= hover, color.Alpha(.6)
				}
				path := ratingStar(bounds)
				if filled {
					p.FillPath(path, color)
					p.StrokePath(path, 1.2, color)
				} else {
					p.StrokePath(path, 1.2, s.Palette.TextMuted)
				}
			})
		}
	})
	r.Range(0, float64(maximum), float64(*value))
	dimmed(r.Element)
	return r
}

func ratingStar(r ui.Rect) *ui.Path {
	var path ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	outer, inner := min(r.W, r.H)*.44, min(r.W, r.H)*.19
	for i := range 10 {
		radius := outer
		if i%2 != 0 {
			radius = inner
		}
		angle := float64(i)*math.Pi/5 - math.Pi/2
		x, y := cx+radius*float32(math.Cos(angle)), cy+radius*float32(math.Sin(angle))
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}
