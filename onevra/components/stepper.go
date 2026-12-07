package components

import (
	"strconv"
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Stepper motion: a jump across several steps fills or drains its connectors
// one after another, then the current step's ring grows out of its marker.
const (
	stepperStagger   = 80 * time.Millisecond
	stepperRingDelay = 120 * time.Millisecond
	stepperFast      = 160 * time.Millisecond
	stepperStandard  = 240 * time.Millisecond
)

var (
	stepperEnter    = ui.CubicBezier(0.16, 1, 0.3, 1)
	stepperStandOut = ui.CubicBezier(0.22, 1, 0.36, 1)
	// stepperSmooth fills connectors and resizes changing text without overshoot.
	stepperSmooth = ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond}}
	// stepperSnappy pops glyphs and rings with a hint of bounce.
	stepperSnappy = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.12}}
	stepperLeave  = ui.Animation{Duration: stepperFast, Ease: stepperStandOut}
	stepperColor  = ui.Animation{Duration: stepperStandard, Ease: stepperStandOut}
)

// stepperText is how a description, error or caption swaps: the new text
// rises in while the old one lifts away.
func stepperText() s.Attr {
	return s.Of(
		s.Enter(s.Opacity(0), s.Y(4)), s.Exit(s.Opacity(0), s.Y(-4)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: stepperStandard, Ease: stepperEnter}, Colors: true, Opacity: true, Pose: true, Position: true}))
}

// stepperSlot springs to the height of what it holds as that changes.
func stepperSlot() s.Attr {
	return ui.Animate(&ui.Transition{Animation: stepperSmooth, Size: true})
}

// StepperStep is one step of a Stepper, identified by its position.
type StepperStep struct {
	Label string
	// Description is a short hint under the label.
	Description string
	// Error marks the step as failed: its marker turns into an alert and the
	// message replaces the description.
	Error string
}

// StepperOptions configure a Stepper.
type StepperOptions struct {
	// Orientation Vertical stacks the steps for a sidebar or a narrow column,
	// with labels beside the markers. Steps run in a row by default.
	Orientation Orientation
	// Selectable lets people return to a completed step by click or keyboard;
	// StepperControl.Chosen reports it. Otherwise the stepper is a read-only
	// indicator.
	Selectable bool
	// CurrentDescription shows only the current step's description, for tight
	// spaces. Errors always show.
	CurrentDescription bool
	// Compact shows markers only, keeping labels for assistive technology. A
	// horizontal compact stepper names the current step underneath. Hosts
	// choose it from the space they give the stepper.
	Compact bool
	// Label names the stepper for assistive technology; Onevra's catalog
	// supplies one when empty.
	Label string
	// CompleteLabel is announced, and shown in the compact caption, once every
	// step is complete; Onevra's catalog supplies one when empty.
	CompleteLabel string
}

// StepperControl exposes the layout element and the choice of a completed
// step.
type StepperControl struct {
	ui.Element
	chosen func(int)
}

// OnChoose runs fn with the index of a completed step the person chose, by
// click or keyboard, when the stepper is Selectable.
func (c *StepperControl) OnChoose(fn func(index int)) *StepperControl {
	prev := c.chosen
	c.chosen = func(i int) {
		if prev != nil {
			prev(i)
		}
		fn(i)
	}
	return c
}

type stepperStatus int

const (
	stepperUpcoming stepperStatus = iota
	stepperCurrent
	stepperComplete
	stepperError
)

type stepperGlyph int

const (
	stepperNumber stepperGlyph = iota
	stepperCheck
	stepperAlert
)

// stepperFlow is the progress the markers and connectors follow: the current
// step, and where progress came from, so that a jump staggers the steps it
// crosses. Values that animate with a delay register in retarget, which runs
// once from is known.
type stepperFlow struct {
	active   *ui.Memo[int]
	from     int
	retarget []func()
}

func (f *stepperFlow) delayAt(i int) time.Duration {
	active := f.active.Peek()
	if active > f.from && i >= f.from && i < active {
		return time.Duration(i-f.from) * stepperStagger
	}
	if active < f.from && i >= active && i < f.from {
		return time.Duration(f.from-1-i) * stepperStagger
	}
	return 0
}

