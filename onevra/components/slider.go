package components

import (
	"math"
	"time"

	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SliderOptions selects value behavior, not a visual variant.
type SliderOptions struct {
	// Step > 0 snaps input to multiples of Step from lo and displays ticks.
	// Zero keeps continuous pointer input and a keyboard step of (hi-lo)/100.
	Step float64
	// Range enables two thumbs: value is the minimum and Range is the maximum.
	// The signals must be distinct. Nil keeps the single-thumb slider.
	Range *ui.Signal[float64]
	// Accessible names for range thumbs; defaults are "minimum" and "maximum".
	MinimumLabel, MaximumLabel string
}

// SliderControl exposes the underlying layout element. Keep this handle to
// follow input-driven changes with OnChange after applying Element layout
// methods, which return ui.Element.
type SliderControl struct {
	ui.Element
	thumbs []ui.Element
	labels [2]string
	held   [2]*ui.Signal[bool]
}

// OnChange runs fn after input changes either value, not after initial
// clamping or the application setting a value.
func (c *SliderControl) OnChange(fn func()) *SliderControl {
	c.Element.OnChange(fn)
	return c
}

// Label names the slider and, in range mode, both independently focusable thumbs.
func (c *SliderControl) Label(label string) *SliderControl {
	c.Element.Label(label)
	for i, thumb := range c.thumbs {
		name := c.labels[i]
		if label != "" {
			name = label + " " + name
		}
		thumb.Label(name)
	}
	return c
}

// AutoFocus focuses the single thumb or the minimum thumb of a range.
func (c *SliderControl) AutoFocus() *SliderControl {
	if len(c.thumbs) > 0 {
		c.thumbs[0].AutoFocus()
	} else {
		c.Element.AutoFocus()
	}
	return c
}

// Slider creates a continuous, stepped or two-thumb slider. Range and Step may
// be combined. Applications own both values; range values are clamped and
// ordered on construction. Bounds must be finite with hi >= lo; values and
// Step must be finite. Nonpositive Step is continuous.
//
//	sl := Slider(low, 0, 100, SliderOptions{Range: high, Step: 5})
//	sl.Label("Price").Style(s.Width(240)).OnChange(func() { /* use low and high */ })
//
// Pointer input uses MyGo's drag capture. Tab moves between range thumbs;
// arrows, PageUp/PageDown, Home and End adjust the focused thumb without crossing.
func Slider(value *ui.Signal[float64], lo, hi float64, options ...SliderOptions) *SliderControl {
	if len(options) > 1 {
		panic("components.Slider: at most one options value")
	}
	o := SliderOptions{}
	if len(options) > 0 {
		o = options[0]
	}
	if o.Range == value {
		panic("components.Slider: range values must use distinct signals")
	}
	var e ui.Element
	c := &SliderControl{labels: [2]string{o.MinimumLabel, o.MaximumLabel}}
	if c.labels[0] == "" {
		c.labels[0] = localized().Minimum
	}
	if c.labels[1] == "" {
		c.labels[1] = localized().Maximum
	}
	if o.Range == nil {
		e = ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: o.Step})
		sliderFingers(e, value, lo, hi, o.Step)
	} else {
		e = ui.Box().Role(ui.RoleGroup)
	}
	c.Element = e
	e.FocusRing(false)
	e.Style(themed(func(t *ui.Theme) s.Attr {
		h := t.Space(5)
		if o.Step > 0 {
			h = t.Space(7)
		}
		return s.Of(s.Height(h), s.MinWidth(t.Space(20)), s.PaddingX(sliderThumb(t)/2))
	}))
	for i := range c.held {
		c.held[i] = ui.NewSignal(false)
	}
	if o.Range != nil {
		sliderRange(c, value, o.Range, lo, hi, o.Step)
		c.Label("")
	} else {
		e.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				c.held[0].Set(true)
			case ui.PointerRelease, ui.PointerCancel:
				c.held[0].Set(false)
			}
		})
	}
	var glass [2]*ui.Animated
	for i, held := range c.held {
		glass[i] = ui.AnimateTo(func() float32 { return boolToFloat(held.Get()) }, ui.Animation{Duration: 150 * time.Millisecond})
	}
	ui.Effect(func() {
		value.Get()
		if o.Range != nil {
			o.Range.Get()
		}
		glass[0].Get()
		glass[1].Get()
		e.FocusVisible()
		for _, thumb := range c.thumbs {
			thumb.FocusVisible()
		}
		e.Repaint()
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		thumb := sliderThumb(t)
		h, cy := t.Space(1), r.Y+t.Space(2.5)
		tx, tw := r.X+thumb/2, max(float32(0), r.W-thumb)
		x0, x1 := tx, tx+tw*sliderFraction(value.Peek(), lo, hi)
		positions := []float32{x1}
		if o.Range != nil {
			x0, x1 = x1, tx+tw*sliderFraction(o.Range.Peek(), lo, hi)
			positions = []float32{x0, x1}
		}
		p.Fill(ui.Rect{X: tx, Y: cy - h/2, W: tw, H: h}, s.Palette.Border, h/2)
		p.Fill(ui.Rect{X: x0, Y: cy - h/2, W: max(float32(0), x1-x0), H: h}, s.Palette.Accent, h/2)
		// Bound tick density and work for tiny steps; snapping remains unchanged.
		if o.Step > 0 && hi > lo {
			count := math.Floor((hi - lo) / o.Step)
			if count < 61 {
				for i := 0; i <= int(count); i++ {
					x := tx + tw*sliderFraction(lo+float64(i)*o.Step, lo, hi)
					p.Fill(ui.Rect{X: x - t.Space(0.25), Y: cy + t.Space(3), W: t.Space(0.5), H: t.Space(0.5)}, s.Palette.Border, t.Space(0.25))
				}
			}
		}
		for i, x := range positions {
			focus := e.FocusVisible()
			if i < len(c.thumbs) {
				focus = c.thumbs[i].FocusVisible()
			}
			paintSliderKnob(p, t, sliderKnobRect(t, x, cy, glass[i].Peek()), glass[i].Peek(), focus)
		}
	})
	dimmed(e)
	return c
}

