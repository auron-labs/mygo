package components

import (
	"math"
	"time"

	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SwitchOptions controls the visible label independently of the accessible name.
type SwitchOptions struct {
	// HideLabel hides the adjacent text while retaining the switch's accessible name.
	HideLabel bool
	// Compact draws a smaller switch for dense rows, such as table cells and
	// toolbars. Its knob grows into the same glass lens, scaled with it.
	Compact bool
	// OnColor is the track's color when the switch is on. The zero value
	// uses the theme's accent.
	OnColor s.Color
}

// switchDrag follows one press of a switch: when and where it began,
// whether on the knob (grab), the knob's position then and, once the
// pointer travels past switchDragSlop, the position it drags the knob to.
// carry keeps the lens up after a drag until the knob comes to rest. settle
// is the value a press ending in a click must leave, when that is not the
// click's own.
type switchDrag struct {
	pressed, grab, moved, carry bool
	x, from, pos                float32
	at                          time.Time
	cancelLift                  func()
	settle                      *bool
}

// switchSlide is how the knob slides across the track.
var switchSlide = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseInOut}

// switchGeo is a switch's size in a theme: its track, and its resting
// knob, a capsule a little wider than it is high, inset by in.
type switchGeo struct{ w, h, in, kh, kw, travel float32 }

func switchGeometry(t *ui.Theme, compact bool) switchGeo {
	g := switchGeo{w: t.Space(10), h: t.Space(5), in: t.Space(0.5)}
	if compact {
		g.w, g.h = t.Space(7.5), t.Space(4)
	}
	g.kh = g.h - 2*g.in
	g.kw = 1.3 * g.kh
	g.travel = g.w - 2*g.in - g.kw
	return g
}

const (
	// switchDragSlop keeps a click with a little jitter a click.
	switchDragSlop = 3
	// switchTap is how long a press lasts before the knob lifts into a
	// lens. A shorter press is a tap, which toggles; letting go of a lifted
	// knob without dragging it leaves the switch as it was.
	switchTap = 120 * time.Millisecond
	// switchLift is how long the knob takes to grow into a lens and back.
	switchLift = 150 * time.Millisecond
)