func (f *stepperFlow) ringDelay() time.Duration {
	active := f.active.Peek()
	return time.Duration(max(0, active-f.from-1, f.from-active-1))*stepperStagger + stepperRingDelay
}

// follow makes a value that heads for target, with the animation anim gives,
// each time the current step changes.
func (f *stepperFlow) follow(target func() float32, anim func() ui.Animation) *ui.Animated {
	x := ui.NewAnimated(ui.Untrack(target), stepperSmooth)
	f.retarget = append(f.retarget, func() { x.Animate(target(), anim()) })
	return x
}

// stepperStatusOf is the status of step i while step active is current.
func stepperStatusOf(step StepperStep, i, active int) stepperStatus {
	switch {
	case step.Error != "":
		return stepperError
	case i < active:
		return stepperComplete
	case i == active:
		return stepperCurrent
	}
	return stepperUpcoming
}

func stepperGlyphOf(step StepperStep, i, active int) stepperGlyph {
	switch {
	case step.Error != "":
		return stepperAlert
	case i < active:
		return stepperCheck
	}
	return stepperNumber
}

// Stepper shows where a person is in a multi-step flow, for onboarding,
// checkout and setup. current is the index of the step in progress; set it
// to len(steps) once every step is done. Out-of-range values clamp.
// Applications own the steps, the flow and its content, placed beside it.
//
// Completed steps show a check, the current step a ring around its number
// and failed steps an alert. With Selectable, completed steps are buttons:
// Tab enters the steps, the arrows move among those already reached, and
// Home and End go to the first and the last of them; follow a choice with
// OnChoose. Changes of the current step are announced. Reduced Motion skips
// the motion.
func Stepper(steps []StepperStep, current *ui.Signal[int], opts StepperOptions) *StepperControl {
	c := ui.Current()
	words := localized()
	count := len(steps)
	active := ui.NewMemo(func() int { return min(max(current.Get(), 0), count) })
	label, completeLabel := opts.Label, opts.CompleteLabel
	if label == "" {
		label = words.messages.Text("stepperProgress")
	}
	if completeLabel == "" {
		completeLabel = words.messages.Text("stepperComplete")
	}
	flow := &stepperFlow{active: active, from: active.Peek()}
	started := false
	ui.Watch(active.Get, func(now, prev int) {
		// The first run is the step the stepper starts on.
		if !started {
			started = true
			return
		}
		flow.from = prev
		for _, retarget := range flow.retarget {
			retarget()
		}
		if now < count {
			c.Announce(words.messages.Format("stepperAnnounce", map[string]any{"step": now + 1, "count": count, "label": steps[now].Label}))
		} else {
			c.Announce(completeLabel)
		}
	})

	vertical := opts.Orientation == Vertical
	ctl := &StepperControl{Element: ui.Column().Style(s.MinWidth(0)).Role(ui.RoleGroup).Label(label)}
	if !vertical {
		ctl.Element.Style(s.Width(s.Fill))
	}
	statusText := [...]string{
		stepperUpcoming: words.messages.Text("stepperUpcoming"), stepperCurrent: words.messages.Text("stepperCurrent"),
		stepperComplete: words.messages.Text("stepperCompleted"), stepperError: words.messages.Text("stepperError"),
	}
	markers := make([]ui.Element, count)
	// The compact caption names the current step, or completion.
	now := func() (caption, detail string, failed bool) {
		a := active.Get()
		if a >= count {
			return completeLabel, "", false
		}
		step := steps[a]
		if step.Error != "" {
			return step.Label, step.Error, true
		}
		return step.Label, step.Description, false
	}

	ctl.Element.Children(func() {
		var list ui.Element
		if vertical {
			list = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
		} else {
			list = ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start))
		}
		if opts.Selectable {
			if vertical {
				list.FocusGroup(ui.Vertical)
			} else {
				list.FocusGroup(ui.Horizontal)
			}
		}
		list.Children(func() {
			for i, step := range steps {
				clickable := func() bool { return opts.Selectable && i < active.Get() }
				hover, press := ui.NewSignal(false), ui.NewSignal(false)
				hovered := func() bool { return clickable() && hover.Get() }
				pressed := func() bool { return clickable() && press.Get() }
				detail := func() string {
					if step.Error != "" {
						return step.Error
					}
					if !opts.CurrentDescription || i == active.Get() {
						return step.Description
					}
					return ""
				}

				item := ui.Column().Style(s.MinWidth(0))
				last := i == count-1
				switch {
				case vertical && !last && opts.Compact:
					item.Style(themed(func(t *ui.Theme) s.Attr { return s.Padding(0, 0, t.Space(6), 0) }))
				case vertical && !last:
					item.Style(themed(func(t *ui.Theme) s.Attr { return s.Padding(0, 0, t.Space(5), 0) }))
				case !vertical && !last:
					item.Style(s.Grow(1), s.Basis(0), themed(func(t *ui.Theme) s.Attr { return s.PaddingEnd(t.Space(4)) }))
				case !vertical:
					item.Style(s.Shrink(0), s.MaxWidth(s.Percent(100)))
				}
				item.Children(func() {
					var head ui.Element
					if opts.Selectable {
						head = ui.ButtonBase().Disabled(func() bool { return i > active.Get() }).DimDisabled(false).FocusRing(false)
					} else {
						head = ui.Box()
					}
					if vertical {
						head.Style(s.Direction(s.Horizontal), s.Justify(s.Start), s.Width(s.Fill), s.Align(s.Start),
							themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(3)) }))
					} else {
						head.Style(s.Direction(s.Vertical), s.Justify(s.Start), s.AlignSelf(s.Start), s.MaxWidth(s.Percent(100)), s.Align(s.Start),
							themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(3)) }))
					}
					head.Style(s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Space(2)) }),
						s.Dynamic(func() s.Attr {
							if clickable() {
								return s.Cursor(s.CursorPointer)
							}
							return s.Attr{}
						}))
					head.Label(func() string { return step.Label + ", " + statusText[stepperStatusOf(step, i, active.Get())] })
					head.Description(detail)
					if opts.Selectable {
						head.OnClick(func() {
							if clickable() && ctl.chosen != nil {
								ctl.chosen(i)
							}
						})
						head.OnHover(func(in bool) { hover.Set(in) })
						head.OnPointer(func(ev ui.PointerEvent) {
							switch ev.Kind {
							case ui.PointerPress:
								press.Set(true)
							case ui.PointerRelease, ui.PointerCancel:
								press.Set(false)
							}
						})
						head.DrawOver(func(p *ui.Painter, b ui.Rect) {
							if !head.FocusVisible() {
								return
							}
							t := p.Theme()
							o := t.Space(1)
							p.FocusRing(ui.Rect{X: b.X - o, Y: b.Y - o, W: b.W + 2*o, H: b.H + 2*o}, t.Space(2)+t.Space(1))
						})
						ui.Effect(func() { head.FocusVisible(); head.Repaint() })
					}
					head.Children(func() {
						markers[i] = stepperMarker(flow, i, step, hovered, pressed)
						if opts.Compact {
							return
						}
						text := ui.Column().Style(s.MinWidth(0))
						if vertical {
							text.Style(s.Grow(1), themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(1), 0, 0, 0) }))
						}
						text.Children(func() {
							fg := ui.AnimateColorTo(func() s.Color {
								t := ui.Current().Theme()
								switch status := stepperStatusOf(step, i, active.Get()); {
								case status == stepperCurrent || status == stepperError || hovered():
									return t.Resolve(s.Palette.Text)
								case status == stepperComplete:
									return t.Resolve(t.TextMuted).Mix(t.Resolve(t.Text), 0.5)
								}
								return t.Resolve(s.Palette.TextMuted)
							}, stepperColor)
							Text(step.Label).Style(s.Wrap(true), s.FontWeight(500), s.TextColor(fg.Get)).Role(ui.RoleNone)
							stepperSwapText(detail, step.Error != "")
						})
					})
				})
			}
		})
		if count > 1 {
			fills := make([]*ui.Animated, count-1)
			for i := range fills {
				fills[i] = flow.follow(
					func() float32 { return boolToFloat(i < active.Get()) },
					func() ui.Animation { a := stepperSmooth; a.Delay = flow.delayAt(i); return a })
			}
			list.Draw(func(p *ui.Painter, _ ui.Rect) {
				t := p.Theme()
				for i, fill := range fills {
					stepperConnector(p, t, markers[i].LayoutBounds(), markers[i+1].LayoutBounds(), t.Space(1), vertical, fill.Peek())
				}
			})
			ui.Effect(func() {
				for _, fill := range fills {
					fill.Get()
				}
				list.Repaint()
			})
		}
		if opts.Compact && !vertical {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Margin(t.Space(3), 0, 0, 0) })).Role(ui.RoleNone).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), stepperSlot()).Children(func() {
					ui.DynamicOn(func() string { caption, _, _ := now(); return caption }, func(caption string) {
						Text(caption).Style(s.Wrap(true), s.FontWeight(500), s.TextColor(s.Palette.Text), stepperText()).Role(ui.RoleNone)
					})
				})
				stepperSwapText(func() string { _, detail, _ := now(); return detail }, false)
			})
		}
	})
	dimmed(ctl.Element)
	return ctl
}

