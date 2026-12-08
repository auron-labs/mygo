package chart

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
	base "github.com/auron-labs/mygo/ui/chart"
)

func TestDataMotionRetargetAndReset(t *testing.T) {
	var m *motion
	tt := ui.NewTester(func() { m = newMotion() }, 100, 100)
	animation := ui.Animation{Duration: time.Second}
	retarget := func(keys []string, values []float64, animate bool) {
		m.retarget(keys, values, animation, animate)
		tt.Frame()
	}
	current := func() []float64 { return m.sample() }
	retarget([]string{"a"}, []float64{0, math.NaN()}, true)
	if current()[0] != 0 || !m.progress.Settled() {
		t.Fatal("initial data animated")
	}
	retarget([]string{"a"}, []float64{100, math.NaN()}, true)
	if current()[0] >= 100 || m.progress.Settled() {
		t.Fatal("data update did not start a transition")
	}
	tt.Advance(60 * time.Millisecond)
	if v := current(); v[0] <= 0 || v[0] >= 100 || !math.IsNaN(v[1]) {
		t.Fatalf("incorrect intermediate values: %v", v)
	}
	retarget([]string{"a"}, []float64{-100, math.NaN()}, true)
	if v := current(); v[0] <= 0 || v[0] >= 100 || m.progress.Settled() {
		t.Fatalf("retarget jumped to a dataset endpoint: %v", v)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if current()[0] != -100 || !m.progress.Settled() {
		t.Fatal("Reduced Motion did not finish an ongoing transition")
	}
	tt.SetPreferences(ui.Preferences{})
	retarget([]string{"replacement"}, []float64{20, math.NaN()}, true)
	if current()[0] != 20 || !m.progress.Settled() {
		t.Fatal("new series interpolated unrelated data")
	}
	retarget([]string{"replacement"}, []float64{20, 5}, true)
	if current()[1] != 5 || !m.progress.Settled() {
		t.Fatal("missing value did not become visible immediately")
	}
	retarget([]string{"replacement"}, []float64{30, 5}, false)
	if current()[0] != 30 || !m.progress.Settled() {
		t.Fatal("disabled animation did not jump")
	}
	animation.Duration = 40 * time.Millisecond
	retarget([]string{"replacement"}, []float64{50, 5}, true)
	tt.Advance(80 * time.Millisecond)
	if current()[0] != 50 || !m.progress.Settled() {
		t.Fatal("completed transition kept moving")
	}
}

func TestChartDataTransitions(t *testing.T) {
	views := map[string]func(*State, *ui.Signal[Data], Options) ui.Element{}
	for name, view := range cartesianViews {
		views[name] = view
	}
	views["Donut"] = func(state *State, data *ui.Signal[Data], opts Options) ui.Element {
		slices := ui.NewMemoFunc(func() []Slice {
			return []Slice{
				{ID: "a", Label: "Alpha", Value: data.Get().Series[0].Values[0]},
				{ID: "b", Label: "Beta", Value: data.Get().Series[0].Values[1]},
			}
		}, nil)
		return Donut(state, slices, opts)
	}
	series := func(a, b float64) Data {
		return Data{Labels: []string{"A", "B"}, Series: []Series{{ID: "a", Label: "Alpha", Values: []float64{a, b}}}}
	}
	for name, view := range views {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", name, dark), func(t *testing.T) {
				data := dataSignal(series(10, 90))
				build := func(duration time.Duration, data *ui.Signal[Data]) func() {
					return func() {
						ui.Current().SetTheme(theme.Palette(dark))
						view(NewState(), data, Options{Label: "Plot", AnimationDuration: duration})
					}
				}
				tt := ui.NewTester(build(time.Second, data), 320, 380)
				before := slices.Clone(tt.Image().Pix)
				data.Set(series(90, 10))
				tt.Frame()
				tt.Advance(50 * time.Millisecond)
				middle := slices.Clone(tt.Image().Pix)
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Frame()
				if bytes.Equal(before, middle) || bytes.Equal(middle, tt.Image().Pix) {
					t.Fatal("chart did not paint an intermediate shape")
				}
				want := ui.NewTester(build(-1, dataSignal(series(90, 10))), 320, 380)
				if !bytes.Equal(want.Image().Pix, tt.Image().Pix) {
					t.Fatal("animation did not arrive at the nonanimated geometry")
				}
			})
		}
	}
}

