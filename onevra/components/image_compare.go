package components

import (
	"math"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ImageCompareOptions configures a before-and-after comparison.
type ImageCompareOptions struct {
	// Orientation defaults to Horizontal, with before on the left; Vertical
	// puts before on top. Unrecognized values are Horizontal.
	Orientation Orientation
	// BeforeLabel and AfterLabel caption the two sides; an empty string
	// omits its caption. Captions are decorative and hidden from assistive
	// technology; name the comparison with ImageCompareControl.Label.
	BeforeLabel, AfterLabel string
	// AspectRatio is the frame's width divided by its height. Zero uses 3/2;
	// a negative value leaves the height to the host. Nonfinite is invalid.
	AspectRatio float32
	// Default, from 0 to 100, is the position double-clicking the handle
	// restores. Zero uses 50; values outside the range are clamped.
	Default float32
}

// ImageCompareControl exposes the frame element. Keep this handle to add
// OnChange after Element layout methods, which return ui.Element.
type ImageCompareControl struct {
	ui.Element
	handle   ui.Element
	onChange []func()
}

// OnChange runs fn when the user moves the divider, not when the application
// sets the position.
func (c *ImageCompareControl) OnChange(fn func()) *ImageCompareControl {
	c.onChange = append(c.onChange, fn)
	return c
}

// Label sets the accessible name of the focusable divider handle.
func (c *ImageCompareControl) Label(label string) *ImageCompareControl {
	c.handle.Label(label)
	return c
}

// AutoFocus focuses the divider handle.
func (c *ImageCompareControl) AutoFocus() *ImageCompareControl {
	c.handle.AutoFocus()
	return c
}

// ImageCompare overlays before on after in a rounded, clipped frame and
// reveals before up to a draggable divider. position is the
// application-owned share of the frame, from 0 to 100, that before covers;
// it must be nonnil and finite, and values outside the range are clamped
// when shown. Both builders lay out at the full frame size so their content
// stays aligned, and both remain built at every position. Nil builders
// leave their side empty. Content receives no pointer input.
//
//	ImageCompare(position, func() { ui.Image(raw).Fit(ui.Cover) },
//		func() { ui.Image(edited).Fit(ui.Cover) },
//		ImageCompareOptions{BeforeLabel: "Before", AfterLabel: "After"}).
//		Label("Comparison").Style(s.Width(s.Fill))
//
// Pressing anywhere on the frame moves the divider there with a spring;
// dragging tracks the pointer and keeps its release velocity as it settles,
// while the handle stretches into a capsule. Double-clicking the handle
// restores Default. The focusable handle reports its position as a slider:
// axis arrows move it by 1, or 10 with Shift, PageUp/PageDown by 10, and
// Home/End to 0 and 100. Captions fade as the divider nears them. Reduced
// Motion moves the divider at once. Label defaults to "Divider".
func ImageCompare(position *ui.Signal[float32], before, after func(), options ...ImageCompareOptions) *ImageCompareControl {
	if len(options) > 1 {
		panic("components.ImageCompare: at most one options value")
	}
	o := ImageCompareOptions{}
	if len(options) == 1 {
		o = options[0]
	}
	finite := func(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
	if position == nil || !finite(position.Peek()) {
		panic("components.ImageCompare: the position must be nonnil and finite")
	}
	if !finite(o.AspectRatio) || !finite(o.Default) {
		panic("components.ImageCompare: the aspect ratio and default must be finite")
	}
	if o.AspectRatio == 0 {
		o.AspectRatio = 3.0 / 2
	}
	if o.Default == 0 {
		o.Default = 50
	}
	c := ui.Current()
	clamp := func(v float32) float32 { return max(0, min(v, 100)) }
	vertical := o.Orientation == Vertical
	axis := fingerHorizontal
	if vertical {
		axis = fingerVertical
	}
	frame := ui.Box().Style(s.Overflow(s.Clip), s.Background(s.Palette.Surface),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(t.Radius), s.MinWidth(t.Space(20)), s.MinHeight(t.Space(20)))
		}))
	if o.AspectRatio > 0 {
		frame.Style(s.AspectRatio(o.AspectRatio))
	}
	ctl := &ImageCompareControl{Element: frame}
	// shown is the divider's painted position: a press springs to it, a drag
	// follows the pointer.
	shown := ui.NewAnimated(clamp(position.Peek()), ui.Smooth)
	var dragging bool
	ui.Watch(func() float32 { return clamp(position.Get()) }, func(v, _ float32) {
		if dragging {
			shown.Jump(v)
		} else {
			shown.Set(v)
		}
	})
	held := ui.NewSignal(false)
	stretch := ui.AnimateTo(func() float32 {
		if held.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 150 * time.Millisecond})
	frame.Children(func() {
		fill := func(e ui.Element) ui.Element {
			return e.Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))
		}
		layer := fill(ui.Box().Key("after"))
		if after != nil {
			layer.Children(after)
		}
		// The revealed region keeps before at the frame size; a tiny minimum
		// share keeps the scale finite while before is fully hidden.
		share := func() float32 { return max(shown.Get(), 0.01) }
		revealed := func() s.Length { return s.Percent(share()) }
		whole := func() s.Length { return s.Percent(100 * 100 / share()) }
		reveal := ui.Box().Key("before").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Overflow(s.Clip))
		if vertical {
			reveal.Style(s.Right(0), s.Height(revealed))
		} else {
			reveal.Style(s.Bottom(0), s.Width(revealed))
		}
		reveal.Children(func() {
			content := ui.Box().Key("content").Style(s.Position(s.Absolute), s.Left(0), s.Top(0))
			if vertical {
				content.Style(s.Right(0), s.Height(whole))
			} else {
				content.Style(s.Bottom(0), s.Width(whole))
			}
			if before != nil {
				content.Children(before)
			}
		})
		caption := func(key, text string) (e ui.Element, ok bool) {
			if text == "" {
				return ui.Element{}, false
			}
			return Badge(text).Key(key).Style(s.Position(s.Absolute), s.Background(s.RGBA(0, 0, 0, .5)), s.TextColor(s.RGB(255, 255, 255)),
				s.BorderWidth(0), s.BorderColor(s.Transparent)).Role(ui.RoleNone), true
		}
		beforeCaption, hasBefore := caption("before-caption", o.BeforeLabel)
		afterCaption, hasAfter := caption("after-caption", o.AfterLabel)

		handle := fill(ui.Box().Key("handle")).Focusable().FocusRing(false).
			Role(ui.RoleSlider).Label(func() string { return localized().Divider })
		ctl.handle = handle
		size := handle.Size()
		extent := func() float32 {
			if vertical {
				return size.Peek().Height
			}
			return size.Peek().Width
		}
		set := func(v float32) {
			if v = clamp(v); v == position.Peek() {
				return
			}
			position.Set(v)
			for _, fn := range ctl.onChange {
				fn()
			}
		}
		at := func(x, y float32) float32 {
			if vertical {
				x = y
			}
			if extent() <= 0 {
				return clamp(position.Peek())
			}
			return clamp(x / extent() * 100)
		}

		// A touchscreen sends a finger drag as raw touches beside the
		// scrolling it makes of it, where phones raise pointer drags.
		var fingers fingerTrack
		fingers.attach(handle, axis, func() bool { return true }, func(dx, dy float32) {
			if extent() <= 0 {
				return
			}
			d := dx
			if vertical {
				d = dy
			}
			set(position.Peek() + d/extent()*100)
		})
		// A drag tracks the pointer; a press springs to it. recentered ignores
		// the press that double-clicked, and what follows it.
		var recentered bool
		handle.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			p := ev.X
			if vertical {
				p = ev.Y
			}
			switch ev.Kind {
			case ui.PointerPress:
				held.Set(true)
				dragging, recentered = false, false
				near := ui.Current().Theme().Space(5)
				if ev.Clicks >= 2 && math.Abs(float64(p-shown.Peek()/100*extent())) <= float64(near) {
					recentered = true
					set(o.Default)
					return
				}
				handle.Focus()
				set(at(ev.X, ev.Y))
			case ui.PointerMove:
				if held.Peek() && !recentered {
					dragging = true
					set(at(ev.X, ev.Y))
				}
			case ui.PointerRelease, ui.PointerCancel:
				held.Set(false)
				dragging, recentered = false, false
			}
		})

		back, forth := ui.KeyLeft, ui.KeyRight
		if vertical {
			back, forth = ui.KeyUp, ui.KeyDown
		}
		handle.OnKey(func(ev ui.KeyEvent) bool {
			var step float32
			switch {
			case ev.Mods == 0 && ev.Key == back:
				step = -1
			case ev.Mods == ui.Shift && ev.Key == back, ev.Mods == 0 && ev.Key == ui.KeyPageDown:
				step = -10
			case ev.Mods == 0 && ev.Key == forth:
				step = 1
			case ev.Mods == ui.Shift && ev.Key == forth, ev.Mods == 0 && ev.Key == ui.KeyPageUp:
				step = 10
			case ev.Mods == 0 && ev.Key == ui.KeyHome:
				set(0)
				return true
			case ev.Mods == 0 && ev.Key == ui.KeyEnd:
				set(100)
				return true
			default:
				return false
			}
			set(clamp(position.Peek()) + step)
			return true
		})
		handle.Range(0, 100, func() float64 { return float64(clamp(position.Get())) }).Step(1)
		cursor, icon := s.CursorResizeEW, lucide.ChevronsLeftRight()
		if vertical {
			cursor, icon = s.CursorResizeNS, lucide.ChevronsUpDown()
		}
		handle.Style(s.Cursor(cursor))

		// Captions fade over Space(4) as the divider reaches them.
		fade := func(e ui.Element, inset s.Attr, beforeSide bool) {
			e.Style(inset, s.Opacity(func() float32 {
				t := c.Theme()
				size.Get()
				r, bounds := e.LayoutBounds(), handle.LayoutBounds()
				if r.W == 0 {
					return 1
				}
				lo, hi := r.X-bounds.X, r.X-bounds.X+r.W
				line := shown.Get() / 100 * bounds.W
				if vertical {
					lo, hi = r.Y-bounds.Y, r.Y-bounds.Y+r.H
					line = shown.Get() / 100 * bounds.H
				}
				d := line - hi - t.Space(2)
				if !beforeSide {
					d = lo - line - t.Space(2)
				}
				return max(0, min(1, d/t.Space(4)))
			}))
		}
		if hasBefore {
			fade(beforeCaption, themed(func(t *ui.Theme) s.Attr { return s.Of(s.Top(t.Space(3)), s.Left(t.Space(3))) }), true)
		}
		if hasAfter {
			fade(afterCaption, themed(func(t *ui.Theme) s.Attr {
				if vertical {
					return s.Of(s.Bottom(t.Space(3)), s.Left(t.Space(3)))
				}
				return s.Of(s.Top(t.Space(3)), s.Right(t.Space(3)))
			}), false)
		}

		handle.Draw(func(p *ui.Painter, r ui.Rect) {
			t := ui.Current().Theme()
			pos, grow := shown.Peek()/100, stretch.Peek()
			bar := ui.Rect{X: r.X + r.W*pos - 1, Y: r.Y, W: 2, H: r.H}
			cx, cy := r.X+r.W*pos, r.Y+r.H/2
			w, h := t.Space(8), t.Space(8)*(1+.5*grow)
			if vertical {
				bar = ui.Rect{X: r.X, Y: r.Y + r.H*pos - 1, W: r.W, H: 2}
				cx, cy = r.X+r.W/2, r.Y+r.H*pos
				w, h = h, w
			}
			p.Shadow(bar, 0, 0, 0, 6, 0, s.RGBA(0, 0, 0, .25))
			p.Fill(bar, s.RGB(255, 255, 255), 0)
			knob := ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}
			paintSliderKnob(p, t, knob, grow, handle.FocusVisible())
			size := t.Space(4)
			color := s.RGB(38, 38, 38).Mix(s.RGB(255, 255, 255), grow)
			p.Icon(icon, ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}, color)
		})
		ui.Effect(func() {
			shown.Get()
			stretch.Get()
			handle.Repaint()
		})
	})
	dimmed(frame)
	return ctl
}
