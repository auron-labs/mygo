// Package chart composes Onevra charts from MyGo's scales, paths and selection.
// Applications own data, localized labels and formatting. Cartesian charts use
// equally spaced categories; use MyGo's primitives for continuous or time axes.
package chart

import (
	"maps"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Series holds values aligned with Data.Labels. Missing and non-finite values
// are gaps; excess values are ignored. ID must be nonempty, unique and stable.
// A zero Color chooses a muted theme-aware color by series order.
type Series struct {
	ID, Label string
	Values    []float64
	Color     s.Color
}

// Data is borrowed while a chart shows it and never modified by a chart.
type Data struct {
	Labels []string
	Series []Series
}

// Slice is a donut or bubble category. IDs have the same requirements as
// Series.ID. Only finite positive values take space in the chart and legend.
type Slice struct {
	ID, Label string
	Value     float64
	Color     s.Color
}

// dataSource is what a Cartesian chart takes as its data: the data, or a
// function, signal or memo giving it, which the chart follows.
type dataSource interface {
	Data | func() Data | *ui.Signal[Data] | *ui.Memo[Data]
}

// slicesSource is what a donut, bubble or split bar takes as its slices, as
// dataSource.
type slicesSource interface {
	[]Slice | func() []Slice | *ui.Signal[[]Slice] | *ui.Memo[[]Slice]
}

func dataOf[V dataSource](v V) func() Data {
	switch x := any(v).(type) {
	case func() Data:
		return x
	case *ui.Signal[Data]:
		return x.Get
	case *ui.Memo[Data]:
		return x.Get
	}
	d := any(v).(Data)
	return func() Data { return d }
}

func slicesOf[V slicesSource](v V) func() []Slice {
	switch x := any(v).(type) {
	case func() []Slice:
		return x
	case *ui.Signal[[]Slice]:
		return x.Get
	case *ui.Memo[[]Slice]:
		return x.Get
	}
	d := any(v).([]Slice)
	return func() []Slice { return d }
}

// State retains interaction. Index is a category (or original slice) index,
// with -1 meaning no selection. Hidden records series hidden by Cartesian
// legends, keyed by Series.ID. Make it with NewState and keep separate state
// per chart; a nil state makes one for the chart. Fields left nil by a State
// literal start as Index 0, which selects the first, and nothing hidden.
type State struct {
	Index  *ui.Signal[int]
	Hidden *ui.Signal[map[string]bool]
}

// NewState returns state with nothing selected and nothing hidden.
func NewState() *State {
	return &State{Index: ui.NewSignal(-1), Hidden: ui.NewSignalFunc(map[string]bool(nil), nil)}
}

// complete gives the signals a State literal left nil.
func (st *State) complete() {
	if st.Index == nil {
		st.Index = ui.NewSignal(0)
	}
	if st.Hidden == nil {
		st.Hidden = ui.NewSignalFunc(map[string]bool(nil), nil)
	}
}

// Value describes one visible value in a selection.
type Value struct {
	ID, Label string
	Value     float64
	Color     s.Color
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
// Empty slot, EmptyText is shown (default "—"). Options are read when the
// chart is made.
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
// Give it a signal, memo or function as its data to change them.
func Bar[V dataSource](state *State, data V, opts Options) ui.Element {
	return cartesian(state, dataOf(data), opts, bars)
}

// Line draws monotone lines, breaking paths at missing values.
func Line[V dataSource](state *State, data V, opts Options) ui.Element {
	return cartesian(state, dataOf(data), opts, lines)
}

// Area draws overlapping, translucent areas from zero to each series.
// Use StackedBar for additive totals; areas are not stacked.
func Area[V dataSource](state *State, data V, opts Options) ui.Element {
	return cartesian(state, dataOf(data), opts, areas)
}

// StackedBar stacks positive and negative values separately around zero.
func StackedBar[V dataSource](state *State, data V, opts Options) ui.Element {
	return cartesian(state, dataOf(data), opts, stacks)
}

// themed gives style attributes that depend on the theme, which they read
// again when it changes.
func themed(attrs func(t *ui.Theme) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return attrs(ui.Current().Theme()) })
}