// stepperSwapText shows a description or error that rises in as it changes.
// Its slot springs to the new height, so wrapping text eases the steps below
// it down instead of pushing them.
func stepperSwapText(text func() string, failed bool) {
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), stepperSlot()).Children(func() {
		ui.DynamicOn(text, func(text string) {
			if text == "" {
				return
			}
			color := s.Palette.TextMuted
			if failed {
				color = s.Palette.Danger
			}
			Text(text).Style(s.Wrap(true), s.TextColor(color), s.Padding(2, 0, 0, 0), stepperText(),
				themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.875)) })).Role(ui.RoleNone)
		})
	})
}

// stepperMarkerFace is the colors and border of a step's disc in a theme.
type stepperMarkerFace struct {
	bg, border, fg, ring s.Color
	width                float32
}

func stepperFaceOf(t *ui.Theme, status stepperStatus, hovered bool) stepperMarkerFace {
	r := func(c s.Color) s.Color { return t.Resolve(c) }
	f := stepperMarkerFace{r(s.Palette.Surface), r(t.Border).Mix(r(t.Text), 0.25), r(s.Palette.TextMuted), r(s.Palette.Accent).Alpha(0.18), 1}
	switch status {
	case stepperCurrent:
		f.border, f.fg, f.width = r(s.Palette.Accent), r(s.Palette.Text), 1.5
	case stepperComplete:
		f.bg, f.border, f.fg = r(s.Palette.Accent), r(s.Palette.Accent), r(s.Palette.AccentText)
		if hovered {
			f.bg, f.border = r(s.Palette.AccentHover), r(s.Palette.AccentHover)
		}
	case stepperError:
		mix := float32(0.1)
		if hovered {
			mix = 0.18
		}
		f.bg, f.border, f.fg, f.ring, f.width = r(t.Surface).Mix(r(t.Danger), mix), r(s.Palette.Danger), r(s.Palette.Danger), r(s.Palette.Danger).Alpha(0.16), 1.5
	}
	return f
}

