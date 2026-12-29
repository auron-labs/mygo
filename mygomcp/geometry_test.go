package mygomcp

import (
	"testing"

	"github.com/auron-labs/mygo/devices"
	"github.com/auron-labs/mygo/ui"
)

func TestDeviceGeometry(t *testing.T) {
	pixel, err := devices.Find("Pixel 9")
	if err != nil {
		t.Fatal(err)
	}
	bare, err := pixel.Screen()
	if err != nil {
		t.Fatal(err)
	}
	keyboard, err := pixel.Screen(devices.Keyboard)
	if err != nil {
		t.Fatal(err)
	}
	var st touchState
	f := touchFixture(&st)
	f.Width, f.Height, f.Scale, f.Device = 0, 0, 0, "Pixel 9"
	s := testService(t, f)
	cs := testClient(t, s)
	id := s.sessions[0].id
	safe := func(in devices.Insets) ui.Insets { return ui.Insets(in) }

	shot := inspect(t, cs, id)
	if shot.ContentWidth != bare.Width || shot.ContentHeight != bare.Height || shot.Scale != pixel.Scale {
		t.Fatalf("device fixture: %v x %v at %v", shot.ContentWidth, shot.ContentHeight, shot.Scale)
	}
	if got := st.safe.Peek(); got != safe(bare.Insets) {
		t.Fatalf("safe area: %v", got)
	}

	callTool(t, cs, "mygo_set_viewport", map[string]any{"session_id": id, "device": "pixel 9", "states": []string{"keyboard"}}, nil)
	if got := st.safe.Peek(); got != safe(keyboard.Insets) {
		t.Fatalf("with the keyboard: %v", got)
	}

	var info viewportInfo
	callTool(t, cs, "mygo_set_viewport", map[string]any{"session_id": id, "device": "iPhone 17", "text_scale": 2, "dark": true}, &info)
	if info.Device != "iPhone 17" || info.ContentWidth != 402 {
		t.Fatalf("named device: %+v", info)
	}

	for _, bad := range []map[string]any{
		{"device": "iPhone 1"},
		{"device": "iPhone 17", "width": 100, "height": 100},
		{"device": "iPhone 17", "inset_top": 10},
		// Seeded from published values, which give no keyboard.
		{"device": "iPhone 17", "states": []string{"keyboard"}},
		{"states": []string{"tabBar"}, "width": 100, "height": 100},
		{"device": "Pixel 9", "text_scale": 9},
		{},
	} {
		bad["session_id"] = id
		toolError(t, cs, "mygo_set_viewport", bad)
	}
}
