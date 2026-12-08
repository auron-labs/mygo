package chart

import (
	"math"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	base "github.com/auron-labs/mygo/ui/chart"
)

type kind uint8

const (
	bars kind = iota
	lines
	areas
	stacks
	donuts
)

type prepared struct {
	series []int
	values [][]float64
	stack  [][]base.Segment
	edges  []base.Segment
	y      base.Linear
	valid  bool
}

func prepare(data Data, hidden map[string]bool, kind kind) prepared {
	p := prepared{}
	lo, hi := 0.0, 0.0
	for j, series := range data.Series {
		if hidden[series.ID] {
			continue
		}
		values := make([]float64, len(data.Labels))
		for i := range values {
			v, ok := valueAt(series, i)
			if !ok {
				values[i] = math.NaN()
				continue
			}
			values[i], p.valid = v, true
			lo, hi = min(lo, v), max(hi, v)
		}
		p.series, p.values = append(p.series, j), append(p.values, values)
	}
	if kind == stacks {
		p.restack()
		for _, edge := range p.edges {
			lo, hi = min(lo, edge.Lo), max(hi, edge.Hi)
		}
	}
	if lo == hi {
		hi = lo + 1
	}
	p.y = base.NewLinear(lo, hi).Nice(4)
	// Extremely large finite domains can overflow the upstream tick arithmetic.
	if !finite(p.y.Lo) || !finite(p.y.Hi) || !finite(p.y.Hi-p.y.Lo) {
		p.valid = false
	}
	return p
}

func (p *prepared) restack() {
	p.stack = base.Stack(p.values, base.StackStandard)
	if len(p.values) == 0 {
		p.edges = nil
		return
	}
	p.edges = make([]base.Segment, len(p.values[0]))
	for _, series := range p.stack {
		for i, segment := range series {
			if !finite(segment.Lo) || !finite(segment.Hi) {
				p.valid = false // Overflow cannot produce a meaningful scale.
				return
			}
			p.edges[i].Lo = min(p.edges[i].Lo, segment.Lo)
			p.edges[i].Hi = max(p.edges[i].Hi, segment.Hi)
		}
	}
}

// cartesianModel is the data of a Cartesian chart and what it makes of it.
type cartesianModel struct {
	data Data
	p    prepared
}

// selection describes the category i for a tooltip and assistive technology.
func (m cartesianModel) selection(t *ui.Theme, i int) Selection {
	sel := Selection{Index: i}
	if i < 0 || i >= len(m.data.Labels) {
		return Selection{Index: -1}
	}
	sel.Label = m.data.Labels[i]
	for _, j := range m.p.series {
		series := m.data.Series[j]
		if v, ok := valueAt(series, i); ok {
			sel.Values = append(sel.Values, Value{series.ID, series.Label, v, colorIn(t, j, series.Color)})
		}
	}
	return sel
}

// geometry is where the categories are along a plot.
type geometry struct {
	band base.Band
	xs   []float32
}

func newGeometry(labels []string) geometry {
	band := base.NewBand(labels...).Padding(.3, .3)
	xs := make([]float32, len(labels))
	for i := range xs {
		xs[i] = band.At(i)
	}
	return geometry{band, xs}
}

func cartesian(state *State, read func() Data, opts Options, kind kind) ui.Element {
	e, state := frame(state)
	target := ui.NewMemoFunc(func() cartesianModel {
		data := read()
		return cartesianModel{data, prepare(data, state.Hidden.Get(), kind)}
	}, nil)
	valid := ui.NewMemo(func() bool { return target.Get().p.valid })
	// The chart shows its data as a motion moves it toward the target.
	var model cartesianModel
	m := newMotion()
	animation, animate := dataAnimation(opts)
	ui.WatchFunc(target.Get, func(t, _ cartesianModel) {
		model = t
		keys, values := t.p.vector(t.data)
		m.retarget(keys, values, animation, animate)
		if i := state.Index.Peek(); i < -1 || i >= len(t.data.Labels) || !t.p.valid {
			state.Index.Set(-1)
		}
	}, nil)
	shown := ui.NewMemoFunc(func() cartesianModel {
		values := m.values()
		return cartesianModel{model.data, model.p.with(kind, len(model.data.Labels), values)}
	}, nil)
	return e.Children(func() {
		ui.Show(valid, func() { plot(state, opts, kind, target, shown) }, func() { empty(opts) })
		if !opts.HideLegend {
			seriesLegend(state, read)
		}
	})
}