// stepperGlyphMotion is what animates a glyph of a marker: its pop, and the
// stroke of a check or an alert drawing itself, with the alert's dot.
type stepperGlyphMotion struct {
	scale, fade, draw, dot *ui.Animated
}

// stepperMarker draws a step's disc and glyph and, on the current step, a
// ring that grows out from behind it. The number, check and alert share one
// spot: the outgoing glyph shrinks away while the next pops in and draws its
// stroke.
func stepperMarker(flow *stepperFlow, i int, step StepperStep, hovered, pressed func() bool) ui.Element {
	m := ui.Box().Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(7)), s.Height(t.Space(7))) })).Role(ui.RoleNone)
	status := func() stepperStatus { return stepperStatusOf(step, i, flow.active.Get()) }
	glyph := func() stepperGlyph { return stepperGlyphOf(step, i, flow.active.Get()) }
	face := func() stepperMarkerFace { return stepperFaceOf(ui.Current().Theme(), status(), hovered()) }
	bg := ui.AnimateColorTo(func() s.Color { return face().bg }, stepperColor)
	border := ui.AnimateColorTo(func() s.Color { return face().border }, stepperColor)
	fg := ui.AnimateColorTo(func() s.Color { return face().fg }, stepperColor)
	ring := ui.AnimateColorTo(func() s.Color { return face().ring }, stepperColor)
	width := ui.AnimateTo(func() float32 { return face().width }, stepperColor)
	press := ui.AnimateTo(func() float32 {
		if pressed() {
			return 0.92
		}
		return 1
	}, stepperSnappy)

	isCurrent := func() bool { return flow.active.Get() == i }
	ringScale, ringFade := stepperPop(flow, isCurrent, 0.6, flow.ringDelay)

	var motion [3]stepperGlyphMotion
	for kind := range motion {
		on := func() bool { return glyph() == stepperGlyph(kind) }
		scale, fade := stepperPop(flow, on, 0.5, func() time.Duration { return flow.delayAt(i) })
		motion[kind] = stepperGlyphMotion{scale: scale, fade: fade}
		if kind == int(stepperNumber) {
			continue
		}
		// A stroke that left stays drawn while it shrinks away, and draws itself
		// again when it comes back.
		g := &motion[kind]
		delay := func() time.Duration { return flow.delayAt(i) }
		hold := func(x **ui.Animated) float32 {
			if on() {
				return 1
			}
			if *x == nil {
				return 0
			}
			return (*x).Peek()
		}
		g.draw = flow.follow(func() float32 { return hold(&g.draw) }, func() ui.Animation {
			return ui.Animation{Duration: stepperStandard, Ease: stepperEnter, Delay: delay() + 40*time.Millisecond}
		})
		if kind == int(stepperAlert) {
			g.dot = flow.follow(func() float32 { return hold(&g.dot) }, func() ui.Animation {
				return ui.Animation{Spring: stepperSnappy.Spring, Delay: delay() + stepperFast}
			})
		}
		ui.Watch(func() bool { return fade.Get() <= 0 }, func(gone, _ bool) {
			if gone && !on() {
				motion[kind].draw.Jump(0)
				if motion[kind].dot != nil {
					motion[kind].dot.Jump(0)
				}
			}
		})
	}
	ui.Effect(func() {
		bg.Get()
		border.Get()
		fg.Get()
		ring.Get()
		width.Get()
		press.Get()
		ringScale.Get()
		ringFade.Get()
		for _, g := range motion {
			g.scale.Get()
			g.fade.Get()
			if g.draw != nil {
				g.draw.Get()
			}
			if g.dot != nil {
				g.dot.Get()
			}
		}
		m.Repaint()
	})
	label := strconv.Itoa(i + 1)
	m.Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		size, halo := r.W, t.Space(1)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if fade := ringFade.Peek(); fade > 0 {
			d := (size + 2*halo) * ringScale.Peek()
			p.Fill(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, ring.Peek().Alpha(fade), d/2)
		}
		w, sc := width.Peek(), press.Peek()
		p.Transform(ui.Scaling(sc, sc).Around(cx, cy), func() {
			p.Fill(r, bg.Peek(), r.W/2)
			p.Border(ui.Rect{X: r.X + w/2, Y: r.Y + w/2, W: r.W - w, H: r.H - w}, border.Peek(), w, (r.W-w)/2)
			for kind, g := range motion {
				scale, fade := g.scale.Peek(), g.fade.Peek()
				if fade <= 0 && kind != int(glyph()) {
					continue
				}
				color := fg.Peek().Alpha(fade)
				p.Transform(ui.Scaling(scale, scale).Around(cx, cy), func() {
					stepperDrawGlyph(p, t, stepperGlyph(kind), g, label, cx, cy, r.W, color)
				})
			}
		})
	})
	return m
}

