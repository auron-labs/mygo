package components

import (
	"bytes"
	"image/color"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestSwitchToggle(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := false
		if dark {
			mode = true
		}
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			Switch(on, "Wi-Fi")
		}, 300, 100)
		// Find returns the switch track first: it is built and labeled
		// before the text. Click its center.
		r, ok := tt.Find("Wi-Fi")
		if !ok {
			t.Fatal("switch not found")
		}
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if !on.Peek() {
			t.Errorf("dark=%v: click did not turn on", dark)
		}
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if on.Peek() {
			t.Errorf("dark=%v: click did not turn off", dark)
		}
	}
}

// OnColor colors an on track, with plain colors and theme tokens alike;
// without it the track keeps the theme's accent.
func TestSwitchOnColor(t *testing.T) {
	pal := theme.LightPalette()
	for _, tc := range []struct {
		name    string
		options []SwitchOptions
		want    s.Color
	}{
		{"default", nil, pal.Accent},
		{"zero option", []SwitchOptions{{}}, pal.Accent},
		{"rgb", []SwitchOptions{{OnColor: s.RGB(0x05, 0x96, 0x69)}}, s.RGB(0x05, 0x96, 0x69)},
		{"palette", []SwitchOptions{{OnColor: s.Palette.Success}}, pal.Success},
	} {
		on := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(theme.LightPalette())
			Switch(on, "Wi-Fi", tc.options...)
		}, 200, 100)
		tt.Advance(time.Second)
		r, ok := tt.Find("Wi-Fi")
		if !ok {
			t.Fatalf("%s: switch not found", tc.name)
		}
		// On, the knob is at the right: the left of the track shows its color.
		got := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
		want := color.RGBA{R: tc.want.R, G: tc.want.G, B: tc.want.B, A: tc.want.A}
		if got != want {
			t.Errorf("%s: track = %v, want %v", tc.name, got, want)
		}
	}
}

func TestSwitchKeyboard(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		Switch(on, "Wi-Fi")
	}, 300, 100)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !on.Peek() {
		t.Error("Space did not toggle the focused switch")
	}
}

func TestSwitchHiddenLabel(t *testing.T) {
	on := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Switch(on, "Smart notifications", SwitchOptions{HideLabel: true})
	}, 300, 100)
	if len(tt.Texts()) != 1 {
		t.Fatalf("expected only accessible label, got %v", tt.Texts())
	}
	if err := tt.Click("Smart notifications"); err != nil {
		t.Fatal(err)
	}
	if !on.Peek() {
		t.Fatal("named switch did not toggle")
	}
	tt.Key(0, ui.KeySpace)
	if on.Peek() {
		t.Fatal("keyboard did not toggle hidden-label switch")
	}
}

func TestSwitchDrag(t *testing.T) {
	for _, compact := range []bool{false, true} {
		for _, tc := range []struct {
			name    string
			on      bool
			dx, end float32 // pointer travel, then the release's offset from the track
			want    bool
		}{
			{"drag on", false, 14, 0, true},
			{"drag off", true, -14, 0, false},
			{"short drag stays", false, 4, 0, false},
			{"drag back stays", true, -4, 0, true},
			{"release outside", false, 14, 60, true},
			{"jitter clicks", false, 2, 0, true},
		} {
			on := ui.NewSignal(tc.on)
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Padding(30)).Children(func() {
					Switch(on, "Wi-Fi", SwitchOptions{Compact: compact})
				})
			}, 300, 100)
			r, _ := tt.Find("Wi-Fi")
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			for i := float32(1); i <= 4; i++ {
				tt.MoveTo(ui.Point{X: x + tc.dx*i/4, Y: y})
			}
			tt.MoveTo(ui.Point{X: x + tc.dx, Y: y + tc.end})
			tt.Release(ui.Point{X: x + tc.dx, Y: y + tc.end})
			tt.Frame()
			if on.Peek() != tc.want {
				t.Errorf("compact=%v %s: on = %v, want %v", compact, tc.name, on.Peek(), tc.want)
			}
		}
	}
}

func TestSwitchCompactSize(t *testing.T) {
	var sizes [2]ui.Rect
	for i, compact := range []bool{false, true} {
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			Switch(on, "Wi-Fi", SwitchOptions{Compact: compact})
		}, 300, 100)
		sizes[i], _ = tt.Find("Wi-Fi")
		if err := tt.Click("Wi-Fi"); err != nil || !on.Peek() {
			t.Fatalf("compact=%v: click did not toggle", compact)
		}
	}
	if sizes[1].W >= sizes[0].W || sizes[1].H >= sizes[0].H {
		t.Fatalf("compact switch %v is not smaller than %v", sizes[1], sizes[0])
	}
}