// space is n of the theme's spacing units, as a value a style follows.
func space(n float32) func() float32 {
	return func() float32 { return ui.Current().Theme().Space(n) }
}

// fontSize is the theme's font size plus add, as a value a style follows.
func fontSize(add float32) func() float32 {
	return func() float32 { return ui.Current().Theme().FontSize + add }
}

// fontScale is the theme's font size times k, as a value a style follows.
func fontScale(k float32) func() float32 {
	return func() float32 { return ui.Current().Theme().FontSize * k }
}

func frame(state *State) (ui.Element, *State) {
	if state == nil {
		state = NewState()
	}
	state.complete()
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(space(3))), state
}

func plotHeight(opts Options) float32 {
	if opts.PlotHeight > 0 {
		return opts.PlotHeight
	}
	return 220
}

func empty(opts Options) {
	ui.Column().Style(s.Width(s.Fill), s.Height(plotHeight(opts)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		if opts.Empty != nil {
			opts.Empty()
			return
		}
		text := opts.EmptyText
		if text == "" {
			text = "—"
		}
		ui.Text(text).Style(s.TextColor(s.Palette.TextMuted))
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

func swatch(color s.Color) {
	ui.Box().Style(s.Width(8), s.Height(8), s.NoShrink(true), s.Radius(3), s.Background(color))
}

// colorIn returns the series color at index in theme t, or override when set.
func colorIn(t *ui.Theme, index int, override s.Color) s.Color {
	if override != (s.Color{}) {
		return override
	}
	palette := [...]s.Color{t.Accent, s.Hex("#6b9483"), s.Hex("#718eac"), s.Hex("#a286a5"), s.Hex("#b09b67"), s.Hex("#819b9e")}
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

// measure returns the size of spans laid out on one line, as a Painter's
// RichText paints them.
func measure(t *ui.Theme, spans ...ui.Span) (w, h float32) {
	base := s.FontSize(t.FontSize)
	if t.Font != "" {
		base = s.Of(s.Font(t.Font), base)
	}
	l := ui.ShapeRichText(spans, base, 0)
	return l.Width, l.Height
}

// seriesLegend lists the series, whose buttons switch each off or back on.
func seriesLegend(state *State, read func() Data) {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(space(1))).Children(func() {
		ui.Dynamic(func() {
			for j, series := range read().Series {
				visible := func() bool { return !state.Hidden.Get()[series.ID] }
				ui.Box().Key(series.ID).Style(s.MaxWidth(s.Percent(100))).Children(func() {
					legendButton(series.Label, visible).Children(func() {
						ui.Box().Style(s.NoShrink(true), s.Width(8), s.Height(8), s.Radius(3), s.Background(func() s.Color {
							if !visible() {
								return c.Theme().Border
							}
							return colorIn(c.Theme(), j, series.Color)
						}))
						ui.Text(series.Label).Style(s.FontSize(fontSize(-1)))
					}).OnClick(func() {
						hidden := maps.Clone(state.Hidden.Peek())
						if hidden == nil {
							hidden = make(map[string]bool)
						}
						hidden[series.ID] = visible()
						state.Hidden.Set(hidden)
					})
				})
			}
		})
	})
}

// legendButton is a ghost button that reads as pressed while selected.
func legendButton[V ui.StringValue](label V, selected func() bool) ui.Element {
	return components.Button("", components.ButtonGhost).Label(label).Selected(selected).Style(
		s.MaxWidth(s.Percent(100)),
		themed(func(t *ui.Theme) s.Attr { return s.Of(s.Padding(t.Space(1), t.Space(2)), s.Gap(t.Space(1.5))) }),
		s.Dynamic(func() s.Attr {
			if selected() {
				return s.Of(s.Background(s.Palette.Text.Alpha(.045)), s.TextColor(s.Palette.Text))
			}
			return s.Of(s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted))
		}))
}