// stepperPop makes the scale and opacity of a part that pops in after delay
// while on holds, and shrinks away at once when it does not.
func stepperPop(flow *stepperFlow, on func() bool, rest float32, delay func() time.Duration) (scale, fade *ui.Animated) {
	scale = flow.follow(func() float32 {
		if on() {
			return 1
		}
		return rest
	}, func() ui.Animation {
		if !on() {
			return stepperLeave
		}
		pop := stepperSnappy
		pop.Delay = delay()
		return pop
	})
	fade = flow.follow(func() float32 { return boolToFloat(on()) }, func() ui.Animation {
		if !on() {
			return stepperLeave
		}
		return ui.Animation{Duration: stepperFast, Delay: delay()}
	})
	return scale, fade
}

// stepperDrawGlyph draws a number, or a check or an alert on a 24-unit grid
// half the disc wide whose stroke draws itself in.
func stepperDrawGlyph(p *ui.Painter, t *ui.Theme, kind stepperGlyph, g stepperGlyphMotion, label string, cx, cy, size float32, color s.Color) {
	if kind == stepperNumber {
		l := p.ShapeText(label, s.Of(s.FontSize(t.Rem(.85)), s.FontWeight(500), s.FontFeatures("tnum")), 0)
		p.Text(l, cx-l.Width/2, cy-l.Height/2, color)
		return
	}
	trim := g.draw.Peek()
	unit := size / 2 / 24
	at := func(x, y float32) (float32, float32) { return cx + (x-12)*unit, cy + (y-12)*unit }
	var path ui.Path
	if kind == stepperCheck {
		path.MoveTo(at(5.5, 12.5))
		path.LineTo(at(9.75, 16.75))
		path.LineTo(at(18.5, 8))
	} else {
		path.MoveTo(at(12, 6.75))
		path.LineTo(at(12, 13.25))
	}
	if trim > 0 {
		p.StrokePath(path.Trim(0, trim), 2.5*unit, color)
	}
	if kind == stepperAlert {
		if dot := g.dot.Peek(); dot > 0 {
			x, y := at(12, 17.4)
			r := 1.4 * unit * dot
			p.Fill(ui.Rect{X: x - r, Y: y - r, W: 2 * r, H: 2 * r}, color, r)
		}
	}
}

