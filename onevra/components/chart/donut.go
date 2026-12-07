package chart

import (
	"math"
	"slices"

	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	base "github.com/auron-labs/mygo/ui/chart"
)

// Donut draws proportional slices. Hover, arrow keys, Home/End and legend
// buttons select a slice; Escape clears it. State.Hidden is unused. Invalid
// and non-positive slices are omitted while State.Index refers to input order.
func Donut(state *State, data []Slice, opts Options) ui.Element {
	c := ui.Current()
	e, state := frame(state)
	t := c.Theme()
	indices, values, total := positive(data)
	if !slices.Contains(indices, state.Index) {
		state.Index = -1
	}
	e.Children(func() {
		arcs := animateSlices(e, data, indices, base.Pie(values, .025), opts)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(indices) == 0 {
			empty(opts)
		} else {
			ring := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(plotHeight(opts))).Label(opts.Label).Description(opts.Description)
			// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
			if !ring.IsDisabled() {
				shape := make([]float64, 0, 2*len(arcs))
				for _, arc := range arcs {
					shape = append(shape, arc.Start, arc.End)
				}
				shapeSelection(ring, state, indices, shape, func(x, y float32) int {
					r := ring.LayoutBounds()
					outer := max(0, min(r.W, r.H)/2-8)
					if j, ok := base.SliceAt(arcs, x-r.W/2, y-r.H/2, outer*.64, outer); ok {
						return j
					}
					return -1
				}, func(i int) string { return describe(opts, sliceSelection(data, i)) })
			}
			selected := state.Index
			ring.Draw(func(p *ui.Painter, r ui.Rect) {
				outer := max(0, min(r.W, r.H)/2-8)
				for j, slice := range arcs {
					i := indices[j]
					shade := color(i, data[i].Color)
					edge := outer - 4
					if i == selected {
						edge = outer
					}
					p.FillPathGradient(base.Sector(r.X+r.W/2, r.Y+r.H/2, outer*.64, edge, slice), ui.LinearGradient{
						From: shade, To: shade.Mix(t.Background, .6), Angle: 180,
					})
				}
			})
			ring.Children(func() {
				ui.Column().Style(s.Position(s.Absolute), s.Left(s.Percent(25)), s.Top(s.Percent(35)), s.Width(s.Percent(50)), s.Height(s.Percent(30)), s.Align(s.Center), s.Justify(s.Center), s.Gap(4)).Children(func() {
					v := total
					if selected >= 0 {
						v = data[selected].Value
					}
					text := "—"
					if finite(v) {
						text = format(opts, v)
					}
					components.Text(text).FontSize(t.FontSize * 1.7).Bold().NoWrap().MaxWidthPercent(100).Ellipsis("…")
				})
				tip(ring, opts, sliceSelection(data, selected), func() ui.Element {
					// Beside the middle of the selected slice's band.
					r, arc := ring.LayoutBounds(), arcs[slices.Index(indices, selected)]
					radius := float64(max(0, min(r.W, r.H)/2-8)) * .82
					angle := (arc.Start + arc.End) / 2
					// TODO(mygo 1.0): .Left(r.W/2 + float32(math.Sin(angle)*radius)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Top(r.H/2 - float32(math.Cos(angle)*radius)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					return ui.Box().Style(s.Position(s.Absolute), s.Left(r.W/2+float32(math.Sin(angle)*radius)), s.Top(r.H/2-float32(math.Cos(angle)*radius)), s.Width(0), s.Height(0))
				})
			})
		}
		sliceLegend(state, data, indices, opts)
	})
	return e
}
