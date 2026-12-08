package chart

import (
	"math"
	"slices"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	base "github.com/auron-labs/mygo/ui/chart"
)

// donutModel is the slices of a donut and what it makes of them.
type donutModel struct {
	data    []Slice
	indices []int
	total   float64
	arcs    []base.Slice
}

func newDonutModel(data []Slice) donutModel {
	indices, values, total := positive(data)
	return donutModel{data, indices, total, base.Pie(values, .025)}
}

// Donut draws proportional slices. Hover, arrow keys, Home/End and legend
// buttons select a slice; Escape clears it. State.Hidden is unused. Invalid
// and non-positive slices are omitted while State.Index refers to input order.
// Give it a signal, memo or function as its slices to change them.
func Donut[V slicesSource](state *State, data V, opts Options) ui.Element {
	read := slicesOf(data)
	e, state := frame(state)
	target := ui.NewMemoFunc(func() donutModel { return newDonutModel(read()) }, nil)
	hasSlices := ui.NewMemo(func() bool { return len(target.Get().indices) > 0 })
	// The ring shows its slices as a motion moves their boundaries.
	var model donutModel
	m := newMotion()
	animation, animate := dataAnimation(opts)
	ui.WatchFunc(target.Get, func(t, _ donutModel) {
		model = t
		keys, boundaries := boundaryKeys(t.data, t.indices, t.arcs)
		m.retarget(keys, boundaries, animation, animate)
		if !slices.Contains(t.indices, state.Index.Peek()) {
			state.Index.Set(-1)
		}
	}, nil)
	shown := ui.NewMemoFunc(func() []base.Slice { return animateSlices(model.arcs, m.values()) }, nil)
	return e.Children(func() {
		ui.Show(hasSlices, func() { donutRing(state, opts, target, shown) }, func() { empty(opts) })
		sliceLegend(state, read, opts)
	})
}

func donutRing(state *State, opts Options, target *ui.Memo[donutModel], shown *ui.Memo[[]base.Slice]) {
	ctx := ui.Current()
	area := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(plotHeight(opts))).Label(opts.Label).Description(opts.Description)
	size := area.Size()
	outerRadius := func(w, h float32) float32 { return max(0, min(w, h)/2-8) }
	sel := newSelection(state.Index,
		func() []int { return target.Get().indices },
		func(x, y float32) int {
			r := area.LayoutBounds()
			outer := outerRadius(r.W, r.H)
			if j, ok := base.SliceAt(shown.Peek(), x-r.W/2, y-r.H/2, outer*.64, outer); ok {
				return target.Peek().indices[j]
			}
			return -1
		},
		func(i int) string { return describe(opts, sliceSelection(ctx.Theme(), target.Peek().data, i)) })
	sel.attach(area)
	area.Draw(func(p *ui.Painter, r ui.Rect) {
		t, model, arcs, selected := p.Theme(), target.Peek(), shown.Peek(), state.Index.Peek()
		outer := outerRadius(r.W, r.H)
		for j, slice := range arcs {
			i := model.indices[j]
			shade := colorIn(t, i, model.data[i].Color)
			edge := outer - 4
			if i == selected {
				edge = outer
			}
			p.FillPathGradient(base.Sector(r.X+r.W/2, r.Y+r.H/2, outer*.64, edge, slice), ui.LinearGradient{
				From: shade, To: shade.Mix(t.Background, .6), Angle: 180,
			})
		}
	})
	ui.Effect(func() {
		shown.Get()
		state.Index.Get()
		area.Repaint()
	})
	ui.WatchFunc(shown.Get, func(_, _ []base.Slice) { sel.rehit() }, nil)
	area.Children(func() {
		ui.Column().Style(s.Position(s.Absolute), s.Left(s.Percent(25)), s.Top(s.Percent(35)), s.Width(s.Percent(50)), s.Height(s.Percent(30)),
			s.Align(s.Center), s.Justify(s.Center), s.Gap(4)).Children(func() {
			ui.Text(func() string {
				model, selected := target.Get(), state.Index.Get()
				v := model.total
				if selected >= 0 && selected < len(model.data) {
					v = model.data[selected].Value
				}
				if !finite(v) {
					return "—"
				}
				return format(opts, v)
			}).Style(s.FontSize(fontScale(1.7)), s.FontWeight(s.Bold), s.NoWrap(true), s.MaxWidth(s.Percent(100)), s.Ellipsis("…"))
		})
		tip(area, opts, sel,
			func() Selection { return sliceSelection(ctx.Theme(), target.Get().data, state.Index.Get()) },
			func() ui.Rect {
				// Beside the middle of the selected slice's band.
				model, arcs, sz := target.Get(), shown.Get(), size.Get()
				j := slices.Index(model.indices, state.Index.Get())
				if j < 0 || j >= len(arcs) {
					return ui.Rect{}
				}
				radius := float64(outerRadius(sz.Width, sz.Height)) * .82
				angle := (arcs[j].Start + arcs[j].End) / 2
				return ui.Rect{X: sz.Width/2 + float32(math.Sin(angle)*radius), Y: sz.Height/2 - float32(math.Cos(angle)*radius)}
			})
	})
}