func TestAnimatedStackAndDomainStayTogether(t *testing.T) {
	data := Data{Labels: []string{"A"}, Series: []Series{
		{ID: "a", Values: []float64{10}}, {ID: "b", Values: []float64{20}},
	}}
	var m *motion
	tt := ui.NewTester(func() { m = newMotion() }, 100, 100)
	start := prepare(data, nil, stacks)
	keys, values := start.vector(data)
	m.retarget(keys, values, ui.Animation{Duration: time.Second}, true)
	data.Series[0].Values[0], data.Series[1].Values[0] = -40, 80
	target := prepare(data, nil, stacks)
	keys, values = target.vector(data)
	m.retarget(keys, values, ui.Animation{Duration: time.Second}, true)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	shown := target.with(stacks, len(data.Labels), m.sample())
	if shown.values[0][0] == -40 || shown.y.Hi == 80 {
		t.Fatal("data or scale jumped to its target")
	}
	for _, series := range shown.stack {
		if series[0].Lo < shown.y.Lo || series[0].Hi > shown.y.Hi {
			t.Fatal("animated stack escaped its animated domain")
		}
	}
	if shown.values[0][0] > 0 && shown.stack[0][0].Hi != shown.stack[1][0].Lo {
		t.Fatal("stacked segments separated during animation")
	}
}

func TestAnimatedDonutBoundariesStayJoined(t *testing.T) {
	data := []Slice{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	var m *motion
	tt := ui.NewTester(func() { m = newMotion() }, 100, 100)
	retarget := func(values []float64) []base.Slice {
		arcs := base.Pie(values, .025)
		keys, boundaries := boundaryKeys(data, []int{0, 1, 2}, arcs)
		m.retarget(keys, boundaries, ui.Animation{Duration: time.Second}, true)
		return arcs
	}
	retarget([]float64{10, 30, 60})
	target := retarget([]float64{60, 25, 15})
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	arcs := animateSlices(target, m.sample())
	if arcs[0].End == target[0].End {
		t.Fatal("donut jumped to its target")
	}
	for i, arc := range arcs {
		if arc.End <= arc.Start || (i > 0 && arcs[i-1].End != arc.Start) {
			t.Fatal("animated sectors overlap or separate")
		}
	}
	if arcs[0].Start != 0 || math.Abs(arcs[2].End-2*math.Pi) > 1e-12 {
		t.Fatal("animated slices no longer fill a ring")
	}
}

func TestDonutHoverFollowsChangingGeometry(t *testing.T) {
	data := slicesSignal([]Slice{{ID: "a", Value: 10}, {ID: "b", Value: 90}})
	state := NewState()
	tt := ui.NewTester(func() {
		Donut(state, data, Options{Label: "Plot", AnimationDuration: time.Second})
	}, 280, 400)
	r, _ := tt.Find("Plot")
	x, y := r.X+r.W/2+80, r.Y+r.H/2
	tt.MoveTo(at(x, y))
	if state.Index.Peek() != 1 {
		t.Fatal("pointer did not select the initial slice")
	}
	data.Set([]Slice{{ID: "a", Value: 90}, {ID: "b", Value: 10}})
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
	if state.Index.Peek() != 0 {
		t.Fatal("stationary pointer did not follow the animated slice boundary")
	}
	tt.ClickAt(at(x, y))
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if state.Index.Peek() != 1 {
		t.Fatal("animated hover replaced keyboard selection")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.MoveTo(at(x-2, y))
	data.Set([]Slice{{ID: "a", Value: 10}, {ID: "b", Value: 90}})
	tt.Frame()
	if state.Index.Peek() != 1 {
		t.Fatal("Reduced Motion left hover selection on stale geometry")
	}
}
