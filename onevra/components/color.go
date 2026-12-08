package components

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ColorControl exposes layout on Element and the color edits of its user.
// Keep this handle to call OnChange after applying Element methods, which
// return ui.Element.
type ColorControl struct {
	ui.Element
	state    *colorViewState
	onChange []func()
}

// OnChange runs fn after the user changes the color, not as the application
// sets it or as a picker opens and closes.
func (c *ColorControl) OnChange(fn func()) *ColorControl {
	c.onChange = append(c.onChange, fn)
	return c
}

func (c *ColorControl) changed() {
	for _, fn := range c.onChange {
		fn()
	}
}

type colorHSV struct{ h, s, v float64 }

// colorBytes returns the sRGB color of its channels. Colors built from a
// literal are not set, and style attributes ignore them.
func colorBytes(r, g, b, a uint8) s.Color {
	c := s.RGB(r, g, b)
	c.A = a
	return c
}

func colorToHSV(c s.Color) colorHSV {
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

func (x colorHSV) color(alpha uint8) s.Color {
	channel := func(n float64) uint8 {
		k := math.Mod(n+x.h/60, 6)
		v := x.v * (1 - x.s*max(0, min(k, 4-k, 1)))
		return uint8(math.Round(max(0, min(1, v)) * 255))
	}
	return colorBytes(channel(5), channel(3), channel(1), alpha)
}

func colorHex(c s.Color) string { return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B) }

func parseColorHex(text string, alpha uint8) (s.Color, bool) {
	text = strings.TrimPrefix(strings.TrimSpace(text), "#")
	if len(text) != 6 && len(text) != 8 {
		return s.Color{}, false
	}
	v, err := strconv.ParseUint(text, 16, 32)
	if err != nil {
		return s.Color{}, false
	}
	if len(text) == 8 {
		alpha = uint8(v & 0xff)
		v >>= 8
	}
	return colorBytes(uint8((v>>16)&0xff), uint8((v>>8)&0xff), uint8(v&0xff), alpha), true
}

// colorViewState is what a ColorView keeps beside its color: the hue and
// saturation that gray and black edits must not lose, the format its fields
// show, and the text and numbers of the fields.
type colorViewState struct {
	hsv      *ui.Signal[colorHSV]
	hsl      *ui.Signal[colorHSL]
	format   *ui.Signal[colorFormat]
	fields   [5]*ui.Signal[string]
	channels [5]*ui.Signal[float64]
	// accepted is the text each field held when it was last valid.
	accepted [5]string
	last     s.Color
	// editing is the field whose draft a sync leaves alone, -1 for none.
	editing int
}

func newColorViewState(c s.Color) *colorViewState {
	hsv := colorToHSV(c.SRGB())
	st := &colorViewState{
		hsv:     ui.NewSignal(hsv),
		hsl:     ui.NewSignal(hsv.hsl()),
		format:  ui.NewSignal(colorRGBA),
		last:    c,
		editing: -1,
	}
	st.accepted = st.texts(c)
	for i := range st.fields {
		st.fields[i] = ui.NewSignal(st.accepted[i])
		channel := 0.0
		if i != 3 {
			channel, _ = st.channel(i, c)
		}
		st.channels[i] = ui.NewSignal(channel)
	}
	return st
}

// texts returns the canonical text of each field for c.
func (st *colorViewState) texts(c s.Color) [5]string {
	fields := [5]string{strconv.Itoa(int(c.R)), strconv.Itoa(int(c.G)), strconv.Itoa(int(c.B)), colorHex(c), colorDecimal(float64(c.A)*100/255) + "%"}
	if st.format.Peek() != colorRGBA {
		for i := 0; i < 3; i++ {
			v, _ := st.channel(i, c)
			fields[i] = colorDecimal(v)
			if i > 0 {
				fields[i] += "%"
			}
		}
	}
	return fields
}

func (st *colorViewState) setField(i int, text string) {
	st.accepted[i] = text
	st.fields[i].Set(text)
}

// sync shows c in the fields, except a draft being edited.
func (st *colorViewState) sync(c s.Color) {
	for i, text := range st.texts(c) {
		if i != st.editing {
			st.setField(i, text)
		}
	}
	for _, i := range [...]int{0, 1, 2, 4} {
		v, _ := st.channel(i, c)
		st.channels[i].Set(v)
	}
	st.last = c
}