// sliderThumb is the width of a slider's thumb, which its ends keep half of
// inside the track's.
func sliderThumb(t *ui.Theme) float32 { return t.Space(5) }

// sliderFingers makes a single slider follow a finger on a touchscreen, which
// sends a drag as raw touches beside the scrolling it makes of it, where
// phones raise pointer drags.
func sliderFingers(e ui.Element, value *ui.Signal[float64], lo, hi, step float64) {
	var fingers fingerTrack
	fingers.attach(e, fingerHorizontal, func() bool { return true }, func(dx, _ float32) {
		width := e.LayoutBounds().W - sliderThumb(ui.Current().Theme())
		if width <= 0 {
			return
		}
		if v := sliderSnap(value.Peek()+float64(dx/width)*(hi-lo), lo, hi, step); v != value.Peek() {
			value.Set(v)
			e.SetChanged()
		}
	})
}

func sliderKnobRect(t *ui.Theme, x, y, held float32) ui.Rect {
	grow := 1 + 0.35*held
	w, h := t.Space(5)*grow, t.Space(4)*grow
	return ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h}
}

// MyGo owns the glass rendering and backdrop sampling.
func paintSliderKnob(p *ui.Painter, t *ui.Theme, k ui.Rect, held float32, focus bool) {
	paintKnob(p, k, held, focus, func(rad float32) { glass.Paint(p, k, rad, glass.Glass{Style: glass.Clear}) })
}

// paintKnob paints an opaque knob that turns into the glass lens paints
// as held goes to 1.
func paintKnob(p *ui.Painter, k ui.Rect, held float32, focus bool, lens func(rad float32)) {
	face, drop := s.RGB(255, 255, 255), s.RGBA(0, 0, 0, .14)
	rad := min(k.W, k.H) / 2
	if held > 0 {
		p.Shadow(k, rad, 0, 8, 14, -3, drop.Alpha(held))
	}
	if held < 1 {
		p.Shadow(k, rad, 0, .5, 1, 0, s.RGBA(0, 0, 0, .08*(1-held)))
		p.Shadow(k, rad, 0, 1.5, 7, 0, s.RGBA(0, 0, 0, .1*(1-held)))
	}
	if held > 0 {
		lens(rad)
	}
	// Keep the original opaque face at rest, revealing Clear glass on press.
	if held < 1 {
		p.Fill(k, face.Alpha(1-held), rad)
	}
	if focus {
		p.FocusRing(k, rad)
	}
}

func sliderFraction(v, lo, hi float64) float32 {
	if hi <= lo {
		return 0
	}
	return float32(max(0, min(1, (v-lo)/(hi-lo))))
}

func sliderSnap(v, lo, hi, step float64) float64 {
	v = max(lo, min(hi, v))
	if step > 0 {
		n := math.Round((v - lo) / step)
		n = min(n, math.Floor((hi-lo)/step+1e-10))
		v = max(lo, min(hi, lo+n*step))
	}
	return v
}

