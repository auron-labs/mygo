package components

import (
	"math"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// RatingControl keeps Rating's handlers apart from Element styling.
type RatingControl struct {
	ui.Element
}

// OnChange runs fn after the user changes the value, not after initial
// clamping or the application setting it.
func (r *RatingControl) OnChange(fn func()) *RatingControl {
	r.Element.OnChange(fn)
	return r
}

// Rating creates max stars bound to an application-owned integer. Values are
// clamped to [0, max]; a negative max means zero stars. A nil value is invalid.
// Clicking the selected star clears the rating. Arrows, Home and End operate
// on the focused control. Label supplies its accessible name. Follow user
// changes with OnChange on the control. Key a parent for identity.
func Rating(value *ui.Signal[int], maximum int) *RatingControl {
	if value == nil {
		panic("components.Rating: nil value")
	}
	maximum = max(0, maximum)
	ui.Watch(value.Get, func(v, _ int) {
		if clamped := min(maximum, max(0, v)); clamped != v {
			value.Set(clamped)
		}
	})
	r := &RatingControl{Element: ui.Row().Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(.5)) })).Focusable().Role(ui.RoleSlider)}
	set := func(v int) {
		v = min(maximum, max(0, v))
		if v != value.Peek() {
			value.Set(v)
			r.SetChanged()
		}
	}
	r.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyRight, ui.KeyUp:
			set(value.Peek() + 1)
		case ui.KeyLeft, ui.KeyDown:
			set(value.Peek() - 1)
		case ui.KeyHome:
			set(0)
		case ui.KeyEnd:
			set(maximum)
		default:
			return false
		}
		return true
	})
	hover := ui.NewSignal(-1)
	stars := make([]ui.Element, 0, maximum)
	r.Element.Children(func() {
		for i := range maximum {
			star := ui.Box().Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1.5)), s.Height(t.Rem(1.5))) })).Role(ui.RoleNone)
			star.OnClick(func() {
				if value.Peek() == i+1 {
					set(0)
				} else {
					set(i + 1)
				}
				r.Focus()
			})
			star.OnHover(func(in bool) {
				if in {
					hover.Set(i)
				} else if hover.Peek() == i {
					hover.Set(-1)
				}
			})
			star.Draw(func(p *ui.Painter, bounds ui.Rect) {
				filled := i < value.Peek()
				color := s.Palette.Warning
				if h := hover.Peek(); h >= 0 {
					filled, color = i <= h, color.Alpha(.6)
				}
				path := ratingStar(bounds)
				if filled {
					p.FillPath(path, color)
					p.StrokePath(path, 1.2, color)
				} else {
					p.StrokePath(path, 1.2, s.Palette.TextMuted)
				}
			})
			stars = append(stars, star)
		}
	})
	ui.Effect(func() {
		value.Get()
		hover.Get()
		for _, star := range stars {
			star.Repaint()
		}
	})
	ui.Effect(func() { r.Range(0, float64(maximum), float64(value.Get())) })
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