// ColorView edits an application-owned sRGB color in place. It includes a
// saturation/brightness plane, hue and opacity sliders, RGBA/HSBA/HSLA
// selection, RGB byte or HSB/HSL degree/percent fields, a six-digit Hex field (also
// accepts eight-digit RRGGBBAA), and opacity percent. Mode changes do not change
// the color or report OnChange. The Copy color native menu copies RGBA, HSBA,
// HSLA or HEX text, including alpha. Numeric prefixes scrub horizontally by one
// unit per theme-scaled DIP and support arrow keys and Home/End. Hex uses a
// plain text field with a decorative prefix, without numeric stepping or scrubbing.
// Unsupported text is rejected; valid text applies immediately. Incomplete drafts survive while focused and
// reset on submission or blur. External changes replace drafts. Hue is retained
// through gray/black edits. RGB/HSV edits map wide-gamut inputs to sRGB;
// opacity-only edits preserve their gamut. Disable a parent to disable the view.
// The plane supports arrow keys; sliders retain MyGo keyboard/accessibility input.
func ColorView(value *ui.Signal[s.Color]) *ColorControl {
	if value == nil {
		panic("components.ColorView: nil color")
	}
	words := localized()
	st := newColorViewState(value.Peek())
	out := &ColorControl{state: st, Element: ui.Column().Role(ui.RoleGroup).Style(themed(func(t *ui.Theme) s.Attr {
		return s.Of(s.Width(t.Space(64)), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Gap(t.Space(2)))
	}))}
	// set takes the color a user edit made. The color's own change must not
	// make the view forget the latent hue and saturation that the edit kept.
	set := func(next s.Color, source colorFormat) {
		if next != value.Peek() {
			st.last = next
			value.Set(next)
			out.changed()
		}
		st.refreshModels(next, source)
		st.sync(next)
	}
	ui.Watch(value.Get, func(v, _ s.Color) {
		if v != st.last {
			hsv := colorToHSV(v.SRGB())
			st.hsv.Set(hsv)
			st.hsl.Set(hsv.hsl())
			st.sync(v)
		}
	})
	out.Children(func() {
		colorPlane(st, value, set, words.SaturationBrightness)
		colorHueAlpha(st, value, set, words)
		colorFormatRow(st, value, words)
		ui.Row().Style(s.Width(s.Fill), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(2)) })).Children(func() {
			ui.DynamicOn(st.format.Get, func(format colorFormat) {
				labels := [3]string{"R", "G", "B"}
				switch format {
				case colorHSBA:
					labels = [3]string{"H", "S", "B"}
				case colorHSLA:
					labels = [3]string{"H", "S", "L"}
				}
				for i, label := range labels {
					colorField(st, value, i, label, set)
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(2)) })).Children(func() {
			colorField(st, value, 3, "#", set)
			colorField(st, value, 4, "A", set)
		})
	})
	dimmed(out.Element)
	return out
}

