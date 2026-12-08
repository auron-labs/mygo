package chat

import (
	"math"

	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ContextMeterOptions describes context-window occupancy. Fraction is 0..1,
// or negative when nothing is measured. Label is the trigger's accessible
// name and Tooltip its hover text; Title and Value head the panel, such as
// "Context window" and "61k / 272k (22%)".
type ContextMeterOptions struct {
	Label, Tooltip, Title, Value string
	Fraction                     float64
}

// MeterState retains whether a meter's panel is open. Its zero value is
// closed; the signal is made when the meter is first built.
type MeterState struct{ Open *ui.Signal[bool] }

func (m *MeterState) init() {
	if m.Open == nil {
		m.Open = ui.NewSignal(false)
	}
}

// ContextMeter is a small ring gauge, suited to the composer's Trailing slot,
// that opens a panel with the value and a bar. It fills with the accent,
// warns from 80% and alerts from 95%. The application measures usage.
func ContextMeter(state *MeterState, options ContextMeterOptions) ui.Element {
	state.init()
	b := ui.ButtonBase().Label(options.Label).Style(s.Padding(0, 5), s.Radius(5), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.Hover(s.Background(overlayTone)), s.Focused(s.Background(overlayTone)), openFace(state.Open.Get),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Height(max(float32(20), components.TouchMin())), s.MinWidth(max(float32(23), components.TouchMin())))
		}))
	b.Children(func() { gauge(options.Fraction) })
	if options.Tooltip != "" {
		components.Tooltip(b, options.Tooltip)
	}
	b.OnClick(func() { state.Open.Update(func(open bool) bool { return !open }) })
	components.Popover(b, state.Open, func(panel ui.Element) {
		panel.Label(options.Title).Style(s.Width(320), s.Padding(14), s.Gap(7)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
				components.Text(options.Title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(12.5))
				components.Text(options.Value).Style(s.Shrink(0), s.FontSize(12.5), colored(tertiary))
			})
			bar(options.Fraction, func(t *ui.Theme) s.Color { return meterColor(t, options.Fraction) }).Style(s.Width(s.Fill), s.Height(6))
		})
	})
	return b
}

// bar is a track filled to fraction; negative draws only the track. Size it
// with the returned element.
func bar(fraction float64, fill func(*ui.Theme) s.Color) ui.Element {
	value := max(fraction, 0)
	return ui.Box().Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, p.Theme().Border, r.H/2)
		if w := r.W * float32(min(value, 1)); w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(w, r.H), H: r.H}, fill(p.Theme()), r.H/2)
		}
	})
}

func meterColor(t *ui.Theme, fraction float64) s.Color {
	switch {
	case fraction >= .95:
		return t.Danger
	case fraction >= .8:
		return t.Warning
	}
	return t.Accent
}

// gauge draws a ring on the theme border; a fraction at or below zero draws
// only the track.
func gauge(fraction float64) {
	ui.Box().Style(s.Width(13), s.Height(13), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		const stroke = 2.5
		radius := (r.W - stroke) / 2
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		var ring ui.Path
		ring.Circle(cx, cy, radius)
		p.StrokePath(&ring, stroke, p.Theme().Border)
		if fraction <= 0 {
			return
		}
		var arc ui.Path
		if fraction >= 1 {
			arc.Circle(cx, cy, radius)
		} else {
			arcPath(&arc, cx, cy, radius, fraction)
		}
		p.StrokePath(&arc, stroke, meterColor(p.Theme(), fraction))
	})
}

// arcPath draws a clockwise arc from 12 o'clock with cubic segments.
func arcPath(path *ui.Path, cx, cy, radius float32, fraction float64) {
	start, sweep := -math.Pi/2, fraction*2*math.Pi
	point := func(a float64) (float32, float32) {
		return cx + radius*float32(math.Cos(a)), cy + radius*float32(math.Sin(a))
	}
	x, y := point(start)
	path.MoveTo(x, y)
	steps := int(math.Ceil(sweep / (math.Pi / 2)))
	delta := sweep / float64(steps)
	k := float32(4.0/3*math.Tan(delta/4)) * radius
	for i := range steps {
		a, b := start+float64(i)*delta, start+float64(i+1)*delta
		x0, y0 := point(a)
		x1, y1 := point(b)
		path.CubeTo(x0-k*float32(math.Sin(a)), y0+k*float32(math.Cos(a)), x1+k*float32(math.Sin(b)), y1-k*float32(math.Cos(b)), x1, y1)
	}
}
