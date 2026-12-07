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

// MeterState retains whether a meter's panel is open.
type MeterState struct{ Open bool }

// ContextMeter is a small ring gauge, suited to the composer's Trailing slot,
// that opens a panel with the value and a bar. It fills with the accent,
// warns from 80% and alerts from 95%. The application measures usage.
func ContextMeter(state *MeterState, options ContextMeterOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	fill := meterColor(t, options.Fraction)
	b := ui.ButtonBase().Label(options.Label).Style(s.Height(max(float32(20), components.TouchMin())), s.MinWidth(max(float32(23), components.TouchMin())), s.Padding(0, 5), s.Radius(5), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Transparent))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if state.Open {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(overlayStrong(t))
	} else if b.Hovered() || b.Focused() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(overlay(t))
	}
	b.Children(func() { gauge(options.Fraction, fill) })
	if options.Tooltip != "" {
		components.Tooltip(b, options.Tooltip)
	}
	// TODO(mygo 1.0): this handler changes state.Open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		state.Open = !state.Open
	})
	components.Popover(b, &state.Open, func(panel ui.Element) {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		panel.Label(options.Title).Width(320).Padding(14).Gap(7).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
				components.Text(options.Title).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12.5)
				components.Text(options.Value).Shrink(0).FontSize(12.5).TextColor(tertiary(t))
			})
			bar(options.Fraction, fill).Style(s.Width(s.Fill), s.Height(6))
		})
	})
	return b
}

// bar is a track filled to fraction; negative draws only the track. Size it
// with the returned element.
func bar(fraction float64, fill s.Color) ui.Element {
	value := max(fraction, 0)
	return ui.Box().Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, p.Theme().Border, r.H/2)
		if w := r.W * float32(min(value, 1)); w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(w, r.H), H: r.H}, fill, r.H/2)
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
func gauge(fraction float64, fill s.Color) {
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
		p.StrokePath(&arc, stroke, fill)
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