func TestSwitchPressRevealsGlass(t *testing.T) {
	for _, dark := range []bool{false, true} {
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Padding(30)).Children(func() {
				Switch(on, "Wi-Fi")
			})
		}, 300, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetDark(dark)
		r, _ := tt.Find("Wi-Fi")
		x, y := r.X+r.W/2, r.Y+r.H/2
		rest := bytes.Clone(tt.Image().Pix)
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.Advance(switchTap / 2)
		if !bytes.Equal(rest, tt.Image().Pix) {
			t.Fatalf("dark=%v: a tap-length press showed glass", dark)
		}
		tt.Advance(switchTap / 2)
		if bytes.Equal(rest, tt.Image().Pix) {
			t.Fatalf("dark=%v: holding did not reveal glass", dark)
		}
		// Leaving straight down neither drags nor clicks.
		tt.MoveTo(ui.Point{X: x, Y: y + 60})
		tt.Release(ui.Point{X: x, Y: y + 60})
		tt.Advance(time.Second)
		if on.Peek() || !bytes.Equal(rest, tt.Image().Pix) {
			t.Fatalf("dark=%v: release did not restore the resting appearance", dark)
		}
	}
}

// A tap slides the knob as a programmatic change does, without glass.
func TestSwitchTapSlidesWithoutGlass(t *testing.T) {
	build := func(on *ui.Signal[bool]) *ui.Tester {
		return ui.NewTester(func() {
			ui.Column().Style(s.Padding(30)).Children(func() {
				Switch(on, "Wi-Fi", SwitchOptions{HideLabel: true})
			})
		}, 200, 100)
	}
	tapped, set := ui.NewSignal(false), ui.NewSignal(false)
	tt, ref := build(tapped), build(set)
	r, _ := tt.Find("Wi-Fi")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Advance(switchTap / 2)
	ref.Advance(switchTap / 2)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	set.Set(true)
	ref.Frame()
	if !tapped.Peek() {
		t.Fatal("tap did not toggle")
	}
	for i := range 8 {
		if !bytes.Equal(tt.Image().Pix, ref.Image().Pix) {
			t.Fatalf("frame %d differs from a plain slide", i)
		}
		tt.Advance(40 * time.Millisecond)
		ref.Advance(40 * time.Millisecond)
	}
}

// Letting go of a lifted knob without dragging it does not toggle.
func TestSwitchHeldReleaseKeepsState(t *testing.T) {
	for _, held := range []time.Duration{switchTap, switchTap + switchLift, time.Second} {
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Padding(30)).Children(func() {
				Switch(on, "Wi-Fi", SwitchOptions{HideLabel: true})
			})
		}, 200, 100)
		r, _ := tt.Find("Wi-Fi")
		rest := bytes.Clone(tt.Image().Pix)
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		tt.Advance(held)
		tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if on.Peek() {
			t.Fatalf("held %v: release toggled", held)
		}
		tt.Advance(switchLift)
		if !bytes.Equal(rest, tt.Image().Pix) {
			t.Fatalf("held %v: the lens did not set down in place", held)
		}
	}
}

// After a drag, the lens rides the knob to the nearer side and sets down
// only once it arrives. Only the lens rises 4 DIPs past the track, so the
// background there shows whether it is up.
func TestSwitchLiftsLensAcross(t *testing.T) {
	build := func(on *ui.Signal[bool]) *ui.Tester {
		return ui.NewTester(func() {
			ui.Column().Style(s.Padding(30)).Children(func() {
				Switch(on, "Wi-Fi", SwitchOptions{HideLabel: true})
			})
		}, 200, 100)
	}
	end := ui.NewSignal(true)
	settled := build(end)
	on := ui.NewSignal(false)
	tt := build(on)
	r, _ := tt.Find("Wi-Fi")
	up := func() bool {
		img, y := tt.Image(), int(r.Y-4)
		return img.RGBAAt(int(r.X+r.W-r.H/2), y) != img.RGBAAt(2, y)
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := float32(1); i <= 4; i++ {
		tt.MoveTo(ui.Point{X: x + 2*i, Y: y})
	}
	tt.Release(ui.Point{X: x + 8, Y: y})
	if !on.Peek() {
		t.Fatal("a drag past the middle did not turn on")
	}
	tt.Advance(170 * time.Millisecond)
	if !up() {
		t.Fatal("the lens landed before the knob arrived")
	}
	tt.Advance(time.Second)
	if !bytes.Equal(tt.Image().Pix, settled.Image().Pix) {
		t.Fatal("the lens did not land on the far side")
	}
}

// Only the knob lifts and drags: a press beside it is a click, however
// long, and pointer travel there does not move the knob.
func TestSwitchTrackPressClicks(t *testing.T) {
	for _, start := range []bool{false, true} {
		on := ui.NewSignal(start)
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Padding(30)).Children(func() {
				Switch(on, "Wi-Fi", SwitchOptions{HideLabel: true})
			})
		}, 200, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		r, _ := tt.Find("Wi-Fi")
		// The end of the track away from the knob, moving away from it.
		x, dx := r.X+r.W-3, float32(-6)
		if start {
			x, dx = r.X+3, 6
		}
		rest := bytes.Clone(tt.Image().Pix)
		tt.Press(ui.Point{X: x, Y: r.Y + r.H/2}, 0)
		tt.Advance(time.Second)
		tt.MoveTo(ui.Point{X: x + dx, Y: r.Y + r.H/2})
		if !bytes.Equal(rest, tt.Image().Pix) {
			t.Fatalf("on=%v: pressing beside the knob lifted or moved it", start)
		}
		tt.Release(ui.Point{X: x + dx, Y: r.Y + r.H/2})
		if on.Peek() == start {
			t.Fatalf("on=%v: a long press beside the knob did not toggle", start)
		}
	}
}