// Switch creates a switch toggling on, with a label. The label is also
// the accessible name. Under a coarse pointer its row is at least TouchMin
// high, unless Compact.
//
// A tap, Space or Enter toggles it, sliding the knob across, as does a
// click beside the knob. Holding or dragging the knob lifts it as a glass
// lens; dragging moves it along the track, and releasing settles on the
// nearer side. Letting go of a held knob without dragging it sets the lens
// down and leaves the switch as it was. After a drag, the lens sets down
// once the knob comes to rest.
func Switch(on *ui.Signal[bool], label string, options ...SwitchOptions) ui.Element {
	var o SwitchOptions
	if len(options) > 0 {
		o = options[0]
	}
	row := ui.Row().Style(themed(func(t *ui.Theme) s.Attr {
		if o.Compact {
			return s.Gap(t.Space(2))
		}
		// The track keeps its size: MyGo's finger reach covers the rest of
		// the row's height around it.
		return s.Of(s.Gap(t.Space(2)), s.MinHeight(TouchMin()))
	}))
	row.Children(func() {
		// SwitchBase toggles a copy, so that the click ending a drag can be
		// settled on the side the knob was dragged to.
		value := ui.NewSignal(on.Peek())
		ui.Watch(on.Get, func(v, _ bool) { value.Set(v) })
		sw := ui.SwitchBase(value).Style(themed(func(t *ui.Theme) s.Attr {
			g := switchGeometry(t, o.Compact)
			return s.Of(s.Width(g.w), s.Height(g.h), s.Radius(g.h/2))
		}))
		if label != "" {
			sw.Label(label)
		}
		knob := ui.AnimateTo(func() float32 { return boolToFloat(on.Get()) }, switchSlide)
		held := ui.NewAnimated(0, ui.Animation{Duration: switchLift})
		var d switchDrag

		apply := func(v bool) {
			value.Set(v)
			// Started now, not once the change reaches the Watch, so that landed
			// sees the knob moving.
			knob.Animate(boolToFloat(v), switchSlide)
			if on.Peek() != v {
				on.Set(v)
				row.SetChanged()
			}
		}
		// The lens sets down once a drag's knob has come to rest.
		landed := func() {
			if d.carry && !d.pressed && knob.Settled() {
				d.carry = false
				held.Set(0)
			}
		}
		sw.OnChange(func() {
			v := value.Peek()
			if d.settle != nil {
				v, d.settle = *d.settle, nil
			}
			apply(v)
			landed()
		})
		ui.Watch(knob.Settled, func(bool, bool) { landed() })

		sw.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			c := ui.Current()
			g := switchGeometry(c.Theme(), o.Compact)
			switch ev.Kind {
			case ui.PointerPress:
				if d.cancelLift != nil {
					d.cancelLift()
				}
				from := boolToFloat(on.Peek())
				left := g.in + from*g.travel
				d = switchDrag{pressed: true, x: ev.X, from: from, at: c.Now(), grab: ev.X >= left-g.in && ev.X <= left+g.kw+g.in}
				if !d.grab {
					held.Set(0)
					return
				}
				d.cancelLift = c.After(switchTap, func() {
					if d.pressed && !d.moved {
						held.Set(1)
					}
				})
			case ui.PointerMove:
				if !d.pressed || !d.grab {
					return
				}
				if !d.moved && max(ev.X-d.x, d.x-ev.X) >= switchDragSlop {
					d.moved = true
					held.Set(1)
				}
				if d.moved {
					d.pos = max(0, min(1, d.from+(ev.X-d.x)/g.travel))
					knob.Jump(d.pos)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if !d.pressed {
					return
				}
				if d.cancelLift != nil {
					d.cancelLift()
				}
				moved, held0 := d.moved, d.grab && c.Now().Sub(d.at) >= switchTap
				d = switchDrag{carry: moved}
				if !moved {
					held.Set(0)
				}
				// Where the press ends: a drag settles on the nearer side, a
				// held knob let go in place is no click.
				var to *bool
				switch {
				case moved:
					v := knob.Peek() >= 0.5
					to = &v
				case held0:
					v := on.Peek()
					to = &v
				}
				if to == nil {
					return
				}
				// A release over the switch clicks it, which toggles the copy.
				clicks := ev.Kind == ui.PointerRelease && ev.X >= 0 && ev.X <= g.w && ev.Y >= 0 && ev.Y <= g.h
				if clicks {
					d.settle = to
				}
				if *to == on.Peek() {
					knob.Animate(boolToFloat(*to), switchSlide)
				}
				if !clicks {
					apply(*to)
				}
				if !clicks || *to == on.Peek() {
					landed()
				}
			}
		})
		sw.Draw(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			g := switchGeometry(t, o.Compact)
			pos, lift := knob.Peek(), held.Peek()
			off := t.Resolve(t.Border).Mix(t.Resolve(t.Text), 0.15)
			on := t.Accent
			if o.OnColor.IsSet() {
				on = o.OnColor
			}
			p.Fill(r, off.Mix(t.Resolve(on), pos), r.H/2)
			// Held, the knob grows into a lens well past the track, as
			// AppKit's does, so that the glass bends the track's edges.
			lw, lh := g.kw+(1.75*r.H-g.kw)*lift, g.kh+(1.5*r.H-g.kh)*lift
			cx, cy := r.X+g.in+g.kw/2+pos*g.travel, r.Y+r.H/2
			k := ui.Rect{X: cx - lw/2, Y: cy - lh/2, W: lw, H: lh}
			paintKnob(p, k, lift, false, func(rad float32) { paintClearLens(p, k, rad, 0.3*min(lw, lh)) })
		})
		ui.Effect(func() { knob.Get(); held.Get(); sw.Repaint() })
		if label != "" && !o.HideLabel {
			Text(label)
		}
	})
	return dimmed(row)
}

// paintClearLens paints the Glass plugin's Clear material over k, curved
// only within bezel DIPs of its edge. glass.Paint curves up to half a small
// pane, which magnifies the track until it fills a knob-sized lens; AppKit's
// switch shows the track through a flat middle, as larger panes do. The
// parameters are glass.Paint's for Clear, which TestClearLensMatchesGlass
// checks.
func paintClearLens(p *ui.Painter, k ui.Rect, rad, bezel float32) {
	s := p.Scale()
	p.Effect(glass.Effect, k, [4]float32{rad, rad, rad, rad}, s, [5][4]float32{
		{bezel * s, 1.6 * bezel * s, 0.35, 1},
		{},
		{0.125, 1.082, 1, 1},
		{float32(math.Cos(math.Pi / 2)), float32(math.Sin(math.Pi / 2))},
		{},
	})
}

func boolToFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