func plot(state *State, opts Options, kind kind, target, shown *ui.Memo[cartesianModel]) {
	ctx := ui.Current()
	geo := ui.NewMemoFunc(func() geometry { return newGeometry(target.Get().data.Labels) }, nil)
	holder := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(plotHeight(opts)), s.Padding(8, 8, 0, 0))
	width := holder.Size()
	axisSize := fontSize(-2)
	// Every category stays selectable when tick labels are thinned.
	tickWidth := ui.NewMemo(func() float32 {
		t := ctx.Theme()
		w := t.Space(11)
		for _, label := range target.Get().data.Labels {
			lw, _ := measure(t, ui.Span{Text: label, Style: s.FontSize(t.FontSize - 2)})
			w = max(w, min(t.Space(21), lw+t.Space(3)))
		}
		return w
	})
	left := func() []base.Tick {
		y := shown.Get().p.y
		y.Format = opts.FormatValue
		return y.Ticks(4)
	}
	bottom := func() []base.Tick {
		g, labels := geo.Get(), target.Get().data.Labels
		w := width.Get().Width
		if w <= 0 {
			w = 240
		}
		limit := max(1, int((w-48)/tickWidth.Get()))
		step := max(1, int(math.Ceil(float64(len(g.xs))/float64(limit))))
		var ticks []base.Tick
		for i := 0; i < len(g.xs); i += step {
			ticks = append(ticks, base.Tick{At: g.xs[i], Label: labels[i]})
		}
		return ticks
	}
	axes := base.Axes{Gap: 10,
		Ticks: func(side base.Side) []base.Tick {
			switch side {
			case base.Left:
				return left()
			case base.Bottom:
				return bottom()
			}
			return nil
		},
		Label: func(side base.Side, tick base.Tick) {
			label := ui.Text(tick.Label).Style(s.NoWrap(true), s.FontSize(axisSize), s.TextColor(s.Palette.TextMuted))
			if side == base.Bottom {
				label.Style(s.MaxWidth(func() float32 { return max(24, tickWidth.Get()-8) }), s.Ellipsis("…"))
			}
		},
	}
	holder.Children(func() {
		base.Plot(axes, func(area ui.Element) {
			area.Label(opts.Label).Description(opts.Description)
			size := area.Size()
			sel := newSelection(state.Index,
				func() []int {
					order := make([]int, len(target.Get().data.Labels))
					for i := range order {
						order[i] = i
					}
					return order
				},
				func(x, _ float32) int {
					w := area.Bounds().W // the pointer's x is in the same, posed, units
					if xs := geo.Peek().xs; w > 0 && len(xs) > 0 {
						return base.Nearest(xs, x/w)
					}
					return -1
				},
				func(i int) string { return describe(opts, target.Peek().selection(ctx.Theme(), i)) })
			sel.attach(area)
			area.Draw(func(painter *ui.Painter, r ui.Rect) {
				m, xs, selected, t := shown.Peek(), geo.Peek().xs, state.Index.Peek(), painter.Theme()
				for _, tick := range m.p.y.Ticks(4) {
					shade := t.Border.Alpha(.45)
					if tick.Value == 0 {
						shade = t.Border.Alpha(.8)
					}
					painter.Line(r.X, base.Y(r, tick.At), r.X+r.W, base.Y(r, tick.At), 1, shade)
				}
				if selected >= 0 && selected < len(xs) {
					w := max(12, r.W/float32(len(xs))*.8)
					painter.Fill(ui.Rect{X: base.X(r, xs[selected]) - w/2, Y: r.Y, W: w, H: r.H}, t.Text.Alpha(.025), 6)
				}
			})
			ui.Effect(func() {
				shown.Get()
				state.Index.Get()
				area.Repaint()
			})
			ui.Dynamic(func() { marks(kind, shown.Get(), geo.Get()) })
			ui.Dynamic(func() { selectionMarks(kind, shown.Get(), geo.Get(), state.Index.Get()) })
			tip(area, opts, sel,
				func() Selection { return target.Get().selection(ctx.Theme(), state.Index.Get()) },
				func() ui.Rect {
					xs, i, sz := geo.Get().xs, state.Index.Get(), size.Get()
					if i < 0 || i >= len(xs) {
						return ui.Rect{}
					}
					return ui.Rect{X: xs[i] * sz.Width, H: sz.Height}
				})
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0))
	})
}

