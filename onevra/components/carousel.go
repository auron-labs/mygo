package components

import (
	"math"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CarouselState is the application-owned state of a Carousel. Carousel makes
// the signals the application leaves nil.
type CarouselState struct {
	// Index is the slide in the center. The carousel sets it as the user
	// browses; setting it glides the slides there. An index outside the slides
	// is held within them.
	Index *ui.Signal[int]
	// Playing rotates through the slides every CarouselOptions.Interval.
	// The play control toggles it; set it to start rotating on show.
	Playing *ui.Signal[bool]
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
)

var (
	carouselGlide = ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond}}
	// carouselSettle is how long a horizontal swipe must stop before the
	// track settles on the nearest slide.
	carouselSettle = 120 * time.Millisecond
	carouselRefill = 240 * time.Millisecond
)

// carouselGeom is the carousel's layout for the width it has, in DIPs.
type carouselGeom struct {
	// slideW is a slide's width, step the distance between slide centers, pad
	// the room either side of the track and unit one design DIP.
	slideW, gap, step, pad, unit float32
	// ready is false until the first frame laid the carousel out.
	ready, narrow bool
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
// Applications own the state, slide content and labels. OnChange on the
// returned element runs when the user, or the rotation, chooses a slide.
func Carousel(state *CarouselState, options CarouselOptions) ui.Element {
	c := ui.Current()
	m := l10n.In(c.Locale())
	n := max(options.Count, 0)
	last := max(n-1, 0)
	if state.Index == nil {
		state.Index = ui.NewSignal(0)
	}
	if state.Playing == nil {
		state.Playing = ui.NewSignal(false)
	}
	index, playing := state.Index, state.Playing
	label := options.SlideLabel
	if label == nil {
		label = func(i, count int) string {
			return m.Format("slideOf", map[string]any{"index": i + 1, "count": count})
		}
	}

	root := ui.Column().Role(ui.RoleGroup).Label(options.Label)
	size := root.Size()
	// Before the first frame lays the carousel out its width is a guess: the
	// slides stay hidden rather than show off center.
	geom := ui.NewMemo(func() carouselGeom {
		t := ui.Current().Theme()
		unit := t.Space(.25)
		width, ready := size.Get().Width, size.Get().Width > 0
		if !ready {
			width = 400 * unit
		}
		widest := options.SlideWidth
		if widest <= 0 {
			widest = carouselSlideWidth * unit
		}
		slideW := max(min(width*carouselShare, widest), 1)
		gap := t.Space(4)
		return carouselGeom{
			slideW: slideW, gap: gap, step: slideW + gap, pad: (width - slideW) / 2, unit: unit,
			ready: ready, narrow: width < carouselNarrow*unit,
		}
	})
	// geomStyle styles an element from the layout, which follows the width.
	geomStyle := func(attrs func(g carouselGeom) s.Attr) s.Attr {
		return s.Dynamic(func() s.Attr { return attrs(geom.Get()) })
	}
	root.Style(s.Width(s.Fill), s.MinWidth(0), s.Invisible(func() bool { return !geom.Get().ready }),
		geomStyle(func(g carouselGeom) s.Attr { return s.Gap(g.gap) }))

	// offset is where the track rests and shown where it shows, which follows
	// the pointer and then the glide.
	offset, shown := ui.NewSignal(ui.Point{}), ui.NewSignal(ui.Point{})
	dragging, swiping := ui.NewSignal(false), ui.NewSignal(false)
	hovered, focusIn := ui.NewSignal(false), ui.NewSignal(0)
	bounds := &ui.Rect{}
	var swipeRaw float32
	var cancelSettle func()
	// elapsed is how long the active slide has rotated; drain shows it as the
	// active indicator emptying, and refills when rotation stops.
	var elapsed time.Duration
	drain := ui.NewAnimated(0, ui.Animation{Duration: carouselRefill, Ease: ui.EaseOut})
	// trackFocus counts the parts of the carousel holding the focus, which
	// hold the rotation.
	trackFocus := func(in bool) {
		if in {
			focusIn.Update(func(v int) int { return v + 1 })
		} else {
			focusIn.Update(func(v int) int { return v - 1 })
		}
	}
	rest := func(i int) ui.Point { return ui.Point{X: -float32(i) * geom.Peek().step} }

	canRotate := ui.NewMemo(func() bool {
		return options.Interval > 0 && !ui.Current().Preferences().ReduceMotion
	})

	// choose rests the track on slide i and tells the application, unless the
	// slide is the one in the center already.
	choose := func(i int, announce bool) {
		i = min(max(i, 0), last)
		offset.Set(rest(i))
		if i == index.Peek() {
			return
		}
		index.Set(i)
		root.SetChanged()
		if announce {
			c.Announce(label(i, n))
		}
	}
	ui.Watch(index.Get, func(i, _ int) {
		if at := min(max(i, 0), last); at != i {
			index.Set(at)
			return
		}
		elapsed = 0
		drain.Jump(0)
		if !dragging.Peek() && !swiping.Peek() {
			offset.Set(rest(i))
		}
	})
	ui.Watch(func() float32 { return geom.Get().step }, func(step, _ float32) {
		bounds.X, bounds.W = -float32(last)*step, float32(last)*step
		if !dragging.Peek() && !swiping.Peek() {
			offset.Set(rest(index.Peek()))
		}
	})
	// A drag let go, or a press catching a moving track, rests on a slide.
	ui.Watch(offset.Get, func(p, _ ui.Point) {
		if dragging.Peek() || swiping.Peek() {
			return
		}
		if at := min(max(int(math.Round(float64(-p.X/geom.Peek().step))), 0), last); at != index.Peek() {
			choose(at, true)
		}
	})
	ui.Watch(func() bool { return playing.Get() && canRotate.Get() }, func(on, _ bool) {
		elapsed = 0
		if !on {
			drain.Set(0)
		}
	})

	// snap rests a throw on the slide it would reach, and a flick, which is
	// as fast as carouselFlick, moves at least one slide from the one it left.
	flickReach := ui.Project(0, 1)
	snap := func(p ui.Point) ui.Point {
		g := geom.Peek()
		i, from := int(math.Round(float64(-p.X/g.step))), index.Peek()
		if reach := (p.X - shown.Peek().X) / flickReach; reach < -carouselFlick*g.unit && i <= from {
			i = from + 1
		} else if reach > carouselFlick*g.unit && i >= from {
			i = from - 1
		}
		return rest(min(max(i, 0), last))
	}

	root.Children(func() {
		viewport := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.ClipX),
			themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })).
			Focusable().Role(ui.RoleGroup).Label(m.Text("slides")).
			OnFocus(trackFocus)
		if n > 1 {
			viewport.OnShortcut(0, ui.KeyLeft, func() { choose(index.Peek()-1, true) })
			viewport.OnShortcut(0, ui.KeyRight, func() { choose(index.Peek()+1, true) })
			viewport.OnShortcut(0, ui.KeyHome, func() { choose(0, true) })
			viewport.OnShortcut(0, ui.KeyEnd, func() { choose(last, true) })
			// A horizontal touchpad swipe moves the track one to one; a
			// vertical one scrolls the page.
			viewport.OnScroll(func(ev ui.ScrollEvent) bool {
				if dragging.Peek() || (!swiping.Peek() && abs32(ev.DX) <= abs32(ev.DY)) {
					return false
				}
				step := geom.Peek().step
				if !swiping.Peek() {
					swiping.Set(true)
					swipeRaw = shown.Peek().X
				}
				swipeRaw = min(max(swipeRaw-ev.DX, -float32(last)*step), 0)
				offset.Set(ui.Point{X: swipeRaw})
				if cancelSettle != nil {
					cancelSettle()
				}
				cancelSettle = c.After(carouselSettle, func() {
					swiping.Set(false)
					choose(int(math.Round(float64(-swipeRaw/geom.Peek().step))), true)
				})
				return true
			})
		}
		viewport.Children(func() {
			track := ui.Row().Style(s.NoShrink(true), geomStyle(func(g carouselGeom) s.Attr {
				return s.Of(s.Width(2*g.pad+float32(n)*g.slideW+float32(last)*g.gap), s.Padding(0, g.pad, 0, g.pad), s.Gap(g.gap))
			}))
			if n > 1 {
				var pressX float32
				track.Draggable(offset, ui.DraggableOptions{
					Axis: s.Horizontal, Bounds: bounds, Snap: snap, Animation: carouselGlide,
					Dragging: dragging, Shown: shown,
				})
				track.Style(s.Dynamic(func() s.Attr {
					if dragging.Get() {
						return s.Cursor(s.CursorGrabbing)
					}
					return s.Of()
				}))
				track.OnPointer(func(ev ui.PointerEvent) { pressX = ev.X })
				track.OnClick(func() {
					// A click on a neighbor centers it.
					g := geom.Peek()
					if i := int(math.Floor(float64((pressX - g.pad + g.gap/2) / g.step))); i >= 0 && i < n && i != index.Peek() {
						choose(i, true)
					}
				})
			}
			track.Children(func() {
				for i := range n {
					// e is how near slide i is to the center, from 0 to 1.
					e := func() float32 { return 1 - min(abs32(-shown.Get().X/geom.Get().step-float32(i)), 1) }
					slide := ui.Column().Key(i).Style(
						s.NoShrink(true), s.MinWidth(0),
						geomStyle(func(g carouselGeom) s.Attr { return s.Width(g.slideW) }),
						ui.LiveOpacity(func() float32 { return carouselDim + (1-carouselDim)*e() }),
						ui.LivePose(func() s.Transform {
							k := carouselScale + (1-carouselScale)*e()
							return s.Transform{ScaleX: k, ScaleY: k}
						})).
						Role(ui.RoleGroup).Label(label(i, n)).Disabled(func() bool { return index.Get() != i }).
						// A press on a neighbor reaches the track, which centers it:
						// one over a disabled element reaches nothing.
						IgnoreInput(func() bool { return index.Get() != i })
					if options.Slide != nil {
						slide.Children(func() { options.Slide(i) })
					}
				}
			})
		})
		if n < 2 {
			return
		}

		controls := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), geomStyle(func(g carouselGeom) s.Attr {
			if g.narrow {
				return s.Of(s.Gap(4*g.unit), s.Padding(0, max(0, g.pad-8*g.unit), 0, max(0, g.pad-8*g.unit)))
			}
			return s.Of(s.Gap(8*g.unit), s.Padding(0, g.pad, 0, g.pad))
		}))
		controls.Children(func() {
			ui.Show(canRotate, func() {
				play := carouselButton(
					func() *ui.SVG {
						if playing.Get() {
							return lucide.Pause()
						}
						return lucide.Play()
					},
					func() string {
						if playing.Get() {
							return m.Text("pauseRotation")
						}
						return m.Text("startRotation")
					}, nil)
				play.OnClick(func() { playing.Set(!playing.Peek()) })
			})

			// The indicators are tabs. A choice by them is the user's, while the
			// application's index is followed.
			selected := ui.NewSignal(index.Peek())
			ui.Watch(index.Get, func(i, _ int) { selected.Set(i) })
			ui.Watch(selected.Get, func(i, _ int) {
				if i != index.Peek() {
					choose(i, true)
				}
			})
			tabs := ui.TabsBase(selected)
			tabs.List.Label(m.Text("chooseSlide")).Style(s.MinWidth(0))
			tabs.List.Children(func() {
				for i := range n {
					// Each indicator grows toward a pill as the track nears its
					// slide, so the pill hands over continuously instead of hopping.
					near := func() float32 {
						return max(0, 1-abs32(min(max(-shown.Get().X/geom.Get().step, 0), float32(last))-float32(i)))
					}
					tab := tabs.Tab().Label(label(i, n)).
						FocusRingOffset(-4 * geom.Peek().unit).
						OnFocus(trackFocus)
					tab.Style(
						themed(func(t *ui.Theme) s.Attr { return s.Radius(carouselControl * t.Space(.25) / 2) }),
						geomStyle(func(g carouselGeom) s.Attr {
							w := (carouselDot + (carouselPill-carouselDot)*near()) * g.unit
							padding := 5 * g.unit
							if g.narrow {
								padding = 4 * g.unit
							}
							return s.Of(s.Width(w+2*padding), s.Height(carouselControl*g.unit))
						}))
					ui.Effect(func() {
						drain.Get()
						index.Get()
						tab.Repaint()
					})
					tab.Draw(func(p *ui.Painter, rect ui.Rect) {
						g := geom.Peek()
						w := (carouselDot + (carouselPill-carouselDot)*near()) * g.unit
						dot := carouselDot * g.unit
						base := s.Palette.TextMuted.Alpha(.45)
						if p.Hovered() {
							base = s.Palette.TextMuted
						}
						pill := ui.Rect{X: rect.X + (rect.W-w)/2, Y: rect.Y + (rect.H-dot)/2, W: w, H: dot}
						p.Fill(pill, base, dot/2)
						p.Fill(pill, s.Palette.Text.Alpha(near()), dot/2)
						// The drain covers the fill from the right as the slide's
						// time runs out.
						if d := drain.Peek(); i == index.Peek() && d > 0 {
							p.Fill(ui.Rect{X: pill.X + pill.W*(1-d), Y: pill.Y, W: pill.W * d, H: pill.H}, base, dot/2)
						}
					})
				}
			})
			ui.Box().Style(s.Grow(1))
			arrows := ui.Row().Style(s.NoShrink(true), geomStyle(func(g carouselGeom) s.Attr {
				if g.narrow {
					return s.Gap(4 * g.unit)
				}
				return s.Gap(8 * g.unit)
			}))
			arrows.Children(func() {
				// The arrows stay focusable at the ends, so the focus is not lost.
				prev := carouselButton(lucide.ChevronLeft, func() string { return m.Text("previousSlide") }, func() bool { return index.Get() == 0 })
				next := carouselButton(lucide.ChevronRight, func() string { return m.Text("nextSlide") }, func() bool { return index.Get() == last })
				prev.OnClick(func() {
					if index.Peek() > 0 {
						choose(index.Peek()-1, true)
					}
				})
				next.OnClick(func() {
					if index.Peek() < last {
						choose(index.Peek()+1, true)
					}
				})
			})
		})

		// Rotation counts the active slide's time, frame by frame, while
		// nothing holds it.
		inView := root.InView(ui.InViewOptions{})
		running := ui.NewMemo(func() bool {
			return canRotate.Get() && playing.Get() && !hovered.Get() && focusIn.Get() == 0 &&
				!dragging.Get() && !swiping.Get() && inView.Get()
		})
		root.OnHover(func(in bool) { hovered.Set(in) })
		loop := ui.OnFrame(func(f ui.Frame) bool {
			elapsed += f.Delta
			if elapsed >= options.Interval {
				next := index.Peek() + 1
				if next > last {
					next = 0
				}
				choose(next, false)
			}
			drain.Jump(min(float32(elapsed)/float32(options.Interval), 1))
			return true
		})
		loop.Stop()
		ui.Watch(running.Get, func(on, _ bool) {
			if on {
				loop.Start()
			} else {
				loop.Stop()
			}
		})
	})
	return root
}

// carouselButton is a round, bordered control of a Carousel. A dim one stays
// focusable but looks unavailable, for an arrow at the end.
func carouselButton(icon func() *ui.SVG, label func() string, dim func() bool) ui.Element {
	b := ui.ButtonBase().Label(label)
	b.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorDefault))
	b.Style(
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed), s.Scale(.97)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
		themed(func(t *ui.Theme) s.Attr {
			size := max(carouselControl*t.Space(.25), TouchMin())
			return s.Of(s.Width(size), s.Height(size), s.Radius(size/2))
		}))
	if dim != nil {
		b.Style(s.Dynamic(func() s.Attr {
			if dim() {
				return s.Of(s.Opacity(.5), s.TextColor(s.Palette.TextMuted))
			}
			return s.Of()
		}))
	}
	b.Children(func() {
		ui.Icon(icon).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(4)), s.Height(t.Space(4))) })).
			ContentTransition(ui.ContentTransition{Animation: ui.Animation{Duration: 160 * time.Millisecond}})
	})
	Tooltip(b, label)
	return b
}

func abs32(v float32) float32 { return float32(math.Abs(float64(v))) }
