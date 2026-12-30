// Package timechart draws continuous time-series charts in native UI: a
// time or numeric x-axis with clock-aligned ticks, zoom at the cursor, drag
// pan, double-click reset, line, step and min/max band series, event markers
// and a hover crosshair with a readout.
//
// Charts that share a Range zoom, pan and show the crosshair together, so
// stacked rows stay aligned. Series draw whatever a Provider returns for the
// visible window and plot width, fetched off the UI thread while the last
// result stays on screen. Decimate is a provider for in-memory samples.
//
//	rng := timechart.NewRange(start, end)
//	chart := &timechart.Chart{Range: rng, Label: "Heart rate", Series: []timechart.Series{{
//		ID: "hr", Label: "Heart rate", Provider: func(_ context.Context, from, to float64, w int) (timechart.Points, error) {
//			return timechart.Decimate(xs, ys, from, to, w), nil
//		},
//	}}}
//	chart.Build() // once, in the view
package timechart

import (
	"math"
	"sort"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	"github.com/auron-labs/mygo/ui/chart"
)

// Kind is how a series is drawn.
type Kind int

const (
	// Line joins the points with straight lines.
	Line Kind = iota
	// Step holds each value until the next point.
	Step
	// Band fills between the lowest and highest point of each pixel column.
	Band
)

// Series is one drawn channel. ID must be unique in its chart and stable.
// A zero Color takes a theme color by series order.
type Series struct {
	ID, Label string
	Kind      Kind
	Color     style.Color
	Provider  Provider
}

// Event marks a moment, or the interval Start to End when End is greater.
// Intervals are shaded; both get a flag with Label. A zero Color uses the
// theme's danger color.
type Event struct {
	Start, End float64
	Label      string
	Color      style.Color
}

// Chart is one plot row. Keep it with its view: it holds the fetched points.
// Fill the exported fields before Build.
type Chart struct {
	// Range is the x-interval shared with the charts it is linked to.
	Range *Range
	// Label names the chart for assistive technology.
	Label  string
	Series []Series
	Events []Event
	// Height of the chart in DIPs including its axis; 0 is 160.
	Height float32
	// Numeric shows plain numbers on the x-axis instead of clock times for
	// x in Unix seconds.
	Numeric bool
	// Location is where clock times are read; nil is time.Local.
	Location *time.Location
	// HideXAxis leaves out the x labels, for all but the last of a stack.
	HideXAxis bool
	// YMin and YMax fix the y-axis; the axis fits the visible data when
	// YMax is not above YMin.
	YMin, YMax float64
	// FormatY labels y values on the axis and in the readout.
	FormatY func(float64) string

	fetchers map[string]*fetcher
	scratch  map[string]*drawing
	// width is the plot's, in DIPs, as last drawn.
	width    *ui.Signal[float32]
	lastY    chart.Linear
	hasLastY bool
	drag     struct {
		active bool
		x      float32
		lo, hi float64
	}
}

// drawing holds the buffers one series reuses every frame.
type drawing struct {
	xs, ys, lo, hi []float32
	pts            [][2]float32
}

type frame struct {
	series Series
	color  style.Color
	points Points
}

// model is what the chart shows for the visible window and the points
// fetched for it.
type model struct {
	lo, hi         float64
	frames         []frame
	y              chart.Linear
	xticks, yticks []chart.Tick
}

const (
	defaultHeight = 160
	defaultWidth  = 640
	axisWidth     = 52 // DIPs, equal in every row so stacked plots line up
	wheelZoom     = .004
	keyPan        = .1
	keyZoom       = .8
)

