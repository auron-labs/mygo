package mygomcp

import (
	"testing"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

type touchState struct {
	taps, longs int
	scroll      *ui.ScrollState
	scrollY     float32 // the scroll's offset when read
	safe        ui.Reader[ui.Insets]
}

func touchFixture(st *touchState) Fixture {
	return Fixture{Name: "touch", Width: 200, Height: 400, Scale: 1, Factory: func() (func(), func(), error) {
		return func() {
			c := ui.Current()
			st.safe = c.SafeArea()
			st.scroll = ui.NewScrollState()
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				ui.ScrollView().Style(style.Height(150)).TrackScroll(st.scroll).Children(func() {
					ui.Column().Style(style.Height(800), style.NoShrink(true)).Children(func() {
						ui.Box().Style(style.Width(150), style.Height(600), style.NoShrink(true))
					})
				})
				b := ui.Box().Style(style.Width(150), style.Height(60), style.NoShrink(true))
				b.OnLongPress(func() { st.longs++ })
				b.OnClick(func() { st.taps++ })
			})
		}, nil, nil
	}}
}

func TestTouchTools(t *testing.T) {
	var st touchState
	s := testService(t, touchFixture(&st))
	cs := testClient(t, s)
	id := s.sessions[0].id
	read := func() touchState {
		v, err := s.call(t.Context(), id, func(*session) (any, error) {
			st.scrollY = st.scroll.Y()
			return st, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return v.(touchState)
	}
	at := func(y float64) map[string]any {
		return map[string]any{"session_id": id, "observation_id": inspect(t, cs, id).ObservationID, "x": 50, "y": y}
	}

	callTool(t, cs, "mygo_tap", at(180), nil)
	if got := read(); got.taps != 1 || got.longs != 0 {
		t.Fatalf("tap: %+v", got)
	}

	args := at(180)
	var out status
	callTool(t, cs, "mygo_long_press", args, &out)
	if got := read(); got.longs != 1 || got.taps != 1 {
		t.Fatalf("long press: %+v", got)
	}
	args = at(180)
	args["hold_ms"] = 100
	callTool(t, cs, "mygo_long_press", args, nil)
	if got := read(); got.longs != 1 || got.taps != 2 {
		t.Fatalf("short press should tap: %+v", got)
	}

	// A finger dragged up over the scroll area pans it down, unlike a mouse drag.
	args = at(100)
	args["to_x"], args["to_y"], args["duration_ms"], args["hold_ms"] = 50, 20, 200, 300
	callTool(t, cs, "mygo_drag", args, nil)
	if got := read(); got.scrollY < 70 || got.scrollY > 80 {
		t.Fatalf("drag scroll: %+v", got.scrollY)
	}

	// Lifting while still moving flings the content on as time advances.
	args = at(100)
	args["to_x"], args["to_y"], args["duration_ms"] = 50, 60, 100
	callTool(t, cs, "mygo_drag", args, nil)
	flung := read().scrollY
	callTool(t, cs, "mygo_advance", map[string]any{"session_id": id, "milliseconds": 300}, nil)
	if got := read().scrollY; got <= flung {
		t.Fatalf("no fling: %v then %v", flung, got)
	}

	// Cancel ends the gesture without a fling or tap.
	before := read()
	args = at(100)
	args["to_x"], args["to_y"], args["duration_ms"], args["cancel"] = 50, 60, 100, true
	callTool(t, cs, "mygo_drag", args, nil)
	if got := read(); got.taps != before.taps {
		t.Fatalf("cancel tapped: %+v", got)
	}

	// Touch tools require a fresh observation and bounded input.
	targetingError(t, cs, "mygo_tap", map[string]any{"session_id": id, "observation_id": args["observation_id"], "x": 50, "y": 100}, "stale_observation")
	for name, bad := range map[string]map[string]any{
		"mygo_long_press": {"hold_ms": 1001},
		"mygo_drag":       {"to_x": 50, "to_y": 20, "duration_ms": -1},
	} {
		in := at(100)
		for k, v := range bad {
			in[k] = v
		}
		toolError(t, cs, name, in)
	}
	in := at(100)
	in["to_x"], in["to_y"], in["duration_ms"] = 50, 9999, 0
	targetingError(t, cs, "mygo_drag", in, "out_of_bounds")
}

func TestSetViewport(t *testing.T) {
	var st touchState
	s := testService(t, touchFixture(&st), demoFixture("other", 1))
	cs := testClient(t, s)
	id := s.sessions[0].id
	obs := inspect(t, cs, id)

	var info viewportInfo
	callTool(t, cs, "mygo_set_viewport", map[string]any{"session_id": id, "width": 390, "height": 844, "scale": 2, "inset_top": 47, "inset_bottom": 34}, &info)
	if info.ContentWidth != 390 || info.ContentHeight != 844 || info.Scale != 2 {
		t.Fatalf("geometry: %+v", info)
	}
	if got := st.safe.Peek(); got != (ui.Insets{Top: 47, Bottom: 34}) {
		t.Fatalf("safe area: %v", got)
	}
	targetingError(t, cs, "mygo_tap", map[string]any{"session_id": id, "observation_id": obs.ObservationID, "x": 10, "y": 10}, "stale_observation")

	shot := inspect(t, cs, id)
	if shot.ContentWidth != 390 || shot.ImageWidth != 780 || shot.ImageHeight != 1688 {
		t.Fatalf("observation after resize: %+v", shot)
	}
	var list struct{ Sessions []sessionInfo }
	callTool(t, cs, "mygo_sessions", struct{}{}, &list)
	if list.Sessions[0].Width != 390 || list.Sessions[0].Scale != 2 {
		t.Fatalf("session info: %+v", list.Sessions[0])
	}
	// Taps map through the new geometry, and later calls reset the insets.
	callTool(t, cs, "mygo_set_viewport", map[string]any{"session_id": id, "width": 390, "height": 844}, &info)
	if info.Scale != 2 || st.safe.Peek() != (ui.Insets{}) {
		t.Fatalf("scale kept and insets reset: %+v %v", info, st.safe.Peek())
	}

	for _, bad := range []map[string]any{
		{"width": 0, "height": 100},
		{"width": 5000, "height": 100},
		{"width": 100, "height": 100, "scale": 5},
		{"width": 100, "height": 100, "inset_top": 60, "inset_bottom": 40},
		{"width": 100, "height": 100, "inset_left": -1},
		{"width": 2000, "height": 2000, "scale": 4},
	} {
		bad["session_id"] = id
		toolError(t, cs, "mygo_set_viewport", bad)
	}
	callTool(t, cs, "mygo_set_viewport", map[string]any{"session_id": id, "width": 390, "height": 844}, nil)
}