// sliderRange makes e the track of two thumbs, which the pointer, a finger
// and the keyboard move without crossing.
func sliderRange(c *SliderControl, low, high *ui.Signal[float64], lo, hi, step float64) {
	e := c.Element
	ui.Watch(func() [2]float64 { return [2]float64{low.Get(), high.Get()} }, func(v, _ [2]float64) {
		a, b := v[0], v[1]
		if l := max(lo, min(hi, min(a, b))); l != a {
			low.Set(l)
		}
		if h := max(lo, min(hi, max(a, b))); h != b {
			high.Set(h)
		}
	})
	values := []*ui.Signal[float64]{low, high}
	keyStep := step
	if keyStep <= 0 {
		keyStep = (hi - lo) / 100
	}
	set := func(k int, v float64) {
		v = sliderSnap(v, lo, hi, step)
		if k == 0 {
			v = min(v, high.Peek())
		} else {
			v = max(v, low.Peek())
		}
		if values[k].Peek() != v {
			values[k].Set(v)
			e.SetChanged()
		}
	}
	// at is the value under x, a point of the track's box, and nearest the
	// thumb that a press there moves.
	at := func(x float32) (v float64, ok bool) {
		width := e.LayoutBounds().W - sliderThumb(ui.Current().Theme())
		if width <= 0 {
			return 0, false
		}
		return lo + float64(max(float32(0), min(float32(1), (x-sliderThumb(ui.Current().Theme())/2)/width)))*(hi-lo), true
	}
	nearest := func(v float64) int {
		if math.Abs(v-high.Peek()) < math.Abs(v-low.Peek()) || v > high.Peek() {
			return 1
		}
		return 0
	}

	// A finger moves the thumb nearest where it landed.
	var fingers fingerTrack
	var fingerID uint64
	var fingerThumb int
	fingers.attach(e, fingerHorizontal, func() bool { return true }, func(dx, _ float32) {
		width := e.LayoutBounds().W - sliderThumb(ui.Current().Theme())
		if width <= 0 {
			return
		}
		if fingers.id != fingerID {
			// The first move of a finger: it began where it is less this step.
			fingerID = fingers.id
			start, _ := at(fingers.x - dx)
			fingerThumb = nearest(start)
		}
		k := fingerThumb
		set(k, values[k].Peek()+float64(dx/width)*(hi-lo))
	})

	// A press on the track moves the thumb nearest it; one on a thumb moves
	// that thumb, which takes the focus as a press focuses a control.
	dragging := -1
	pointer := func(thumb int) func(ui.PointerEvent) {
		return func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			// Local to the track, so a scaled or moved ancestor does not skew it.
			x, _, _ := e.WindowToLocal(ev.Window.X, ev.Window.Y)
			v, ok := at(x)
			switch ev.Kind {
			case ui.PointerPress:
				if !ok {
					return
				}
				dragging = thumb
				if dragging < 0 {
					dragging = nearest(v)
					c.thumbs[dragging].Focus()
				}
				c.held[dragging].Set(true)
				set(dragging, v)
			case ui.PointerMove:
				if ok && dragging >= 0 {
					set(dragging, v)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if dragging >= 0 {
					c.held[dragging].Set(false)
				}
				dragging = -1
			}
		}
	}
	e.OnPointer(pointer(-1))
	e.Children(func() {
		for k, v := range values {
			// Without the claim, a finger on a thumb scrolls what is around it.
			thumb := ui.Box().Key(k).Focusable().FocusRing(false).Role(ui.RoleSlider).OnPointer(pointer(k)).DragAxis(s.Horizontal)
			thumb.Style(s.Position(s.Absolute), s.Top(0),
				themed(func(t *ui.Theme) s.Attr {
					frac := sliderFraction(v.Get(), lo, hi)
					return s.Of(s.Width(sliderThumb(t)), s.Height(t.Space(5)),
						s.Left(s.Percent(frac*100)), s.MarginLeft(-frac*sliderThumb(t)))
				}))
			c.thumbs = append(c.thumbs, thumb)
			thumb.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 {
					return false
				}
				cur := v.Peek()
				switch ev.Key {
				case ui.KeyLeft, ui.KeyDown:
					set(k, cur-keyStep)
				case ui.KeyRight, ui.KeyUp:
					set(k, cur+keyStep)
				case ui.KeyPageDown:
					set(k, cur-max(keyStep, (hi-lo)/10))
				case ui.KeyPageUp:
					set(k, cur+max(keyStep, (hi-lo)/10))
				case ui.KeyHome:
					if k == 0 {
						set(k, lo)
					} else {
						set(k, low.Peek())
					}
				case ui.KeyEnd:
					if k == 0 {
						set(k, high.Peek())
					} else {
						set(k, hi)
					}
				default:
					return false
				}
				return true
			})
			ui.Effect(func() {
				from, to := lo, high.Get()
				if k == 1 {
					from, to = low.Get(), hi
				}
				thumb.Range(from, to, v.Get()).Step(keyStep)
			})
		}
	})
}