// Build lays out the chart: call it once, while building the view. What it
// shows follows the Range, the points as they arrive and the plot's width.
func (ch *Chart) Build() ui.Element {
	c := ui.Current()
	t := c.Theme()
	ch.fetchers, ch.scratch = map[string]*fetcher{}, map[string]*drawing{}
	ch.width = ui.NewSignal(float32(defaultWidth))
	arrived := ui.NewSignal(0)
	notify := func() { c.Post(func() { arrived.Update(func(n int) int { return n + 1 }) }) }
	visible := ui.NewMemo(func() [2]float64 {
		lo, hi := ch.Range.Visible()
		return [2]float64{lo, hi}
	})
	// A new model every time: the points it holds change without the window.
	shown := ui.NewMemoFunc(func() *model {
		window := visible.Get()
		arrived.Get()
		return ch.model(t, window[0], window[1], ch.width.Get(), notify)
	}, func(_, _ *model) bool { return false })

	label := func(side chart.Side, tick chart.Tick) {
		text := ui.Text(tick.Label).Style(style.NoWrap(true), style.FontSize(t.FontSize-2), style.TextColor(style.Palette.TextMuted))
		if side == chart.Left {
			text.Style(style.Width(axisWidth), style.TextAlign(style.End))
		}
	}
	axes := chart.Axes{Gap: 6, Label: label, Ticks: func(side chart.Side) []chart.Tick {
		switch {
		case side == chart.Left:
			return shown.Get().yticks
		case side == chart.Bottom && !ch.HideXAxis:
			return shown.Get().xticks
		}
		return nil
	}}
	height := ch.Height
	if height <= 0 {
		height = defaultHeight
	}
	return chart.Plot(axes, func(area ui.Element) {
		area.Style(style.Overflow(style.Clip), style.Cursor(style.CursorCrosshair)).
			Label(ch.Label).Focusable().
			Value(func() string {
				window := visible.Get()
				return ch.describeRange(window[0], window[1])
			})
		ch.handleInput(area)
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W != ch.width.Peek() {
				c.Post(func() { ch.width.Set(r.W) })
			}
			m := shown.Peek()
			for _, tick := range m.yticks {
				p.Line(r.X, chart.Y(r, tick.At), r.X+r.W, chart.Y(r, tick.At), 1, style.Palette.Border.Alpha(.45))
			}
			for _, tick := range m.xticks {
				p.Line(chart.X(r, tick.At), r.Y, chart.X(r, tick.At), r.Y+r.H, 1, style.Palette.Border.Alpha(.25))
			}
			for _, f := range m.frames {
				ch.drawSeries(p, r, f, m.y, m.lo, m.hi)
			}
		})
		ui.Effect(func() {
			shown.Get()
			area.Repaint()
		})
		ui.Dynamic(func() {
			window := visible.Get()
			ch.events(t, window[0], window[1], ch.width.Peek())
		})
		ui.Dynamic(func() { ch.crosshair(t, shown, ch.width.Peek()) })
	}).Style(style.Height(height), style.Padding(4, 16, 0, 0), style.Width(style.Fill))
}

// Loaded reports whether every series has fetched the points for the
// visible window, as after a pan or zoom settles.
func (ch *Chart) Loaded() bool {
	lo, hi := ch.Range.now()
	for _, s := range ch.Series {
		if f := ch.fetchers[s.ID]; f == nil || !f.ready(lo, hi) {
			return false
		}
	}
	return true
}

// Close stops fetching; call it when the chart is discarded.
func (ch *Chart) Close() {
	for _, f := range ch.fetchers {
		f.close()
	}
}

func (ch *Chart) location() *time.Location {
	if ch.Location != nil {
		return ch.Location
	}
	return time.Local
}

// model fetches what the window lo to hi lacks and returns what to show of it.
func (ch *Chart) model(t *ui.Theme, lo, hi float64, width float32, notify func()) *model {
	m := &model{lo: lo, hi: hi, frames: make([]frame, len(ch.Series))}
	pixels := int(math.Ceil(float64(width)))
	palette := [...]style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.Danger}
	for i, s := range ch.Series {
		f := ch.fetchers[s.ID]
		if f == nil {
			f = &fetcher{}
			ch.fetchers[s.ID] = f
		}
		color := s.Color
		if color == (style.Color{}) {
			color = palette[i%len(palette)]
		}
		m.frames[i] = frame{s, color, f.points(s.Provider, notify, lo, hi, pixels)}
	}
	y := ch.yScale(m.frames, lo, hi)
	y.Format = ch.FormatY
	m.y = y
	m.yticks = y.Ticks(4)
	if ch.Numeric {
		m.xticks = numericTicks(lo, hi, maxTicks(width))
	} else {
		m.xticks = timeTicks(lo, hi, ch.location(), maxTicks(width))
	}
	return m
}