// colorPlane is the saturation/brightness plane. Its knob is a real child so
// that the part painted outside the plane takes the pointer too; the plane
// still owns the keyboard focus and the color coordinates.
func colorPlane(st *colorViewState, value *ui.Signal[s.Color], set func(s.Color, colorFormat), label string) {
	plane := ui.Box().Style(s.Width(s.Fill), s.Cursor(s.CursorCrosshair), themed(func(t *ui.Theme) s.Attr {
		return s.Of(s.Height(t.Space(40)), s.Radius(t.Radius))
	})).Focusable().FocusRing(false).Role(ui.RoleSlider).Label(label)
	held := ui.NewSignal(false)
	press := ui.AnimateTo(func() float32 {
		if held.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 150 * time.Millisecond})
	var knob ui.Element
	plane.Children(func() {
		knob = ui.Box().Style(s.Position(s.Absolute),
			s.Left(func() s.Length { return s.Percent(float32(st.hsv.Get().s * 100)) }),
			s.Top(func() s.Length { return s.Percent(float32((1 - st.hsv.Get().v) * 100)) }),
			themed(func(t *ui.Theme) s.Attr {
				d := t.Space(4.5)
				return s.Of(s.Width(d), s.Height(d), s.Margin(-d/2, 0, 0, -d/2))
			}))
	})
	move := func(sat, bright float64) {
		x := st.hsv.Peek()
		x.s, x.v = max(0, min(1, sat)), max(0, min(1, bright))
		if x != st.hsv.Peek() {
			st.hsv.Set(x)
			set(x.color(value.Peek().A), colorHSBA)
		}
	}
	// The plane takes the pointer wherever it is pressed, the knob included,
	// and keeps it until the release.
	track := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerRelease, ui.PointerCancel:
			held.Set(false)
			return
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			held.Set(true)
			plane.Focus()
		case ui.PointerMove:
			if ev.Button != 0 {
				return
			}
		default:
			return
		}
		x, y, _ := plane.WindowToLocal(ev.Window.X, ev.Window.Y)
		if r := plane.LayoutBounds(); r.W > 0 && r.H > 0 {
			move(float64(x/r.W), 1-float64(y/r.H))
		}
	}
	plane.OnPointer(track)
	knob.OnPointer(track)
	// A touchscreen sends a finger drag as raw touches beside the scrolling
	// it makes of it.
	var fingers fingerTrack
	fingers.attach(plane, fingerBoth, func() bool { return true }, func(_, _ float32) {
		if r := plane.LayoutBounds(); r.W > 0 && r.H > 0 {
			move(float64(fingers.x/r.W), 1-float64(fingers.y/r.H))
			plane.Focus()
		}
	})
	plane.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		x := st.hsv.Peek()
		switch ev.Key {
		case ui.KeyRight:
			move(x.s+.01, x.v)
		case ui.KeyLeft:
			move(x.s-.01, x.v)
		case ui.KeyUp:
			move(x.s, x.v+.01)
		case ui.KeyDown:
			move(x.s, x.v-.01)
		default:
			return false
		}
		return true
	})
	plane.Range(0, 100, func() float64 { return st.hsv.Get().s * 100 }).Step(1).Value(func() string {
		x := st.hsv.Get()
		return fmt.Sprintf("%.0f%% saturation, %.0f%% brightness", x.s*100, x.v*100)
	})
	plane.Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		x := st.hsv.Peek()
		hue := colorHSV{h: x.h, s: 1, v: 1}.color(255)
		p.FillGradient(r, ui.LinearGradient{From: s.RGB(255, 255, 255), To: hue, Angle: 90}, t.Radius)
		p.FillGradient(r, ui.LinearGradient{From: s.RGBA(0, 0, 0, 0), To: s.RGB(0, 0, 0), Angle: 180}, t.Radius)
		lift := press.Peek()
		diameter := t.Space(4.5) * (1 + .15*lift)
		cx := r.X + r.W*float32(x.s)
		cy := r.Y + r.H*float32(1-x.v)
		paintColorPlaneKnob(p, ui.Rect{X: cx - diameter/2, Y: cy - diameter/2, W: diameter, H: diameter}, lift)
		if plane.FocusVisible() {
			p.FocusRing(r, t.Radius)
		}
	})
	ui.Effect(func() {
		st.hsv.Get()
		press.Get()
		plane.Repaint()
	})
}

// colorHueAlpha makes the hue and opacity sliders, which follow the color and
// edit it.
func colorHueAlpha(st *colorViewState, value *ui.Signal[s.Color], set func(s.Color, colorFormat), words localization) {
	hue := ui.NewSignal(st.hsv.Peek().h)
	ui.Watch(func() float64 { return st.hsv.Get().h }, func(h, _ float64) { hue.Set(h) })
	hs := colorChannel(hue, 360, words.Hue, func(p *ui.Painter, r ui.Rect) {
		for i := 0; i < 6; i++ {
			a := colorHSV{h: float64(i) * 60, s: 1, v: 1}.color(255)
			b := colorHSV{h: float64(i+1) * 60, s: 1, v: 1}.color(255)
			p.FillGradient(ui.Rect{X: r.X + r.W*float32(i)/6, Y: r.Y, W: r.W/6 + .5, H: r.H}, ui.LinearGradient{From: a, To: b, Angle: 90}, 0)
		}
	})
	hs.OnChange(func() {
		x := st.hsv.Peek()
		x.h = hue.Peek()
		st.hsv.Set(x)
		set(x.color(value.Peek().A), colorHSBA)
	})

	alpha := ui.NewSignal(float64(value.Peek().A) / 255)
	ui.Watch(func() float64 { return float64(value.Get().A) / 255 }, func(a, _ float64) { alpha.Set(a) })
	as := colorChannel(alpha, 1, words.Opacity, func(p *ui.Painter, r ui.Rect) {
		c := value.Peek()
		paintColorChecks(p, r, p.Theme().Space(1.5))
		p.FillGradient(r, ui.LinearGradient{From: c.Alpha(0), To: c.Alpha(1), Angle: 90}, 0)
	})
	ui.Effect(func() {
		value.Get()
		as.Repaint()
	})
	as.OnChange(func() {
		next := value.Peek()
		next.A = uint8(math.Round(alpha.Peek() * 255))
		set(next, colorAlpha)
	})
}

