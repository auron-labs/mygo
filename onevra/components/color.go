package components

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/plugins/glass"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ColorControl exposes layout and an input-driven Changed result. Keep this
// handle when applying Element layout methods, which return ui.Element.
type ColorControl struct {
	ui.Element
	changed bool
}

// Changed reports a color value changed by input during this build.
func (c *ColorControl) Changed() bool { return c.changed }

type colorHSV struct{ h, s, v float64 }

func colorToHSV(c style.Color) colorHSV {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	d := hi - lo
	x := colorHSV{v: hi}
	if hi > 0 {
		x.s = d / hi
	}
	if d == 0 {
		return x
	}
	switch hi {
	case r:
		x.h = math.Mod((g-b)/d+6, 6) * 60
	case g:
		x.h = ((b-r)/d + 2) * 60
	default:
		x.h = ((r-g)/d + 4) * 60
	}
	return x
}

func (x colorHSV) color(alpha uint8) style.Color {
	channel := func(n float64) uint8 {
		k := math.Mod(n+x.h/60, 6)
		v := x.v * (1 - x.s*max(0, min(k, 4-k, 1)))
		return uint8(math.Round(max(0, min(1, v)) * 255))
	}
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	return style.Color{R: channel(5), G: channel(3), B: channel(1), A: alpha}
}

func colorHex(c style.Color) string { return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B) }

