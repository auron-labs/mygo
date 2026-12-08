package shaders

import (
	"image"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// The background watches clicks without taking them: content inside still
// gets its click, and the background records a ripple where nothing else
// takes the press.
func TestRippleWithoutTakingClicks(t *testing.T) {
	var s *state
	var c *ui.Context
	clicks := 0
	tt := ui.NewTester(func() {
		theme.Apply()
		c = ui.Current()
		bg := SignalField(Options{})
		s = states[bg]
		bg.Children(func() {
			ui.Column().Style(style.Padding(40)).Children(func() {
				components.Button("Start", components.ButtonPrimary).OnClick(func() { clicks++ })
			})
		})
	}, 400, 300)
	if err := tt.Click("Start"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("content got %d clicks", clicks)
	}
	tt.ClickAt(ui.Point{X: 300, Y: 250})
	if live := s.liveRipples(c.Now()); live != 1 {
		t.Fatalf("%d live ripples, want 1", live)
	}
	if r := s.ripples[0]; r.x != 300 || r.y != 250 {
		t.Fatalf("ripple at %v, %v", r.x, r.y)
	}
	tt.Advance(rippleLife)
	if live := s.liveRipples(c.Now()); live != 0 {
		t.Fatalf("%d ripples outlived their life", live)
	}
}

// Content taking its own input, such as a Honeycomb, hides its presses from
// the background, and reports them with Ripple.
func TestRippleForContentTakingItsInput(t *testing.T) {
	var s *state
	var c *ui.Context
	selected := ui.NewSignal("a")
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 8, 8)))
	tt := ui.NewTester(func() {
		theme.Apply()
		c = ui.Current()
		bg := SignalField(Options{})
		s = states[bg]
		bg.Children(func() {
			ui.Column().Style(style.Width(300)).Children(func() {
				components.Honeycomb(components.HoneycombOptions{
					Items:    components.NewHoneycombItems(components.HoneycombItem{ID: "a", Label: "A", Image: bitmap}, components.HoneycombItem{ID: "b", Label: "B", Image: bitmap}),
					Selected: selected,
					OnPress:  func() { Ripple(bg) },
				})
			})
		})
	}, 400, 300)
	tt.Frame()
	r, ok := tt.Find("B")
	if !ok {
		t.Fatal("no item B")
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	// The honeycomb follows the pointer over itself, so the background learns
	// where the pointer is from where it passes outside it.
	at := ui.Point{X: 380, Y: 20}
	tt.MoveTo(at)
	tt.ClickAt(ui.Point{X: x, Y: y})
	if selected.Peek() != "b" {
		t.Fatalf("honeycomb chose %q", selected.Peek())
	}
	if live := s.liveRipples(c.Now()); live != 1 {
		t.Fatalf("%d live ripples, want 1", live)
	}
	if r := s.ripples[0]; r.x != at.X || r.y != at.Y {
		t.Fatalf("ripple at %v, %v, want %v, %v", r.x, r.y, at.X, at.Y)
	}
}

func TestRipplesReplaceTheOldest(t *testing.T) {
	var s state
	now := time.Unix(100, 0)
	for i := range MaxRipples + 2 {
		s.press(float32(i), 0, now)
	}
	if live := s.liveRipples(now); live != MaxRipples {
		t.Fatalf("%d live ripples", live)
	}
	if s.ripples[0].x != MaxRipples || s.ripples[1].x != MaxRipples+1 || s.ripples[2].x != 2 {
		t.Fatal("new ripples did not replace the oldest")
	}
}

func TestInertAndReducedMotionSkipRipples(t *testing.T) {
	for _, tc := range []struct {
		name   string
		o      Options
		reduce bool
	}{{"inert", Options{Inert: true}, false}, {"reduce motion", Options{}, true}} {
		t.Run(tc.name, func(t *testing.T) {
			var s *state
			var c *ui.Context
			tt := ui.NewTester(func() {
				c = ui.Current()
				bg := SignalField(tc.o)
				s = states[bg]
			}, 200, 200)
			tt.SetPreferences(ui.Preferences{ReduceMotion: tc.reduce})
			tt.ClickAt(ui.Point{X: 100, Y: 100})
			if live := s.liveRipples(c.Now()); live != 0 {
				t.Fatalf("%d ripples", live)
			}
		})
	}
}