func colorFormatRow(st *colorViewState, value *ui.Signal[s.Color], words localization) {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
		labels := [...]string{"RGBA", "HSBA", "HSLA"}
		format := Button("", ButtonGhost).Label(words.ColorFormat).Style(s.Padding(0))
		format.Menu(func(m *ui.Menu) {
			for i, label := range labels {
				m.Item(label).Checked(st.format.Peek() == colorFormat(i)).OnClick(func() {
					st.format.Set(colorFormat(i))
					st.sync(value.Peek())
				})
			}
		})
		format.Children(func() {
			ui.Text(func() string { return labels[st.format.Get()] }).Style(s.SingleLine(true))
			Icon(lucide.ChevronDown()).Style(colorIconSize(), s.TextColor(s.Palette.TextMuted))
		})
		ui.Box().Style(s.Grow(1))
		copy := Button("", ButtonGhost).Label(words.CopyColor).Style(themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Width(t.Space(6)), s.Height(t.Space(6)), s.Padding(t.Space(1.5)))
		}))
		copy.Children(func() {
			Icon(lucide.Copy()).Style(colorIconSize(), s.TextColor(s.Palette.TextMuted))
		})
		copy.Menu(func(m *ui.Menu) {
			for _, format := range []string{"RGBA", "HSBA", "HSLA", "HEX"} {
				m.Item(format).OnClick(func() {
					c.WriteClipboard(colorCopyText(value.Peek(), format))
				})
			}
		})
	})
}

func colorIconSize() s.Attr {
	return themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(3)), s.Height(t.Space(3))) })
}

func paintColorPlaneKnob(p *ui.Painter, k ui.Rect, held float32) {
	rad := k.H / 2
	if held > 0 {
		glass.Paint(p, k, rad, glass.Glass{Style: glass.Clear})
	}
	p.Border(k, s.RGBA(0, 0, 0, .4), 3-held, rad)
	p.Border(k, s.RGBA(255, 255, 255, 1-.15*held), 2-held, rad)
}