func parseColorHex(s string, alpha uint8) (style.Color, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 && len(s) != 8 {
		return style.Color{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return style.Color{}, false
	}
	if len(s) == 8 {
		alpha = uint8(v & 0xff)
		v >>= 8
	}
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	return style.Color{R: uint8((v >> 16) & 0xff), G: uint8((v >> 8) & 0xff), B: uint8(v & 0xff), A: alpha}, true
}

type colorViewState struct {
	hsv    colorHSV
	hsl    colorHSL
	last   style.Color
	fields [5]string
	format colorFormat
}

func (s *colorViewState) sync(c style.Color) {
	s.fields = [5]string{strconv.Itoa(int(c.R)), strconv.Itoa(int(c.G)), strconv.Itoa(int(c.B)), colorHex(c), colorDecimal(float64(c.A)*100/255) + "%"}
	if s.format != colorRGBA {
		for i := 0; i < 3; i++ {
			v, _ := s.channel(i, c)
			s.fields[i] = colorDecimal(v)
			if i > 0 {
				s.fields[i] += "%"
			}
		}
	}
	s.last = c
}

// ColorView edits an application-owned sRGB color in place. It includes a
// saturation/brightness plane, hue and opacity sliders, RGBA/HSBA/HSLA
// selection, RGB byte or HSB/HSL degree/percent fields, a six-digit Hex field (also
// accepts eight-digit RRGGBBAA), and opacity percent. Mode changes do not change
// the color or report Changed. The Copy color native menu copies RGBA, HSBA,
// HSLA or HEX text, including alpha. Numeric prefixes scrub horizontally by one
// unit per theme-scaled DIP and support arrow keys and Home/End. Hex uses a
// plain text field with a decorative prefix, without numeric stepping or scrubbing.
// Unsupported text is rejected; valid text applies immediately. Incomplete drafts survive while focused and
// reset on submission or blur. External changes replace drafts. Hue is retained
// through gray/black edits. RGB/HSV edits map wide-gamut inputs to sRGB;
// opacity-only edits preserve their gamut. Disable or key a parent before construction.
// The plane supports arrow keys; sliders retain MyGo keyboard/accessibility input.
func ColorView(value *style.Color) *ColorControl {
	c := ui.Current()
	words := localized()
	if value == nil {
		panic("components.ColorView: nil color")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	out := &ColorControl{Element: ui.Column().Style(style.Width(t.Space(64)), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Gap(t.Space(2))).Role(ui.RoleGroup)}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(out.Element, "color-view", func() colorViewState {
		s := colorViewState{hsv: colorToHSV(value.SRGB())}
		s.hsl = s.hsv.hsl()
		s.sync(*value)
		return s
	})
	if st.last != *value {
		st.hsv = colorToHSV(value.SRGB())
		st.hsl = st.hsv.hsl()
		st.sync(*value)
	}
	set := func(next style.Color, source colorFormat) {
		if next != *value {
			*value = next
			out.changed = true
		}
		st.refreshModels(next, source)
		st.sync(*value)
	}
	out.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		plane := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(40)), style.Radius(t.Radius), style.Cursor(style.CursorCrosshair)).Focusable().FocusRing(false).Role(ui.RoleSlider).Label(words.SaturationBrightness)
		fingers := ui.Local(plane, "color-plane-fingers", func() fingerTrack { return fingerTrack{} })
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		_, _, held := plane.Dragged()
		var knob ui.Element
		plane.Children(func() {
			// A real child hit target includes the part painted outside the plane.
			// The plane still owns keyboard focus and color coordinates.
			knob = ui.Box().Key("thumb").Style(style.Position(style.Absolute))
			_, _, knobHeld := knob.Dragged()
			held = held || knobHeld
		})
		target := float32(0)
		// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
		if held && !plane.IsDisabled() {
			target = 1
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		press := plane.Animate(0, target, 150*time.Millisecond)
		diameter := t.Space(4.5) * (1 + .15*press)
		x := st.hsv
		enabled := !plane.IsDisabled()
		if !enabled {
			*fingers = fingerTrack{}
		}
		if enabled {
			if held {
				// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
				px, py, _ := plane.PointerPosition()
				r := plane.LayoutBounds()
				if r.W > 0 && r.H > 0 {
					x.s = float64(px / r.W)
					x.v = 1 - float64(py/r.H)
					// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
					plane.Focus()
				}
			}
			// A touchscreen sends a finger drag as raw touches beside the
			// scrolling it makes of it.
			r := plane.LayoutBounds()
			fingers.follow(plane, fingerBoth, func(_, _ float32) {
				if r.W > 0 && r.H > 0 {
					x.s = float64(max(0, min(1, fingers.x/r.W)))
					x.v = 1 - float64(max(0, min(1, fingers.y/r.H)))
					// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
					plane.Focus()
				}
			})
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			switch {
			case plane.Shortcut(0, ui.KeyRight):
				x.s += .01
			case plane.Shortcut(0, ui.KeyLeft):
				x.s -= .01
			case plane.Shortcut(0, ui.KeyUp):
				x.v += .01
			case plane.Shortcut(0, ui.KeyDown):
				x.v -= .01
			}
			x.s = max(0, min(1, x.s))
			x.v = max(0, min(1, x.v))
			if x != st.hsv {
				st.hsv = x
				set(x.color(value.A), colorHSBA)
			}
		}
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TopPercent is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .LeftPercent is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Size is an attribute now: put s.Width(…), s.Height(…) in the element's Style, given a signal or a function of the state
		knob.Size(diameter, diameter).LeftPercent(float32(x.s)*100).TopPercent(float32(1-x.v)*100).
			Margin(-diameter/2, 0, 0, -diameter/2)
		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		plane.HandleInput(func(ev ui.InputEvent) bool { return enabled && fingers.takesScroll(ev) })
		plane.Range(0, 100, x.s*100).Step(1).Value(fmt.Sprintf("%.0f%% saturation, %.0f%% brightness", x.s*100, x.v*100))
		focus := plane.FocusVisible()
		plane.Draw(func(p *ui.Painter, r ui.Rect) {
			hue := colorHSV{h: st.hsv.h, s: 1, v: 1}.color(255)
			p.FillGradient(r, ui.LinearGradient{From: style.RGB(255, 255, 255), To: hue, Angle: 90}, t.Radius)
			p.FillGradient(r, ui.LinearGradient{From: style.RGBA(0, 0, 0, 0), To: style.RGB(0, 0, 0), Angle: 180}, t.Radius)
			cx := r.X + r.W*float32(st.hsv.s)
			cy := r.Y + r.H*float32(1-st.hsv.v)
			paintColorPlaneKnob(p, ui.Rect{X: cx - diameter/2, Y: cy - diameter/2, W: diameter, H: diameter}, press)
			if focus {
				// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
				p.FocusRing(r, [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
			}
		})
		h := st.hsv.h
		hs := colorChannel(&h, 360, words.Hue, func(p *ui.Painter, r ui.Rect) {
			for i := 0; i < 6; i++ {
				a := colorHSV{h: float64(i) * 60, s: 1, v: 1}.color(255)
				b := colorHSV{h: float64(i+1) * 60, s: 1, v: 1}.color(255)
				p.FillGradient(ui.Rect{X: r.X + r.W*float32(i)/6, Y: r.Y, W: r.W/6 + .5, H: r.H}, ui.LinearGradient{From: a, To: b, Angle: 90}, 0)
			}
		})
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if hs.Changed() {
			st.hsv.h = h
			set(st.hsv.color(value.A), colorHSBA)
		}
		a := float64(value.A) / 255
		as := colorChannel(&a, 1, words.Opacity, func(p *ui.Painter, r ui.Rect) {
			paintColorChecks(p, r, t.Space(1.5))
			p.FillGradient(r, ui.LinearGradient{From: value.Alpha(0), To: value.Alpha(1), Angle: 90}, 0)
		})
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if as.Changed() {
			next := *value
			next.A = uint8(math.Round(a * 255))
			set(next, colorAlpha)
		}
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			labels := [...]string{"RGBA", "HSBA", "HSLA"}
			format := Button("", ButtonGhost).Label(words.ColorFormat).Style(style.Padding(0))
			format.Menu(func(m *ui.Menu) {
				for i, label := range labels {
					// TODO(mygo 1.0): this handler changes st.format, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					m.Item(label).Checked(st.format == colorFormat(i)).OnClick(func() {
						st.format = colorFormat(i)
						st.sync(*value)
					})
				}
			})
			format.Children(func() {
				Text(labels[st.format]).SingleLine()
				// TODO(mygo 1.0): .Size(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				Icon(lucide.ChevronDown()).Style(style.Width(t.Space(3)), style.Height(t.Space(3)), style.TextColor(style.Palette.TextMuted))
			})
			ui.Box().Style(style.Grow(1))
			// TODO(mygo 1.0): .Size(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			copy := Button("", ButtonGhost).Label(words.CopyColor).Style(style.Width(t.Space(6)), style.Height(t.Space(6)), style.Padding(t.Space(1.5)))
			copy.Children(func() {
				// TODO(mygo 1.0): .Size(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				Icon(lucide.Copy()).Style(style.Width(t.Space(3)), style.Height(t.Space(3)), style.TextColor(style.Palette.TextMuted))
			})
			copy.Menu(func(m *ui.Menu) {
				for _, format := range []string{"RGBA", "HSBA", "HSLA", "HEX"} {
					m.Item(format).OnClick(func() {
						c.WriteClipboard(colorCopyText(*value, format))
					})
				}
			})
		})
		field := func(i int, label string) { colorField(st, value, i, label, set) }
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			labels := [3]string{"R", "G", "B"}
			if st.format == colorHSBA {
				labels = [3]string{"H", "S", "B"}
			}
			if st.format == colorHSLA {
				labels = [3]string{"H", "S", "L"}
			}
			for i, label := range labels {
				field(i, label)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() { field(3, "#"); field(4, "A") })
	})
	dimmed(out.Element)
	return out
}

