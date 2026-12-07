// Package chart composes Onevra charts from MyGo's scales, paths and selection.
// Applications own data, localized labels and formatting. Cartesian charts use
// equally spaced categories; use MyGo's primitives for continuous or time axes.
package chart

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Series holds values aligned with Data.Labels. Missing and non-finite values
// are gaps; excess values are ignored. ID must be nonempty, unique and stable.
// A zero Color chooses a muted theme-aware color by series order.
type Series struct {
	ID, Label string
	Values    []float64
	Color     style.Color
}

// Data is borrowed for the frame and never modified by a chart.
type Data struct {
	Labels []string
	Series []Series
}

// Slice is a donut or bubble category. IDs have the same requirements as
// Series.ID. Only finite positive values take space in the chart and legend.
type Slice struct {
	ID, Label string
	Value     float64
	Color     style.Color
}

// State retains interaction between frames. Index is a category (or original
// slice) index, with -1 meaning no selection; its zero value selects the first.
// Hidden records series hidden by Cartesian legends, keyed by Series.ID.
// Keep separate state per chart. Nil state uses element-local storage instead.
type State struct {
	Index  int
	Hidden map[string]bool
}

// Value describes one visible value in a selection.
type Value struct {
	ID, Label string
	Value     float64
	Color     style.Color
}

// Selection is passed to Detail. Index is -1 when nothing is selected.
type Selection struct {
	Index  int
	Label  string
	Values []Value
}

// Options supplies presentation and application-owned content. PlotHeight
// defaults to 220 DIPs; legends add their own height below the plot.
// FormatValue formats axes, tooltips and accessible values (nil uses numbers).
// Description describes the plot to assistive technology.
// Detail replaces the content of the selection tooltip, which follows the
// pointer over the plot or sits beside a selection the keyboard made; it is
// called only while the tooltip shows. Empty replaces the empty plot,
// including when all series are hidden; legends remain available. With no
// Empty slot, EmptyText is shown (default "—").
type Options struct {
	Label, Description, EmptyText string
	PlotHeight                    float32
	HideLegend                    bool
	FormatValue                   func(float64) string
	Detail                        func(Selection)
	Empty                         func()
	// AnimationDuration controls numeric data transitions: zero uses 300 ms,
	// negative disables them. Reduced Motion and
	// ui.Context.DisableAnimations always skip intermediate frames.
	// Initial data, category/series changes and missing-value changes appear
	// immediately. Tooltips and accessible values always report the latest data.
	AnimationDuration time.Duration
}

// Bar draws grouped bars with a zero baseline, including negative values.
func Bar(state *State, data Data, opts Options) ui.Element {
	return cartesian(state, data, opts, bars)
}

// Line draws monotone lines, breaking paths at missing values.
func Line(state *State, data Data, opts Options) ui.Element {
	return cartesian(state, data, opts, lines)
}

// Area draws overlapping, translucent areas from zero to each series.
// Use StackedBar for additive totals; areas are not stacked.
func Area(state *State, data Data, opts Options) ui.Element {
	return cartesian(state, data, opts, areas)
}

// StackedBar stacks positive and negative values separately around zero.
func StackedBar(state *State, data Data, opts Options) ui.Element {
	return cartesian(state, data, opts, stacks)
}

func frame(state *State) (ui.Element, *State) {
	c := ui.Current()
	// TODO(mygo 1.0): .Gap(c.Theme().Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(c.Theme().Space(3)))
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if state == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		state = ui.Local(e, "onevra.chart", func() State { return State{Index: -1} })
	}
	return e, state
}

func plotHeight(opts Options) float32 {
	if opts.PlotHeight > 0 {
		return opts.PlotHeight
	}
	return 220
}

func empty(opts Options) {
	// TODO(mygo 1.0): .Height(plotHeight(opts)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Height(plotHeight(opts)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		if opts.Empty != nil {
			opts.Empty()
			return
		}
		text := opts.EmptyText
		if text == "" {
			text = "—"
		}
		components.Text(text).TextColor(style.Palette.TextMuted)
	})
}

func format(opts Options, v float64) string {
	if opts.FormatValue != nil {
		return opts.FormatValue(v)
	}
	return strconv.FormatFloat(v, 'g', 5, 64)
}

func describe(opts Options, selection Selection) string {
	parts := []string{selection.Label}
	for _, v := range selection.Values {
		parts = append(parts, v.Label+": "+format(opts, v.Value))
	}
	return strings.Join(parts, "; ")
}

func swatch(color style.Color) {
	ui.Box().Style(style.Width(8), style.Height(8), style.NoShrink(true), style.Radius(3), style.Background(color))
}

func color(index int, override style.Color) style.Color {
	c := ui.Current()
	if override != (style.Color{}) {
		return override
	}
	t := c.Theme()
	palette := [...]style.Color{style.Palette.Accent, style.Hex("#6b9483"), style.Hex("#718eac"), style.Hex("#a286a5"), style.Hex("#b09b67"), style.Hex("#819b9e")}
	value := palette[index%len(palette)]
	if t.Dark {
		return value.Mix(t.Text, .23)
	}
	return value.Mix(t.Background, .24)
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func valueAt(series Series, index int) (float64, bool) {
	if index < 0 || index >= len(series.Values) {
		return 0, false
	}
	v := series.Values[index]
	return v, finite(v)
}

func seriesLegend(state *State, data Data) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(t.Space(1))).Children(func() {
		for j, s := range data.Series {
			ui.Box().Key(s.ID).Style(style.MaxWidth(style.Percent(100))).Children(func() {
				visible := !state.Hidden[s.ID]
				b := legendButton(s.Label, visible)
				b.Children(func() {
					shade := color(j, s.Color)
					if !visible {
						shade = style.Palette.Border
					}
					swatch(shade)
					components.Text(s.Label).FontSize(t.FontSize - 1)
				})
				// TODO(mygo 1.0): this handler changes state.Hidden, state.Hidden[s.ID], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					if state.Hidden == nil {
						state.Hidden = make(map[string]bool)
					}
					state.Hidden[s.ID] = visible
					// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
					c.Invalidate()
				})
			})
		}
	})
}

func legendButton(label string, selected bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := components.Button("", components.ButtonGhost).Label(label).Selected(selected).
		Padding(t.Space(1), t.Space(2)).Gap(t.Space(1.5)).MaxWidthPercent(100).
		TextColor(style.Palette.TextMuted).Background(style.Color{})
	if selected {
		b.Background(style.Palette.Text.Alpha(.045)).TextColor(style.Palette.Text)
	}
	return b
}
