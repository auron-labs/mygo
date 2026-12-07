package components

import (
	"math"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CarouselState is the application-owned state of a Carousel.
type CarouselState struct {
	// Index is the slide in the center. The carousel sets it as the user
	// browses; setting it glides the slides there.
	Index int
	// Playing rotates through the slides every CarouselOptions.Interval.
	// The play control toggles it; set it to start rotating on show.
	Playing bool
}

// CarouselOptions configures a Carousel.
type CarouselOptions struct {
	// Label names the carousel for assistive technology, such as "Harbour
	// suites".
	Label string
	// Count is the number of slides, and Slide builds slide i to fill the
	// slide's width. Slides share the height of the tallest. Every slide stays
	// built, so keep the set short.
	Count int
	Slide func(i int)
	// SlideWidth is the widest a slide grows, in DIPs: 340 scaled to the
	// theme's spacing when zero. Slides take at most 80% of the carousel's
	// width, so their neighbors stay in view.
	SlideWidth float32
	// SlideLabel names slide i of count and its indicator: "2 of 5" from
	// Onevra's catalog when nil.
	SlideLabel func(i, count int) string
	// Interval, when positive, adds a play control that rotates to the next
	// slide every Interval while CarouselState.Playing. Rotation pauses on
	// hover, keyboard focus, dragging and off screen, and is unavailable
	// with Reduced Motion.
	Interval time.Duration
}

const (
	// Design DIPs, scaled to the theme's spacing: the widest slide, the
	// carousel width under which its controls tighten, a resting indicator
	// dot and the active pill, and the round controls.
	carouselSlideWidth = 340
	carouselNarrow     = 340
	carouselDot        = 6
	carouselPill       = 22
	carouselControl    = 32
	// carouselShare is the most of the carousel's width a slide takes.
	carouselShare = .8
	// carouselScale and carouselDim are the scale and opacity of a slide
	// one full step from the center.
	carouselScale = .9
	carouselDim   = .5
	// carouselFlick is the release speed, in design DIPs per second, that
	// always moves at least one slide.
	carouselFlick = 360
	// carouselPaging is the share of a flick's speed kept each millisecond.
	carouselPaging = .995
)

var (
	carouselGlide = ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond}}
	// carouselJump moves the track within a frame: under a swipe, and to
	// keep the centered slide when the carousel resizes.
	carouselJump = ui.Animation{Duration: time.Nanosecond}
	// carouselSettle is how long a horizontal swipe must stop before the
	// track settles on the nearest slide.
	carouselSettle = 120 * time.Millisecond
	carouselRefill = 240 * time.Millisecond
)

// carouselKey keys the retained record of a Carousel.
type carouselKey struct{}

// carouselDrainKey keys the animation of the active indicator's drain.
type carouselDrainKey struct{}

// carouselRecord is what a Carousel keeps from frame to frame.
type carouselRecord struct {
	// offset is the track's resting offset, which Draggable moves and
	// glides to; step the distance between slide centers it was laid out
	// with, and shown the offset the last frame showed.
	offset      ui.Point
	step, shown float32
	// index is the last Index seen, to notice the application moving it.
	index int
	// from is the slide a drag started on, and velocity its pointer's speed
	// in the last frame, for flicks.
	dragging bool
	from     int
	velocity float32
	// A horizontal swipe moves the track to raw, until it stops at swiped.
	swiping bool
	raw     float32
	swiped  time.Time
	// elapsed is how long the active slide has rotated, counted from tick.
	elapsed time.Duration
	tick    time.Time
	// paused holds rotation for keyboard focus inside the carousel, as the
	// last frame found it.
	paused bool
}