func paintColorPlaneKnob(p *ui.Painter, k ui.Rect, held float32) {
	rad := k.H / 2
	if held > 0 {
		glass.Paint(p, k, rad, glass.Glass{Style: glass.Clear})
	}
	p.Border(k, style.RGBA(0, 0, 0, .4), 3-held, rad)
	p.Border(k, style.RGBA(255, 255, 255, 1-.15*held), 2-held, rad)
}

func colorChannel(value *float64, hi float64, label string, paint func(*ui.Painter, ui.Rect)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	d := t.Space(5)
	var e ui.Element
	// TODO(mygo 1.0): .Height(d) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(style.Fill), style.Height(d)).Children(func() {
		// Keep a generous hit area around the narrow thumb while aligning the
		// visible track with the plane. SliderBase maps its padded content box.
		// TODO(mygo 1.0): .Left(-d / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Right(-d / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Height(d) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .PaddingX(d / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		e = ui.SliderBase(value, 0, hi).Style(style.Position(style.Absolute), style.Left(-d/2), style.Right(-d/2), style.Height(d), style.Padding(0, d/2, 0, d/2)).Label(label).FocusRing(false)
	})
	// Apply pending input before capturing the fraction for this frame's paint.
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	e.Changed()
	// A touchscreen sends a finger drag as raw touches beside the scrolling
	// it makes of it, where phones raise pointer drags.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	fingers := ui.Local(e, "color-channel-fingers", func() fingerTrack { return fingerTrack{} })
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	enabled := !e.IsDisabled()
	if !enabled {
		*fingers = fingerTrack{}
	}
	r := e.LayoutBounds()
	span := r.W - d
	fingers.follow(e, fingerHorizontal, func(_, _ float32) {
		if !enabled || span <= 0 {
			return
		}
		*value = float64(max(0, min(1, (fingers.x-d/2)/span))) * hi
		e.SetChanged()
	})
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	e.HandleInput(func(ev ui.InputEvent) bool { return enabled && fingers.takesScroll(ev) })
	fraction := float32(*value / hi)
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	_, _, held := e.Dragged()
	target := float32(0)
	if held && !e.IsDisabled() {
		target = 1
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	glass := e.Animate(0, target, 150*time.Millisecond)
	focus := e.FocusVisible()
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		bar := ui.Rect{X: r.X + d/2, Y: r.Y + d*.2, W: max(0, r.W-d), H: d * .6}
		p.Clip(bar, bar.H/2, func() { paint(p, bar) })
		x, y := bar.X+bar.W*fraction, r.Y+d/2
		grow := 1 + .35*glass
		w, h := t.Space(1.5)*grow, t.Space(4)*grow
		knob := ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h}
		paintSliderKnob(p, t, knob, glass, focus)
		if glass > 0 {
			rad := min(w, h) / 2
			p.Border(knob, style.RGBA(0, 0, 0, .4*glass), 2, rad)
			p.Border(knob, style.RGBA(255, 255, 255, .85*glass), 1, rad)
		}
	})
	return e
}