// colorChannel is a slider of value between 0 and hi, painted by paint on its
// track. Press and drag keep the pointer beyond its ends, and a hit area
// around the narrow thumb overhangs the track.
func colorChannel(value *ui.Signal[float64], hi float64, label string, paint func(*ui.Painter, ui.Rect)) ui.Element {
	held := ui.NewSignal(false)
	lens := ui.AnimateTo(func() float32 {
		if held.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 150 * time.Millisecond})
	thumb := func(t *ui.Theme) float32 { return t.Space(5) }
	var e ui.Element
	ui.Box().Style(s.Width(s.Fill), themed(func(t *ui.Theme) s.Attr { return s.Height(thumb(t)) })).Children(func() {
		// Keep a generous hit area around the narrow thumb while aligning the
		// visible track with the plane. SliderBase maps its padded content box.
		e = ui.SliderBase(value, 0, hi).Style(s.Position(s.Absolute), themed(func(t *ui.Theme) s.Attr {
			d := thumb(t)
			return s.Of(s.Left(-d/2), s.Right(-d/2), s.Height(d), s.Padding(0, d/2, 0, d/2))
		})).Label(label).FocusRing(false)
	})
	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			held.Set(ev.Button == 0)
		case ui.PointerRelease, ui.PointerCancel:
			held.Set(false)
		}
	})
	// A touchscreen sends a finger drag as raw touches beside the scrolling
	// it makes of it, where phones raise pointer drags.
	var fingers fingerTrack
	fingers.attach(e, fingerHorizontal, func() bool { return true }, func(_, _ float32) {
		d := thumb(ui.Current().Theme())
		span := e.LayoutBounds().W - d
		if span <= 0 {
			return
		}
		value.Set(float64(max(0, min(1, (fingers.x-d/2)/span))) * hi)
		e.SetChanged()
	})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		d := thumb(t)
		lift := lens.Peek()
		bar := ui.Rect{X: r.X + d/2, Y: r.Y + d*.2, W: max(0, r.W-d), H: d * .6}
		p.Clip(bar, bar.H/2, func() { paint(p, bar) })
		x, y := bar.X+bar.W*float32(value.Peek()/hi), r.Y+d/2
		grow := 1 + .35*lift
		w, h := t.Space(1.5)*grow, t.Space(4)*grow
		knob := ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h}
		paintSliderKnob(p, t, knob, lift, e.FocusVisible())
		if lift > 0 {
			rad := min(w, h) / 2
			p.Border(knob, s.RGBA(0, 0, 0, .4*lift), 2, rad)
			p.Border(knob, s.RGBA(255, 255, 255, .85*lift), 1, rad)
		}
	})
	ui.Effect(func() {
		value.Get()
		lens.Get()
		e.Repaint()
	})
	return e
}

// closeWhenDisabled closes a popup its trigger opened as the trigger, or an
// element it is inside, becomes disabled. Only painting can see that.
func closeWhenDisabled(trigger ui.Element, open *ui.Signal[bool]) {
	trigger.Draw(func(p *ui.Painter, _ ui.Rect) {
		if p.Disabled() && open.Peek() {
			open.Set(false)
		}
	})
}

func paintColorChecks(p *ui.Painter, r ui.Rect, size float32) {
	p.Fill(r, s.RGB(255, 255, 255), 0)
	for row, y := 0, r.Y; y < r.Y+r.H; row, y = row+1, y+size {
		for col, x := 0, r.X; x < r.X+r.W; col, x = col+1, x+size {
			if (row+col)%2 == 0 {
				p.Fill(ui.Rect{X: x, Y: y, W: min(size, r.X+r.W-x), H: min(size, r.Y+r.H-y)}, s.RGB(205, 205, 205), 0)
			}
		}
	}
}

// ColorPicker creates a rectangular color swatch opening ColorView in a
// dismissible Popover. Size, Border (stroke width/color), Radius and Padding can
// be customized on the returned Element. Use Label for its accessible name.
// Enter/Space activate; Escape/outside press dismiss. OnChange reports edits,
// not opening/closing. Disable a parent, not the returned element.
func ColorPicker(value *ui.Signal[s.Color]) *ColorControl {
	if value == nil {
		panic("components.ColorPicker: nil color")
	}
	out := &ColorControl{Element: ui.ButtonBase().Role(ui.RoleColorWell).Style(s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Width(t.Space(12)), s.Height(t.Space(8)), s.Padding(t.Space(1)), s.Radius(t.Radius/2))
		}))}
	open := ui.NewSignal(false)
	out.OnClick(func() { open.Set(!open.Peek()) })
	closeWhenDisabled(out.Element, open)
	out.Children(func() {
		swatch := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius / 2) }))
		swatch.Draw(func(p *ui.Painter, r ui.Rect) {
			paintColorChecks(p, r, p.Theme().Space(1.5))
			p.Fill(r, value.Peek(), 0)
		})
		ui.Effect(func() {
			value.Get()
			swatch.Repaint()
		})
	})
	Popover(out.Element, open, func(panel ui.Element) {
		panel.Style(s.MaxWidth(s.Percent(100)), themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(3)) }))
		ColorView(value).OnChange(out.changed)
	})
	out.Value(func() string { return "#" + colorHex(value.Get()) })
	out.Description(func() string {
		c := value.Get()
		return fmt.Sprintf("#%s, %.0f%% opacity", colorHex(c), float64(c.A)*100/255)
	})
	dimmed(out.Element)
	return out
}
