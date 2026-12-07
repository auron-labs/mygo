package gesture

import (
	"math"
	"testing"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Tests run off the main thread, so devices come from Precise as they do
// outside macOS.
func TestClassify(t *testing.T) {
	scroll := func(dx, dy float32, mods ui.Modifiers, precise bool) Event {
		return Classify(ui.ScrollEvent{X: 10, Y: 20, DX: dx, DY: dy, Mods: mods, Precise: precise})
	}
	if e := scroll(0, -120, 0, false); e.Kind != Zoom || e.Device != Wheel || e.Pinch || math.Abs(e.Scale-1.5) > 1e-9 || e.X != 10 || e.Y != 20 {
		t.Fatalf("wheel = %+v, want ×1.5 zoom", e)
	}
	if e := scroll(0, 48, ui.Ctrl, true); e.Kind != Zoom || !e.Pinch || math.Abs(e.Scale-1/1.5) > 1e-9 {
		t.Fatalf("touchpad Control-scroll = %+v, want ÷1.5 pinch zoom", e)
	}
	if e := scroll(0, -120, ui.Super, false); e.Kind != Zoom || e.Pinch {
		t.Fatalf("Command-wheel = %+v, want a wheel zoom", e)
	}
	if e := scroll(12, -30, 0, true); e.Kind != Pan || e.Device != Touchpad || e.DX != -12 || e.DY != 30 {
		t.Fatalf("touchpad scroll = %+v, want a pan", e)
	}
	if e := scroll(40, 0, ui.Shift, false); e.Kind != Pan || e.DX != -40 || e.DY != 0 {
		t.Fatalf("sideways wheel = %+v, want a pan across", e)
	}
	if e, ok := ClassifyPinch(ui.Pinch{X: 10, Y: 20, Scale: 1.25}); !ok || e.Kind != Zoom || e.Device != Touchpad || !e.Pinch || math.Abs(e.Scale-1.25) > 1e-6 || e.X != 10 {
		t.Fatalf("pinch = %+v, want a ×1.25 pinch zoom", e)
	}
	if _, ok := ClassifyPinch(ui.Pinch{}); ok {
		t.Fatal("a pinch without scale was classified")
	}
}

func TestHandleRoutesInput(t *testing.T) {
	var nav Navigation
	var got []Event
	clicks := 0
	tt := ui.NewTester(func() {
		nav.Handle(ui.Box().Style(s.Width(200), s.Height(200)).Label("Canvas"), func(e Event) { got = append(got, e) }).
			OnPointer(func(ui.PointerEvent) { clicks++ })
	}, 200, 200)
	tt.Frame()
	tt.Wheel(ui.Point{X: 50, Y: 60}, 0, -120, false, 0)
	tt.Pinch(ui.Point{X: 70, Y: 80}, 2)
	if len(got) != 2 || got[1].Kind != Zoom || !got[1].Pinch || got[1].Scale != 2 || got[1].X != 70 || got[1].Y != 80 {
		t.Fatalf("pinch delivered %+v", got)
	}
	if got[0].Kind != Zoom || got[0].Pinch || got[0].X != 50 || got[0].Y != 60 {
		t.Fatalf("scroll delivered %+v", got)
	}
	if err := tt.Click("Canvas"); err != nil {
		t.Fatal(err)
	}
	if clicks == 0 || len(got) != 2 {
		t.Fatal("pointer input did not reach the other handler")
	}
}