func paintColorChecks(p *ui.Painter, r ui.Rect, size float32) {
	p.Fill(r, style.RGB(255, 255, 255), 0)
	for row, y := 0, r.Y; y < r.Y+r.H; row, y = row+1, y+size {
		for col, x := 0, r.X; x < r.X+r.W; col, x = col+1, x+size {
			if (row+col)%2 == 0 {
				p.Fill(ui.Rect{X: x, Y: y, W: min(size, r.X+r.W-x), H: min(size, r.Y+r.H-y)}, style.RGB(205, 205, 205), 0)
			}
		}
	}
}

// ColorPicker creates a rectangular color swatch opening ColorView in a
// dismissible Popover. Size, Border (stroke width/color), Radius and Padding can
// be customized on the returned Element. Use Label for its accessible name.
// Enter/Space activate; Escape/outside press dismiss. Changed reports edits,
// not opening/closing. Key or disable a parent, not the returned element.
func ColorPicker(value *style.Color) *ColorControl {
	c := ui.Current()
	if value == nil {
		panic("components.ColorPicker: nil color")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Size(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	out := &ColorControl{Element: ui.ButtonBase().Style(style.Width(t.Space(12)), style.Height(t.Space(8)), style.Padding(t.Space(1)), style.Radius(t.Radius/2), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Role(ui.RoleColorWell)}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(out.Element, "color-open", func() bool { return false })
	if out.IsDisabled() {
		*open = false
	} else if out.Clicked() {
		*open = !*open
	}
	out.Children(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(t.Radius/2), style.Overflow(style.Clip)).Draw(func(p *ui.Painter, r ui.Rect) { paintColorChecks(p, r, t.Space(1.5)); p.Fill(r, *value, 0) })
	})
	Popover(out.Element, open, func(panel ui.Element) {
		// TODO(mygo 1.0): .MaxWidthPercent is an attribute now: put s.MaxWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		panel.Padding(t.Space(3)).MaxWidthPercent(100)
		view := ColorView(value)
		out.changed = view.Changed()
	})
	out.Expanded(*open).Value("#" + colorHex(*value)).Description(fmt.Sprintf("#%s, %.0f%% opacity", colorHex(*value), float64(value.A)*100/255))
	dimmed(out.Element)
	return out
}