// marks draws the series of m: bars, or lines with their points.
func marks(kind kind, m cartesianModel, g geometry) {
	t := ui.Current().Theme()
	for k, j := range m.p.series {
		series := m.data.Series[j]
		shade := colorIn(t, j, series.Color)
		ui.Box().Key(series.ID).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0)).Children(func() {
			if kind == lines || kind == areas {
				drawLine(g.xs, m.p.values[k], m.p.y, shade, kind)
				return
			}
			for i, v := range m.p.values[k] {
				if !finite(v) {
					continue
				}
				band, span := g.band.Band(i), m.p.y.Span(0, v)
				top, bottom := float32(3), float32(3)
				if kind == stacks {
					segment := m.p.stack[k][i]
					span = m.p.y.Span(segment.Lo, segment.Hi)
					// Round only the silhouette, including negative stacks;
					// adjacent segments must meet along a straight edge.
					if segment.Hi != m.p.edges[i].Hi {
						top = 0
					}
					if segment.Lo != m.p.edges[i].Lo {
						bottom = 0
					}
				} else {
					w := (band.Hi - band.Lo) / float32(len(m.p.series))
					band = base.Span{Lo: band.Lo + float32(k)*w, Hi: band.Lo + float32(k+1)*w - w*.12}
				}
				base.Rect(band, span).Style(s.Radius(top, top, bottom, bottom), ui.GradientFill(ui.LinearGradient{
					From: shade, To: shade.Mix(t.Background, .18), Angle: 180,
				}))
			}
		})
	}
}

// selectionMarks marks the selected category: a rule over the plot, and the
// halo of each line's point there.
func selectionMarks(kind kind, m cartesianModel, g geometry, selected int) {
	if selected < 0 || selected >= len(g.xs) {
		return
	}
	t := ui.Current().Theme()
	base.RuleX(g.xs[selected], 1).Style(s.Background(t.TextMuted.Alpha(.3)))
	if kind != lines && kind != areas {
		return
	}
	for k, j := range m.p.series {
		if v := m.p.values[k][selected]; finite(v) {
			shade := colorIn(t, j, m.data.Series[j].Color)
			y := m.p.y.At(v)
			base.Point(g.xs[selected], y, 16, 16).Style(s.Radius(8), s.Background(shade.Alpha(.16)))
			if len(g.xs) > 32 {
				base.Point(g.xs[selected], y, 6, 6).Style(s.Radius(3), s.Background(shade))
			}
		}
	}
}

func drawLine(xs []float32, values []float64, y base.Linear, shade s.Color, kind kind) {
	ys, baseline := make([]float32, len(values)), make([]float32, len(values))
	for i, v := range values {
		ys[i], baseline[i] = y.At(v), y.At(0)
	}
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0)).Draw(func(p *ui.Painter, r ui.Rect) {
		if kind == areas {
			p.FillPathGradient(base.Area(r, xs, baseline, ys, base.CurveMonotone), ui.LinearGradient{
				From: shade.Alpha(.24), To: shade.Alpha(.025), Angle: 180,
			})
		}
		p.StrokePath(base.Line(r, xs, ys, base.CurveMonotone), 2, shade)
	})
	if len(xs) > 32 {
		return
	}
	for i, v := range values {
		if finite(v) {
			base.Point(xs[i], ys[i], 6, 6).Style(s.Radius(3), s.Background(shade))
		}
	}
}