// stepperConnector draws the track between two markers and the accent fill
// along it from the earlier one. Both ends keep a clear gap from the markers
// and the current step's ring; right-to-left rows fill from the right.
func stepperConnector(p *ui.Painter, t *ui.Theme, a, b ui.Rect, halo float32, vertical bool, fill float32) {
	const thickness = 2
	var track, filled ui.Rect
	if vertical {
		gap := halo + 2
		y0, y1 := a.Y+a.H+gap, b.Y-gap
		if y1 <= y0 {
			return
		}
		x := a.X + a.W/2 - thickness/2
		track = ui.Rect{X: x, Y: y0, W: thickness, H: y1 - y0}
		filled = ui.Rect{X: x, Y: y0, W: thickness, H: (y1 - y0) * fill}
	} else {
		gap := halo + t.Space(1)
		y := a.Y + a.H/2 - thickness/2
		if b.X >= a.X {
			x0, x1 := a.X+a.W+gap, b.X-gap
			if x1 <= x0 {
				return
			}
			track = ui.Rect{X: x0, Y: y, W: x1 - x0, H: thickness}
			filled = ui.Rect{X: x0, Y: y, W: (x1 - x0) * fill, H: thickness}
		} else {
			x0, x1 := b.X+b.W+gap, a.X-gap
			if x1 <= x0 {
				return
			}
			w := (x1 - x0) * fill
			track = ui.Rect{X: x0, Y: y, W: x1 - x0, H: thickness}
			filled = ui.Rect{X: x1 - w, Y: y, W: w, H: thickness}
		}
	}
	p.Fill(track, s.Palette.Border, thickness/2)
	if fill > 0 {
		p.Clip(track, thickness/2, func() { p.Fill(filled, s.Palette.Accent, thickness/2) })
	}
}
