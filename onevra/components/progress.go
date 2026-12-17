package components

import (
	"math"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Progress creates a horizontal progress bar. Values in [0, 1] show completion;
// negative values show indeterminate activity. Values above 1 clamp to 1 and
// NaN is treated as 0. Name the indicator with Label for accessibility.
// The default height is theme-scaled; callers control width with layout methods.
func Progress(value float64) ui.Element {
	return ui.ProgressBar(progressValue(value)).Style(
		s.Width(s.Fill), s.Background(s.Palette.Border), s.TextColor(s.Palette.Accent),
		themed(func(t *ui.Theme) s.Attr { return s.Of(s.Height(t.Space(1.5)), s.Radius(t.Space(.75))) }))
}

// ProgressThreshold switches a bar's fill to Tone once its value reaches At.
type ProgressThreshold struct {
	// At is the value, in [0, 1], from which Tone applies.
	At   float64
	Tone BadgeTone
}

// ProgressOptions sets a progress bar's size and fill color.
type ProgressOptions struct {
	// Height of the bar in pixels. Zero is the theme-scaled default.
	Height float32
	// Tone is the fill color. The zero value, BadgeNeutral, is the accent.
	Tone BadgeTone
	// Thresholds replace Tone with the tone of the highest At the value has
	// reached, so a meter can pass from muted to warning to danger. Here
	// BadgeNeutral is the muted text color. The fill color animates between
	// tones. Indeterminate bars keep Tone.
	Thresholds []ProgressThreshold
}

// ProgressWith creates a Progress bar whose value may be a number, a function
// or a signal, and whose height and fill follow options.
func ProgressWith[V ui.FloatValue](value V, options ProgressOptions) ui.Element {
	read := floatReader(value)
	fill := ui.AnimateColorTo(func() s.Color {
		t := ui.Current().Theme()
		tone := options.Tone
		best, v := -1.0, progressValue(read())
		for _, th := range options.Thresholds {
			if v >= th.At && th.At > best {
				tone, best = th.Tone, th.At
			}
		}
		if tone == BadgeNeutral && best < 0 {
			return t.Resolve(t.Accent)
		}
		return t.Resolve(progressToneColor(t, tone))
	}, ui.Snappy)
	e := ui.ProgressBar(read).Style(s.Width(s.Fill), s.Background(s.Palette.Border), s.TextColor(fill.Get))
	if options.Height > 0 {
		return e.Style(s.Height(options.Height), s.Radius(options.Height/2))
	}
	return e.Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Height(t.Space(1.5)), s.Radius(t.Space(.75))) }))
}

// progressToneColor returns the solid color of a tone.
func progressToneColor(t *ui.Theme, tone BadgeTone) s.Color {
	switch tone {
	case BadgeAccent:
		return t.Accent
	case BadgeSuccess:
		return t.Success
	case BadgeWarning:
		return t.Warning
	case BadgeDanger:
		return t.Danger
	}
	return t.TextMuted
}

// floatReader returns a function reading a numeric value, as the bindings of
// ui do. Async values are not supported.
func floatReader[V ui.FloatValue](value V) func() float64 {
	switch x := any(value).(type) {
	case float32:
		return func() float64 { return float64(x) }
	case float64:
		return func() float64 { return x }
	case int:
		return func() float64 { return float64(x) }
	case func() float64:
		return x
	case *ui.Signal[float64]:
		return x.Get
	case *ui.Memo[float64]:
		return x.Get
	}
	panic("components.ProgressWith: unsupported value type")
}

// ProgressRing creates a circular progress indicator with the same value
// semantics as Progress. Completion starts at twelve o'clock and runs clockwise.
// Its default diameter is theme-scaled. A custom non-square layout keeps the
// ring circular and centered. Reduced Motion leaves indeterminate activity static.
func ProgressRing(value float64) ui.Element {
	value = progressValue(value)
	e := ui.Box().Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(8)), s.Height(t.Space(8))) })).Role(ui.RoleProgress).Range(0, 1, value)
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		d := min(r.W, r.H)
		if d <= 0 {
			return
		}
		width := min(t.Space(0.75), d/4)
		radius := (d - width) / 2
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		var track ui.Path
		track.Circle(cx, cy, radius)
		p.StrokePath(&track, width, s.Palette.Border)
		start, sweep := -math.Pi/2, value*2*math.Pi
		if value < 0 {
			start += progressPhase(p) * 2 * math.Pi
			sweep = math.Pi / 2
		}
		if sweep <= 0 {
			return
		}
		var fill ui.Path
		if value == 1 {
			fill.Circle(cx, cy, radius)
		} else {
			progressArc(&fill, cx, cy, radius, start, sweep)
		}
		p.StrokePath(&fill, width, s.Palette.Accent)
	})
	return e
}

func progressValue(value float64) float64 {
	if math.IsNaN(value) {
		return 0
	}
	if value < 0 {
		return -1
	}
	return min(value, 1)
}

func progressPhase(p *ui.Painter) float64 {
	if p.ReduceMotion() {
		return 0.25
	}
	p.AnimationFrame()
	return float64(p.Now().UnixMilli()%1400) / 1400
}

// Approximate each quarter-turn with a cubic Bezier using MyGo's path primitive.
func progressArc(path *ui.Path, cx, cy, radius float32, start, sweep float64) {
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
