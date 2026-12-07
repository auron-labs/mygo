package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestNumberInputOptionalControls(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := ui.NewSignal(.2)
		disabled := ui.NewSignal(false)
		options := ui.NewSignal(NumberInputOptions{HideStepper: true})
		var unit float32
		changes := 0
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			unit = ui.Untrack(func() float32 { return c.Theme().Space(.25) })
			ui.Column().Disabled(disabled).Children(func() {
				ui.Dynamic(func() {
					NumberInput(value, -1, 1, .1, options.Get()).Label("Amount").OnChange(func() { changes++ })
				})
			})
		}, 300, 100)
		for _, label := range []string{"Adjust Amount", "Amount Increase", "Amount Decrease"} {
			if _, ok := tt.Find(label); ok {
				t.Fatalf("default shows %s", label)
			}
		}
		options.Set(NumberInputOptions{HideStepper: true, LeadingText: "X", LeadingIcon: lucide.MoveHorizontal()})
		tt.Frame()
		drag := func(delta float32) {
			t.Helper()
			r, ok := tt.Find("Adjust Amount")
			if !ok {
				t.Fatal("missing drag handle")
			}
			from := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			to := ui.Point{X: from.X + delta*unit, Y: from.Y}
			tt.Press(from, 0)
			tt.MoveTo(to)
			tt.Release(to)
		}
		drag(1)
		if got := value.Peek(); got != .3 || changes != 1 {
			t.Fatalf("decimal scrub: %v (%d changes)", got, changes)
		}
		tt.Key(0, ui.KeyRight)
		if got := value.Peek(); got != .4 {
			t.Fatal("keyboard step", got)
		}
		tt.Key(0, ui.KeyHome)
		if got := value.Peek(); got != -1 {
			t.Fatal("Home", got)
		}
		tt.Key(0, ui.KeyEnd)
		if got := value.Peek(); got != 1 {
			t.Fatal("End", got)
		}
		before := changes
		drag(100)
		if got := value.Peek(); got != 1 || changes != before {
			t.Fatal("upper bound reported a change")
		}
		drag(-100)
		if got := value.Peek(); got != -1 {
			t.Fatal("lower clamp", got)
		}
		// An external update starts the next drag at the new value.
		value.Set(.5)
		tt.Frame()
		drag(1)
		if got := value.Peek(); got != .6 {
			t.Fatal("external value", got)
		}
		disabled.Set(true)
		tt.Frame()
		before = changes
		drag(2)
		tt.Key(0, ui.KeyHome)
		if got := value.Peek(); got != .6 || changes != before {
			t.Fatal("disabled scrub")
		}
		disabled.Set(false)
		options.Set(NumberInputOptions{})
		tt.Frame()
		if _, ok := tt.Find("Adjust Amount"); ok {
			t.Fatal("removed prefix still interactive")
		}
		if err := tt.Click("Amount Increase"); err != nil {
			t.Fatal(err)
		}
		if got := value.Peek(); got != .7 {
			t.Fatal("optional stepper", got)
		}
	}
}

// A finger drags the scrub grip on a phone's touch screen, and the raw touches
// a Linux or Windows touchscreen sends scrub with it. A touchpad's scrolling,
// which reports no touches, scrubs nothing.
func TestNumberInputFingerScrub(t *testing.T) {
	value := ui.NewSignal(.2)
	var unit float32
	changed := false
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.Palette(false))
		unit = ui.Untrack(func() float32 { return c.Theme().Space(.25) })
		NumberInput(value, -1, 1, .1, NumberInputOptions{LeadingText: "X", LeadingIcon: lucide.MoveHorizontal(), HideStepper: true}).
			Label("Amount").OnChange(func() { changed = true })
	}, 300, 100)
	tt.Frame()
	r, ok := tt.Find("Adjust Amount")
	if !ok {
		t.Fatal("missing drag handle")
	}
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	along := func(dx float32) ui.Point { return ui.Point{X: at.X + dx*unit, Y: at.Y} }
	tt.FingerDown(at)
	tt.FingerMove(along(3))
	tt.FingerUp(along(3))
	if got := value.Peek(); got != .5 {
		t.Fatalf("finger scrub set %v, want 0.5", got)
	}
	if !changed {
		t.Fatal("finger scrub reported no change")
	}
	changed = false
	tt.Scroll(at, -3*unit, 0)
	if got := value.Peek(); got != .5 || changed {
		t.Fatalf("touchpad scroll set %v (changed %v), want no change", got, changed)
	}
	value.Set(-.5)
	tt.Frame()
	tt.Touch(1, ui.TouchBegan, at)
	tt.Frame()
	tt.Touch(1, ui.TouchMoved, along(10))
	tt.Frame()
	tt.Touch(1, ui.TouchEnded, along(10))
	if got := value.Peek(); got != .5 {
		t.Fatalf("touchscreen scrub set %v, want 0.5", got)
	}
	if !changed {
		t.Fatal("touchscreen scrub reported no change")
	}
}