// yScale fits the axis to the points in view, keeping the last fit while
// none have arrived.
func (ch *Chart) yScale(frames []frame, lo, hi float64) chart.Linear {
	if ch.YMax > ch.YMin {
		return chart.NewLinear(ch.YMin, ch.YMax)
	}
	vlo, vhi := math.Inf(1), math.Inf(-1)
	for _, f := range frames {
		from, to := visible(f.points.X, lo, hi)
		for _, v := range f.points.Y[from:to] {
			vlo, vhi = min(vlo, v), max(vhi, v)
		}
	}
	if vlo > vhi {
		if !ch.hasLastY {
			return chart.NewLinear(0, 1)
		}
		return ch.lastY
	}
	if vlo == vhi {
		vlo, vhi = vlo-1, vhi+1
	}
	pad := (vhi - vlo) * .08
	ch.lastY, ch.hasLastY = chart.NewLinear(vlo-pad, vhi+pad).Nice(4), true
	return ch.lastY
}

// visible returns the index range of xs in lo to hi.
func visible(xs []float64, lo, hi float64) (from, to int) {
	from, to = sort.SearchFloat64s(xs, lo), sort.SearchFloat64s(xs, math.Nextafter(hi, math.Inf(1)))
	return from, max(from, to)
}

func (ch *Chart) describeRange(lo, hi float64) string {
	if ch.Numeric {
		return formatNumber(lo) + " to " + formatNumber(hi)
	}
	return formatTime(lo, ch.location()) + " to " + formatTime(hi, ch.location())
}

func formatNumber(v float64) string { return strconv.FormatFloat(v, 'g', 6, 64) }

func (ch *Chart) drawSeries(p *ui.Painter, r ui.Rect, f frame, y chart.Linear, lo, hi float64) {
	d := ch.scratch[f.series.ID]
	if d == nil {
		d = &drawing{}
		ch.scratch[f.series.ID] = d
	}
	// Only the points in view, and the neighbour either side so lines run
	// off the plot, are worth stroking.
	from, to := visible(f.points.X, lo, hi)
	from, to = max(0, from-1), min(len(f.points.X), to+1)
	span := hi - lo
	d.xs, d.ys = d.xs[:0], d.ys[:0]
	for i := from; i < to; i++ {
		d.xs = append(d.xs, float32((f.points.X[i]-lo)/span))
		d.ys = append(d.ys, y.At(f.points.Y[i]))
	}
	switch f.series.Kind {
	case Line:
		p.StrokePolyline(d.polyline(r, d.xs, d.ys, false), 1.5, f.color)
	case Step:
		p.StrokePolyline(d.polyline(r, d.xs, d.ys, true), 1.5, f.color)
	case Band:
		d.envelope(r.W)
		p.FillPath(chart.Area(r, d.xs, d.lo, d.hi, chart.CurveLinear), f.color.Alpha(.28))
		p.StrokePolyline(d.polyline(r, d.xs, d.hi, false), 1, f.color.Alpha(.7))
		p.StrokePolyline(d.polyline(r, d.xs, d.lo, false), 1, f.color.Alpha(.7))
	}
}

// polyline places points at fractions xs and ys of r, joined by steps that
// hold each value until the next point when step is set.
func (d *drawing) polyline(r ui.Rect, xs, ys []float32, step bool) [][2]float32 {
	d.pts = d.pts[:0]
	for i := range xs {
		if step && i > 0 {
			d.pts = append(d.pts, [2]float32{chart.X(r, xs[i]), chart.Y(r, ys[i-1])})
		}
		d.pts = append(d.pts, [2]float32{chart.X(r, xs[i]), chart.Y(r, ys[i])})
	}
	return d.pts
}

