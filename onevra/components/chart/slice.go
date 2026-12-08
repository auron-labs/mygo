package chart

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// positive returns the input indices of the slices that take space, their
// values divided by the largest, and their total.
func positive(data []Slice) (indices []int, values []float64, total float64) {
	largest := 0.0
	for i, sl := range data {
		if finite(sl.Value) && sl.Value > 0 {
			indices, values = append(indices, i), append(values, sl.Value)
			total, largest = total+sl.Value, max(largest, sl.Value)
		}
	}
	for i := range values {
		values[i] /= largest // Keep sums finite even for very large values.
	}
	return indices, values, total
}

// sliceSelection describes the slice at input index i for a tooltip.
func sliceSelection(t *ui.Theme, data []Slice, i int) Selection {
	if i < 0 || i >= len(data) {
		return Selection{Index: -1}
	}
	sl := data[i]
	return Selection{Index: i, Label: sl.Label, Values: []Value{{sl.ID, sl.Label, sl.Value, colorIn(t, i, sl.Color)}}}
}

// sliceLegend selects a slice from its legend button.
func sliceLegend(state *State, read func() []Slice, opts Options) {
	if opts.HideLegend {
		return
	}
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Justify(s.Center), s.Gap(space(1))).Children(func() {
		ui.Dynamic(func() {
			data := read()
			indices, _, _ := positive(data)
			for _, i := range indices {
				sl := data[i]
				ui.Box().Key(sl.ID).Style(s.MaxWidth(s.Percent(100))).Children(func() {
					legendButton(sl.Label, func() bool { return state.Index.Get() == i }).Children(func() {
						ui.Box().Style(s.NoShrink(true), s.Width(8), s.Height(8), s.Radius(3), s.Background(func() s.Color { return colorIn(c.Theme(), i, sl.Color) }))
						ui.Text(sl.Label).Style(s.FontSize(fontSize(-1)))
					}).OnClick(func() {
						state.Index.Set(i)
						c.Announce(describe(opts, sliceSelection(c.Theme(), data, i)))
					})
				})
			}
		})
	})
}
