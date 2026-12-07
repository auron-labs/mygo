package components

import (
	"fmt"
	"math"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestSliderModes(t *testing.T) {
	for _, mode := range []bool{false, true} {
		for _, step := range []float64{0, 10} {
			t.Run(fmt.Sprint(mode, "/", step), func(t *testing.T) {
				low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
				changes := 0
				tt := ui.NewTester(func() {
					c := ui.Current()
					c.SetTheme(theme.Palette(mode))
					Slider(low, 0, 100, SliderOptions{Range: high, Step: step}).
						Label("Price").AutoFocus().OnChange(func() { changes++ }).Style(s.Width(240))
				}, 300, 100)
				delta := step
				if delta == 0 {
					delta = 1
				}
				tt.Key(0, ui.KeyRight)
				if low.Peek() != 20+delta || high.Peek() != 80 || changes != 1 {
					t.Fatalf("right: %v %v changes=%d", low.Peek(), high.Peek(), changes)
				}
				tt.Key(0, ui.KeyEnd)
				if low.Peek() != 80 {
					t.Fatalf("minimum crossed maximum: %v", low.Peek())
				}
				tt.Key(0, ui.KeyRight)
				if changes != 2 {
					t.Fatalf("no-op reported a change: %d", changes)
				}
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyLeft)
				if high.Peek() != 80-delta || low.Peek() != 0 {
					t.Fatalf("maximum keyboard: %v %v", low.Peek(), high.Peek())
				}
				tt.Key(0, ui.KeyHome)
				if high.Peek() != 0 {
					t.Fatalf("maximum Home = %v", high.Peek())
				}
				tt.Key(0, ui.KeyEnd)
				if high.Peek() != 100 {
					t.Fatalf("maximum End = %v", high.Peek())
				}
			})
		}
	}
}

func TestSliderRangePointer(t *testing.T) {
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Slider(low, 0, 100, SliderOptions{Range: high, Step: 10}).Label("Price").Style(s.Width(240))
	}, 300, 100)
	r, ok := tt.Find("Price")
	if !ok {
		t.Fatal("range missing")
	}
	tt.Press(ui.Point{X: r.X + r.W*0.35, Y: r.Y + 10}, 0)
	tt.Release(ui.Point{X: r.X + r.W*0.35, Y: r.Y + 10})
	if low.Peek() != 30 || high.Peek() != 80 {
		t.Fatalf("nearest minimum: %v %v", low.Peek(), high.Peek())
	}
	tt.Press(ui.Point{X: r.X + r.W*0.7, Y: r.Y + 10}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W + 50, Y: r.Y + 10})
	tt.Release(ui.Point{X: r.X + r.W + 50, Y: r.Y + 10})
	if low.Peek() != 30 || high.Peek() != 100 {
		t.Fatalf("captured maximum drag: %v %v", low.Peek(), high.Peek())
	}
	knob, ok := tt.Find("Price minimum")
	if !ok {
		t.Fatal("minimum missing")
	}
	tt.Press(ui.Point{X: knob.X + knob.W/2, Y: knob.Y + knob.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X - 50, Y: r.Y + 10})
	tt.Release(ui.Point{X: r.X - 50, Y: r.Y + 10})
	if low.Peek() != 0 || high.Peek() != 100 {
		t.Fatalf("thumb drag: %v %v", low.Peek(), high.Peek())
	}
}

func TestSliderGlassTracksCapturedThumb(t *testing.T) {
	for _, ranged := range []bool{false, true} {
		low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
		var slider *SliderControl
		tt := ui.NewTester(func() {
			opts := SliderOptions{}
			if ranged {
				opts.Range = high
			}
			slider = Slider(low, 0, 100, opts)
			slider.Label("Glass").Style(s.Width(240))
		}, 300, 100)
		r, _ := tt.Find("Glass")
		tt.Press(ui.Point{X: r.X + r.W*0.7, Y: r.Y + 10}, 0)
		active := 0
		if ranged {
			active = 1
		}
		if !slider.held[active].Peek() || slider.held[1-active].Peek() {
			t.Fatalf("range=%v: wrong held thumb: %v %v", ranged, slider.held[0].Peek(), slider.held[1].Peek())
		}
		tt.MoveTo(ui.Point{X: r.X + r.W + 30, Y: r.Y + 10})
		if !slider.held[active].Peek() {
			t.Fatalf("range=%v: glass lost during captured drag", ranged)
		}
		tt.Release(ui.Point{X: r.X + r.W + 30, Y: r.Y + 10})
		if slider.held[0].Peek() || slider.held[1].Peek() {
			t.Fatalf("range=%v: glass stayed held after release", ranged)
		}
	}
}