// envelope reduces d.xs and d.ys, fractions of a plot width DIPs wide, to the
// lowest and highest of each pixel column, leaving them in d.xs, d.lo and d.hi.
func (d *drawing) envelope(width float32) {
	d.lo, d.hi = d.lo[:0], d.hi[:0]
	n := 0
	column := math.MinInt
	for i, x := range d.xs {
		c := int(math.Floor(float64(x * width)))
		if c != column || n == 0 {
			column = c
			d.xs[n] = x
			d.lo = append(d.lo, d.ys[i])
			d.hi = append(d.hi, d.ys[i])
			n++
			continue
		}
		d.lo[n-1] = min(d.lo[n-1], d.ys[i])
		d.hi[n-1] = max(d.hi[n-1], d.ys[i])
	}
	d.xs = d.xs[:n]
}

// events adds shaded intervals, marker lines and flags for the events in view.
func (ch *Chart) events(t *ui.Theme, lo, hi float64, width float32) {
	span := hi - lo
	flagEnd := float32(-1) // right edge of the last flag, as a fraction of the plot
	for _, e := range ch.Events {
		if max(e.End, e.Start) < lo || e.Start > hi {
			continue
		}
		color := e.Color
		if color == (style.Color{}) {
			color = style.Palette.Danger
		}
		start := float32((e.Start - lo) / span)
		if e.End > e.Start {
			end := float32((e.End - lo) / span)
			chart.Rect(chart.Span{Lo: max(0, start), Hi: min(1, end)}, chart.Span{Lo: 0, Hi: 1}).
				Style(style.Background(color.Alpha(.12))).PassThrough(true)
		}
		if start >= 0 {
			chart.RuleX(start, 1).Style(style.Background(color.Alpha(.7))).PassThrough(true)
		}
		at := max(0, start)
		flagWidth := (float32(utf8.RuneCountInString(e.Label))*(t.FontSize-2)*.6 + 12) / width
		if e.Label == "" || at < flagEnd {
			continue
		}
		flagEnd = at + flagWidth
		chart.Anchor(at, 1, style.Start, style.Start, func() {
			ui.Row().Style(style.Padding(1, 4), style.Radius(2), style.Background(style.Palette.Background.Alpha(.9)), style.BorderWidth(1), style.BorderColor(color.Alpha(.7))).PassThrough(true).
				Children(func() {
					ui.Text(e.Label).Style(style.NoWrap(true), style.FontSize(t.FontSize-2), style.TextColor(style.Palette.Text))
				})
		}).PassThrough(true)
	}
}

// crosshair shows the shared hover position and what each series reads there.
func (ch *Chart) crosshair(t *ui.Theme, shown *ui.Memo[*model], width float32) {
	x, ok := ch.Range.Crosshair()
	m := shown.Get()
	if !ok || x < m.lo || x > m.hi {
		return
	}
	lo, hi := m.lo, m.hi
	at := float32((x - lo) / (hi - lo))
	chart.RuleX(at, 1).Style(style.Background(style.Palette.TextMuted.Alpha(.55))).PassThrough(true)
	tolerance := (hi - lo) / float64(width)
	horizontal := style.Start
	if at > .5 {
		horizontal = style.End
	}
	chart.Anchor(at, 1, horizontal, style.Start, func() {
		ui.Column().Style(style.Margin(8), style.Padding(t.Space(1.5), t.Space(2)), style.Gap(t.Space(.5)), style.Radius(t.Radius), style.Background(style.Palette.Background.Alpha(.94)), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.TextColor(style.Palette.Text), style.FontSize(t.FontSize-1)).
			PassThrough(true).Children(func() {
			ui.Text(ch.formatX(x)).Style(style.FontWeight(style.Bold), style.NoWrap(true))
			for _, f := range m.frames {
				vlo, vhi, ok := readAt(f.series.Kind, f.points, x, tolerance)
				if !ok {
					continue
				}
				value := ch.formatY(vlo)
				if f.series.Kind == Band {
					value += " – " + ch.formatY(vhi)
				}
				ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1.5))).Children(func() {
					ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(f.color))
					ui.Text(f.series.Label).Style(style.NoWrap(true), style.TextColor(style.Palette.TextMuted))
					ui.Box().Style(style.Grow(1), style.MinWidth(t.Space(2)))
					ui.Text(value).Style(style.FontWeight(style.Bold), style.NoWrap(true))
				})
			}
		})
	}).PassThrough(true)
}