// Carousel shows Count slides in a centered row, with neighbors partly in
// view as a hint that there is more. The active slide sits in the center;
// the others shrink and dim with their distance from it, frame by frame as
// the track moves. Below the slides, a row of indicators stretches the active
// one into a pill that travels with the slides, beside previous and next
// arrows and, with an Interval, a play control whose pill drains to show the
// time left on the slide.
//
// Dragging the track follows the pointer and settles with momentum, rubber
// banding past the ends; a flick moves at least one slide, a horizontal
// touchpad swipe moves it as well, and a click on a neighbor centers it. The
// arrows, Home and End move the slides while the slide area has the focus,
// and the indicators are tabs. Presses on interactive slide content stay
// with that content. Inactive slides are disabled, so their controls take
// neither focus nor clicks. Slide changes the user makes are announced.
// Reduced Motion moves without gliding.
//
// Applications own the state, slide content and labels. Changed on the
// returned element reports an Index the user chose in this frame.
func Carousel(state *CarouselState, options CarouselOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	s := t.Space(.25)
	n := max(options.Count, 0)
	last := max(n-1, 0)
	state.Index = min(max(state.Index, 0), last)
	m := l10n.In(c.Locale())
	label := options.SlideLabel
	if label == nil {
		label = func(i, count int) string {
			return m.Format("slideOf", map[string]any{"index": i + 1, "count": count})
		}
	}
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(4))).Role(ui.RoleGroup).Label(options.Label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	r := ui.Local(root, carouselKey{}, func() carouselRecord { return carouselRecord{index: state.Index} })
	now := c.Now()
	reduce := c.Preferences().ReduceMotion

	// The width is the last frame's layout, which the first frame lacks: it
	// hides the slides rather than show them off center, and builds again.
	width := float32(400) * s
	if b := root.LayoutBounds(); b.W > 0 {
		width = b.W
	} else {
		// TODO(mygo 1.0): .Invisible is an attribute now: put s.Invisible(true) in the element's Style, given a signal or a function of the state
		root.Invisible()
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
	}
	widest := options.SlideWidth
	if widest <= 0 {
		widest = carouselSlideWidth * s
	}
	slideW := max(min(width*carouselShare, widest), 1)
	gap := t.Space(4)
	step := slideW + gap
	pad := (width - slideW) / 2
	narrow := width < carouselNarrow*s

	choose := func(i int, announce bool) {
		i = min(max(i, 0), last)
		r.offset.X = -float32(i) * step
		if i == state.Index {
			return
		}
		state.Index, r.index, r.elapsed = i, i, 0
		root.SetChanged()
		if announce {
			c.Announce(label(i, n))
		}
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}

	animation := carouselGlide
	if state.Index != r.index && !r.dragging {
		// The application moved the slides.
		r.index, r.elapsed = state.Index, 0
		r.offset.X = -float32(state.Index) * step
	}
	if r.step != step && !r.dragging {
		// A resize keeps the active slide centered at once.
		if r.step > 0 {
			animation = carouselJump
		}
		r.step, r.offset.X = step, -float32(state.Index)*step
	}
	if r.swiping {
		animation = carouselJump
		r.offset.X = r.raw
		if wait := carouselSettle - now.Sub(r.swiped); wait > 0 {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			c.After(wait)
		} else {
			r.swiping = false
			animation = carouselGlide
			choose(int(math.Round(float64(-r.raw/step))), true)
		}
	}

	snap := func(p ui.Point) ui.Point {
		// MyGo projects a throw as a free scroll; a flick here carries only as
		// far as a paging deceleration would, from where the track showed.
		if r.dragging {
			p.X = r.shown + r.velocity*carouselPaging/(1-carouselPaging)/1000
		}
		i := int(math.Round(float64(-p.X / step)))
		if v := r.velocity; v < -carouselFlick*s && i <= r.from {
			i = r.from + 1
		} else if v > carouselFlick*s && i >= r.from {
			i = r.from - 1
		}
		return ui.Point{X: -float32(min(max(i, 0), last)) * step}
	}

	var viewport, track ui.Element
	var tabFocus, arrowFocus bool
	var play ui.Element
	root.Children(func() {
		viewport = ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.Overflow(style.ClipX)).Focusable().FocusRing(false).Role(ui.RoleGroup).Label(m.Text("slides"))
		if n > 1 {
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			switch {
			case viewport.Shortcut(0, ui.KeyLeft):
				choose(state.Index-1, true)
			case viewport.Shortcut(0, ui.KeyRight):
				choose(state.Index+1, true)
			case viewport.Shortcut(0, ui.KeyHome):
				choose(0, true)
			case viewport.Shortcut(0, ui.KeyEnd):
				choose(last, true)
			}
			// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
			viewport.HandleInput(func(ev ui.InputEvent) bool {
				// A horizontal touchpad swipe moves the track one to one; a
				// vertical one scrolls the page.
				// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
				if ev.Kind != ui.InputScroll || r.dragging || (!r.swiping && abs32(ev.DX) <= abs32(ev.DY)) {
					return false
				}
				if !r.swiping {
					r.swiping, r.raw = true, r.shown
				}
				r.raw = min(max(r.raw-ev.DX, -float32(last)*step), 0)
				r.swiped = ev.Time
				return true
			})
		}
		focus := viewport.FocusVisible()
		viewport.DrawOver(func(p *ui.Painter, rect ui.Rect) {
			if focus {
				// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
				p.FocusRing(rect, [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
			}
		})
		viewport.Children(func() {
			// TODO(mygo 1.0): .Width(2*pad + float32(n)*slideW + float32(last)*gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .PaddingX(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			track = ui.Row().Style(style.Width(2*pad+float32(n)*slideW+float32(last)*gap), style.NoShrink(true), style.Padding(0, pad, 0, pad), style.Gap(gap))
			if n > 1 {
				track.Draggable(&r.offset, ui.DraggableOptions{
					Axis: ui.Horizontal, Bounds: &ui.Rect{X: -float32(last) * step, W: float32(last) * step},
					Snap: snap, Animation: animation,
				})
				// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
				if track.Dragging() {
					if !r.dragging {
						r.dragging, r.from, r.swiping = true, state.Index, false
					}
					// TODO(mygo 1.0): DragVelocity is gone: DraggableOptions' OnDragEnd gets the velocity
					r.velocity, _ = track.DragVelocity()
					// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
					track.Cursor(style.CursorGrabbing)
				} else {
					r.dragging, r.velocity = false, 0
				}
				// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
				x, _, _ := track.PointerPosition()
				track.OnClick(func() {
					// A click on a neighbor centers it.
					if i := int(math.Floor(float64((x - pad + gap/2) / step))); i >= 0 && i < n && i != state.Index {
						choose(i, true)
					}
				})
				// TODO(mygo 1.0): DragOffset is gone: .Draggable(offset, options) writes the offset, a *ui.Signal[ui.Point]
				r.shown = track.DragOffset().X
				if !r.dragging && !r.swiping {
					// A drag let go, or a press catching a moving track, rests
					// on a slide.
					if at := min(max(int(math.Round(float64(-r.offset.X/step))), 0), last); at != state.Index {
						choose(at, true)
					}
				}
			} else {
				r.shown = 0
			}
			position := -r.shown / step
			track.Children(func() {
				for i := range n {
					e := 1 - min(abs32(position-float32(i)), 1)
					scale := carouselScale + (1-carouselScale)*e
					// TODO(mygo 1.0): .Width(slideW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Opacity(carouselDim + (1-carouselDim)*e) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					slide := ui.Column().Key(i).Style(style.Width(slideW), style.NoShrink(true), style.MinWidth(0), style.Opacity(carouselDim+(1-carouselDim)*e)).Role(ui.RoleGroup).Label(label(i, n)).
						Scale(scale, scale).Disabled(i != state.Index)
					if options.Slide != nil {
						slide.Children(func() { options.Slide(i) })
					}
				}
			})
		})
		if n < 2 {
			return
		}
		position := min(max(-r.shown/step, 0), float32(last))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .PaddingX(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		controls := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(t.Space(2)), style.Padding(0, pad, 0, pad))
		if narrow {
			// TODO(mygo 1.0): .PaddingX is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			controls.Gap(t.Space(1)).PaddingX(max(0, pad-t.Space(2)))
		}
		canRotate := options.Interval > 0 && !reduce
		controls.Children(func() {
			if canRotate {
				icon, name := lucide.Play, m.Text("startRotation")
				if state.Playing {
					icon, name = lucide.Pause, m.Text("pauseRotation")
				}
				play = carouselButton(icon, name, false)
				// TODO(mygo 1.0): this handler changes state.Playing, r.elapsed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				play.OnClick(func() {
					state.Playing = !state.Playing
					r.elapsed = 0
				})
			}
			// Each indicator grows toward a pill as the track nears its
			// slide, so the pill hands over continuously instead of hopping.
			selected := state.Index
			// TODO(mygo 1.0): ui.TabsBase takes a signal in 1.0, not a pointer: keep selected in a *ui.Signal and pass it
			tabs := ui.TabsBase(&selected)
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			tabs.List.Label(m.Text("chooseSlide")).MinWidth(0)
			drain := float32(0)
			if canRotate {
				drain = min(float32(r.elapsed)/float32(options.Interval), 1)
			}
			tabs.List.Children(func() {
				for i := range n {
					e := max(0, 1-abs32(position-float32(i)))
					w := (carouselDot + (carouselPill-carouselDot)*e) * s
					padding := 5 * s
					if narrow {
						padding = 4 * s
					}
					// TODO(mygo 1.0): .Tab() takes no index in 1.0: the first call makes tab 0, the next tab 1, so call it in their order (it was i)
					// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
					tab := tabs.Tab().Width(w + 2*padding).Height(carouselControl * s).FocusRing(false).Label(label(i, n))
					d := float32(0)
					if i == state.Index {
						if state.Playing && canRotate {
							d = tab.Jump(carouselDrainKey{}, drain)
						} else {
							// Pausing refills the pill.
							d = tab.AnimateWith(carouselDrainKey{}, 0, carouselRefill, ui.EaseOut)
						}
					}
					base := style.Palette.TextMuted.Alpha(.45)
					if tab.Hovered() {
						base = style.Palette.TextMuted
					}
					focus := tab.FocusVisible()
					tabFocus = tabFocus || focus
					dot := carouselDot * s
					tab.Draw(func(p *ui.Painter, rect ui.Rect) {
						pill := ui.Rect{X: rect.X + (rect.W-w)/2, Y: rect.Y + (rect.H-dot)/2, W: w, H: dot}
						p.Fill(pill, base, dot/2)
						p.Fill(pill, style.Palette.Text.Alpha(e), dot/2)
						// The drain covers the fill from the right as the slide's
						// time runs out.
						if d > 0 {
							p.Fill(ui.Rect{X: pill.X + pill.W*(1-d), Y: pill.Y, W: pill.W * d, H: pill.H}, base, dot/2)
						}
					})
					tab.DrawOver(func(p *ui.Painter, rect ui.Rect) {
						if focus {
							in := 4 * s
							inset := ui.Rect{X: rect.X + in, Y: rect.Y + in, W: rect.W - 2*in, H: rect.H - 2*in}
							// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{inset.H / 2, inset.H / 2, inset.H / 2, inset.H / 2})
							p.FocusRing(inset, [4]float32{inset.H / 2, inset.H / 2, inset.H / 2, inset.H / 2})
						}
					})
				}
			})
			if selected != state.Index {
				choose(selected, true)
			}
			ui.Box().Style(style.Grow(1))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			arrows := ui.Row().Style(style.Gap(t.Space(2)), style.NoShrink(true))
			if narrow {
				// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
				arrows.Gap(t.Space(1))
			}
			arrows.Children(func() {
				prev := carouselButton(lucide.ChevronLeft, m.Text("previousSlide"), state.Index == 0)
				next := carouselButton(lucide.ChevronRight, m.Text("nextSlide"), state.Index == last)
				arrowFocus = prev.FocusVisible() || next.FocusVisible()
				// The arrows stay focusable at the ends, so the focus is not lost.
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if prev.Clicked() && state.Index > 0 {
					choose(state.Index-1, true)
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if next.Clicked() && state.Index < last {
					choose(state.Index+1, true)
				}
			})
		})

		// Rotation counts the active slide's time while nothing holds it.
		r.paused = viewport.FocusVisible() || tabFocus || arrowFocus
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): .InView takes ui.InViewOptions{Amount, Margin} and returns a ui.Reader[bool] in 1.0: read it with Get in a binding
		running := canRotate && state.Playing && !root.Hovered() && !r.paused && !r.dragging && !r.swiping && root.InView()
		if !running {
			r.tick = time.Time{}
			return
		}
		if !r.tick.IsZero() {
			r.elapsed += now.Sub(r.tick)
		}
		r.tick = now
		if r.elapsed >= options.Interval {
			next := state.Index + 1
			if next > last {
				next = 0
			}
			choose(next, false)
			r.elapsed = 0
		}
		c.AnimationFrame()
	})
	return root
}

