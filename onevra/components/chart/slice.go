package chart

import (
	"slices"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// positive returns the input indices of the slices that take space, their
// values divided by the largest, and their total.
func positive(data []Slice) (indices []int, values []float64, total float64) {
	largest := 0.0
	for i, s := range data {
		if finite(s.Value) && s.Value > 0 {
			indices, values = append(indices, i), append(values, s.Value)
			total, largest = total+s.Value, max(largest, s.Value)
		}
	}
	for i := range values {
		values[i] /= largest // Keep sums finite even for very large values.
	}
	return indices, values, total
}

func sliceSelection(data []Slice, i int) Selection {
	if i < 0 {
		return Selection{Index: -1}
	}
	s := data[i]
	return Selection{Index: i, Label: s.Label, Values: []Value{{s.ID, s.Label, s.Value, color(i, s.Color)}}}
}

// sliceLegend selects a slice from its legend button.
func sliceLegend(state *State, data []Slice, indices []int, opts Options) {
	c := ui.Current()
	if opts.HideLegend {
		return
	}
	// TODO(mygo 1.0): .Gap(c.Theme().Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Justify(style.Center), style.Gap(c.Theme().Space(1))).Children(func() {
		for _, i := range indices {
			s := data[i]
			ui.Box().Key(s.ID).Style(style.MaxWidth(style.Percent(100))).Children(func() {
				b := legendButton(s.Label, state.Index == i)
				b.Children(func() {
					swatch(color(i, s.Color))
					components.Text(s.Label).FontSize(c.Theme().FontSize - 1)
				})
				// TODO(mygo 1.0): this handler changes state.Index, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					state.Index = i
					// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
					c.Invalidate()
					c.Announce(describe(opts, sliceSelection(data, i)))
				})
			})
		}
	})
}

type shapeHover struct {
	x, y    float32
	over    bool
	pointer bool
	shape   []float64
	indices []int
}

// shapeSelection selects the slice under the pointer, as hit reports its
// position in indices (or -1) for a point local to the area. Arrow keys and
// Home/End step through indices; Escape clears the selection. shape
// describes the current picture, so a pointer resting over a changing one
// follows what moves beneath it.
func shapeSelection(area ui.Element, state *State, indices []int, shape []float64, hit func(x, y float32) int, describe func(int) string) {
	c := ui.Current()
	area.Focusable()
	position := slices.Index(indices, state.Index)
	keyboard := true
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	switch {
	case area.Shortcut(0, ui.KeyRight):
		state.Index = indices[min(position+1, len(indices)-1)]
	case area.Shortcut(0, ui.KeyLeft):
		if position < 0 {
			position = len(indices)
		}
		state.Index = indices[max(0, position-1)]
	case area.Shortcut(0, ui.KeyHome):
		state.Index = indices[0]
	case area.Shortcut(0, ui.KeyEnd):
		state.Index = indices[len(indices)-1]
	case area.Shortcut(0, ui.KeyEscape):
		state.Index = -1
	default:
		keyboard = false
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	hover := ui.Local(area, "onevra.chart.shape", func() shapeHover { return shapeHover{} })
	changed := !slices.Equal(hover.shape, shape) || !slices.Equal(hover.indices, indices)
	hover.shape, hover.indices = shape, indices
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	x, y, over := area.PointerPosition()
	if keyboard || !over {
		hover.pointer = false
	} else if !hover.over || x != hover.x || y != hover.y {
		hover.pointer = true
	}
	if over && !keyboard && (!hover.over || x != hover.x || y != hover.y || (changed && hover.pointer)) {
		state.Index = -1
		if j := hit(x, y); j >= 0 {
			state.Index = indices[j]
		}
	} else if !over && hover.over && !keyboard {
		state.Index = -1
	}
	hover.x, hover.y, hover.over = x, y, over
	if state.Index >= 0 {
		value := describe(state.Index)
		area.Value(value)
		if keyboard {
			c.Announce(value)
		}
	}
}