func (ch *Chart) formatX(x float64) string {
	if ch.Numeric {
		return formatNumber(x)
	}
	return formatTime(x, ch.location())
}

func (ch *Chart) formatY(v float64) string {
	if ch.FormatY != nil {
		return ch.FormatY(v)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// handleInput zooms with the wheel and pinch, pans by dragging, resets on
// double click, and moves the crosshair with the pointer.
func (ch *Chart) handleInput(area ui.Element) {
	// at is the x under the pointer, x DIPs into the plot.
	at := func(x float32) float64 {
		lo, hi := ch.Range.now()
		return lo + float64(x)/float64(ch.width.Peek())*(hi-lo)
	}
	r := ch.Range
	area.OnScroll(func(ev ui.ScrollEvent) bool {
		lo, hi := r.now()
		if math.Abs(float64(ev.DX)) > math.Abs(float64(ev.DY)) {
			r.Pan(float64(ev.DX) / float64(ch.width.Peek()) * (hi - lo))
		} else {
			r.ZoomAt(at(ev.X), math.Exp(float64(ev.DY)*wheelZoom))
		}
		return true
	})
	area.OnPinch(func(p ui.Pinch) {
		if p.Scale > 0 {
			r.ZoomAt(at(p.X), 1/float64(p.Scale))
		}
	})
	area.DragAxis(style.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			if ev.Clicks >= 2 {
				r.Reset()
				ch.drag.active = false
				return
			}
			lo, hi := r.now()
			ch.drag.active, ch.drag.x, ch.drag.lo, ch.drag.hi = true, ev.X, lo, hi
		case ui.PointerMove:
			if !ch.drag.active {
				return
			}
			shift := float64(ev.X-ch.drag.x) / float64(ch.width.Peek()) * (ch.drag.hi - ch.drag.lo)
			r.Set(ch.drag.lo-shift, ch.drag.hi-shift)
			ch.pointAt(ev.X)
		case ui.PointerRelease, ui.PointerCancel:
			ch.drag.active = false
			if b := area.Bounds(); ev.X < 0 || ev.X > b.W || ev.Y < 0 || ev.Y > b.H {
				ch.clearCrosshair()
			}
		}
	})
	area.OnPointerMove(func(x, _ float32) { ch.pointAt(x) })
	area.OnHover(func(in bool) {
		if !in && !ch.drag.active {
			ch.clearCrosshair()
		}
	})
	area.OnKey(func(k ui.KeyEvent) bool { return ch.handleKey(k.Key, k.Mods) })
}

// pointAt shows the shared crosshair under the pointer, x DIPs into the plot.
func (ch *Chart) pointAt(x float32) {
	width := ch.width.Peek()
	if x < 0 || x > width {
		return
	}
	lo, hi := ch.Range.now()
	ch.Range.cross.Set(crosshair{lo + float64(x)/float64(width)*(hi-lo), true})
	ch.Range.crossOwner = ch
}

// clearCrosshair removes the crosshair unless another chart owns it.
func (ch *Chart) clearCrosshair() {
	if ch.Range.crossOwner == ch {
		ch.Range.ClearCrosshair()
	}
}

func (ch *Chart) handleKey(key ui.Key, mods ui.Modifiers) bool {
	if mods != 0 {
		return false
	}
	lo, hi := ch.Range.now()
	switch key { //nolint:exhaustive // other keys are left alone
	case ui.KeyLeft:
		ch.Range.Pan(-(hi - lo) * keyPan)
	case ui.KeyRight:
		ch.Range.Pan((hi - lo) * keyPan)
	case ui.KeyEqual:
		ch.Range.ZoomAt((lo+hi)/2, keyZoom)
	case ui.KeyMinus:
		ch.Range.ZoomAt((lo+hi)/2, 1/keyZoom)
	case ui.KeyHome:
		ch.Range.Reset()
	default:
		return false
	}
	return true
}