// carouselButton is a round, bordered control of a Carousel. A dimmed one
// stays focusable but looks unavailable, for an arrow at the end.
func carouselButton(icon func() *ui.SVG, label string, dimmed bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	size := max(carouselControl*t.Space(.25), TouchMin())
	// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(size / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Radius(size/2), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.TextColor(style.Palette.Text)).Label(label)
	face := style.Palette.Surface
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case dimmed:
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		b.Style(ui.LiveOpacity(.5)).TextColor(style.Palette.TextMuted)
	case b.Pressed():
		face = style.Palette.SurfacePressed
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		b.Scale(.97, .97)
	case b.Hovered():
		face = style.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .Center is an attribute now: put s.Align(s.Center), s.Justify(s.Center) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Background(face).Center().Children(func() {
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		ui.Box().Key(label).Style(style.Align(style.Center), style.Justify(style.Center)).Transition(ui.ElementTransition{
			Duration: 160 * time.Millisecond,
			Enter:    &ui.Motion{Scale: .6}, Exit: &ui.Motion{Scale: .6},
		}).Children(func() {
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			Icon(icon).Style(style.Width(t.Space(4)), style.Height(t.Space(4)))
		})
	})
	Tooltip(b, label)
	return b
}

func abs32(v float32) float32 { return float32(math.Abs(float64(v))) }