func TestSliderSteppedSingle(t *testing.T) {
	value := ui.NewSignal(0.1)
	tt := ui.NewTester(func() {
		Slider(value, 0.1, 1, SliderOptions{Step: 0.2}).AutoFocus()
	}, 300, 100)
	tt.Key(0, ui.KeyRight)
	if math.Abs(value.Peek()-0.3) > 1e-12 {
		t.Fatalf("step: %v", value.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if math.Abs(value.Peek()-0.9) > 1e-12 {
		t.Fatalf("nondivisible End: %v", value.Peek())
	}
}

func TestSliderRangeDisabledAndNormalization(t *testing.T) {
	low, high := ui.NewSignal(120.0), ui.NewSignal(-10.0)
	changes := 0
	tt := ui.NewTester(func() {
		ui.Column().Disabled(true).Children(func() {
			Slider(low, 0, 100, SliderOptions{Range: high}).
				Label("Disabled").AutoFocus().OnChange(func() { changes++ }).Style(s.Width(240))
		})
	}, 300, 100)
	tt.Key(0, ui.KeyRight)
	r, _ := tt.Find("Disabled")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 10}, 0)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + 10})
	if low.Peek() != 0 || high.Peek() != 100 || changes != 0 {
		t.Fatalf("disabled/normalization: %v %v %d", low.Peek(), high.Peek(), changes)
	}
}

func TestSliderKeyboard(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := false
		if dark {
			mode = true
		}
		value := ui.NewSignal(50.0)
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			Slider(value, 0, 100).Label("volume").AutoFocus()
		}, 300, 100)
		tt.Key(0, ui.KeyRight)
		if value.Peek() != 51 {
			t.Errorf("dark=%v: Right set %v, want 51", dark, value.Peek())
		}
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, ui.KeyLeft)
		if value.Peek() != 49 {
			t.Errorf("dark=%v: Left twice set %v, want 49", dark, value.Peek())
		}
		tt.Key(0, ui.KeyHome)
		if value.Peek() != 0 {
			t.Errorf("dark=%v: Home set %v, want 0", dark, value.Peek())
		}
		tt.Key(0, ui.KeyEnd)
		if value.Peek() != 100 {
			t.Errorf("dark=%v: End set %v, want 100", dark, value.Peek())
		}
	}
}

func TestSliderDrag(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		Slider(value, 0, 100).Label("volume")
	}, 300, 100)
	r, ok := tt.Find("volume")
	if !ok {
		t.Fatal("slider not found")
	}
	// Drag from the left end to the right end of the slider.
	tt.Press(ui.Point{X: r.X + 4, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	if value.Peek() < 90 {
		t.Errorf("drag set %v, want near 100", value.Peek())
	}
}

// A finger drags a slider on a phone's touch screen, and the raw touches a
// Linux or Windows touchscreen sends drag it too. A touchpad's scrolling,
// which reports no touches, moves nothing.
func TestSliderFingerDrag(t *testing.T) {
	value := ui.NewSignal(20.0)
	changed := false
	var slider *SliderControl
	tt := ui.NewTester(func() {
		slider = Slider(value, 0, 100).OnChange(func() { changed = true })
		slider.Label("volume").Style(s.Width(240))
	}, 300, 100)
	tt.Frame()
	r, ok := tt.Find("volume")
	if !ok {
		t.Fatal("slider not found")
	}
	tt.FingerDown(ui.Point{X: r.X + r.W*0.2, Y: r.Y + r.H/2})
	tt.FingerMove(ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H/2})
	tt.FingerUp(ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H/2})
	if value.Peek() != 50 {
		t.Fatalf("finger drag set %v, want 50", value.Peek())
	}
	if !changed {
		t.Fatal("finger drag reported no change")
	}
	changed, before := false, value.Peek()
	tt.Scroll(ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H/2}, -50, 0)
	if value.Peek() != before || changed {
		t.Fatalf("touchpad scroll set %v (changed %v), want no change", value.Peek(), changed)
	}
	tt.Touch(1, ui.TouchBegan, ui.Point{X: r.X + r.W*0.2, Y: r.Y + r.H/2})
	tt.Frame()
	for _, f := range []float32{0.3, 0.4, 0.5} {
		tt.Touch(1, ui.TouchMoved, ui.Point{X: r.X + r.W*f, Y: r.Y + r.H/2})
		tt.Frame()
	}
	tt.Touch(1, ui.TouchEnded, ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H/2})
	if value.Peek() <= before {
		t.Fatalf("touchscreen drag set %v, want more than %v", value.Peek(), before)
	}
	if !changed {
		t.Fatal("touchscreen drag reported no change")
	}
}

func TestSliderRangeFingerDrag(t *testing.T) {
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Slider(low, 0, 100, SliderOptions{Range: high, Step: 10}).Label("Price").Style(s.Width(240))
	}, 300, 100)
	tt.Frame()
	r, ok := tt.Find("Price")
	if !ok {
		t.Fatal("slider not found")
	}
	knob, ok := tt.Find("Price minimum")
	if !ok {
		t.Fatal("minimum thumb not found")
	}
	tt.FingerDown(ui.Point{X: knob.X + knob.W/2, Y: knob.Y + knob.H/2})
	tt.FingerMove(ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H/2})
	tt.FingerUp(ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H/2})
	if low.Peek() != 50 || high.Peek() != 80 {
		t.Fatalf("finger drag set %v %v, want 50 80", low.Peek(), high.Peek())
	}
	before := high.Peek()
	tt.Touch(1, ui.TouchBegan, ui.Point{X: r.X + r.W*0.85, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Touch(1, ui.TouchMoved, ui.Point{X: r.X + r.W*0.95, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Touch(1, ui.TouchEnded, ui.Point{X: r.X + r.W*0.95, Y: r.Y + r.H/2})
	if high.Peek() <= before || low.Peek() != 50 {
		t.Fatalf("touchscreen drag set %v %v, want the maximum above %v", low.Peek(), high.Peek(), before)
	}
}
