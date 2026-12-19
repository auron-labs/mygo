package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestNumberInput(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := ui.NewSignal(0.2)
		disabled := ui.NewSignal(false)
		changes := 0
		var control *NumberInputControl
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(theme.Palette(dark))
			ui.Column().Disabled(disabled).Children(func() {
				control = NumberInput(value, -1, 1, 0.1).Label("Amount").OnChange(func() { changes++ })
				Button("Outside", ButtonOutline)
			})
		}, 300, 120)
		click := func(label string) {
			t.Helper()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		draft := func() string {
			info, _ := tt.AccessNamed("Amount")
			return info.Value
		}
		selectAll := func() {
			control.input.SetTextSelection(0, 100)
			tt.Frame()
		}
		click("Amount Increase")
		if got := value.Peek(); got != 0.3 || changes != 1 {
			t.Fatalf("increase: %v, changes %d", got, changes)
		}
		click("Amount Decrease")
		if got := value.Peek(); got != 0.2 {
			up, _ := tt.Find("Amount Increase")
			down, _ := tt.Find("Amount Decrease")
			t.Fatalf("value %v; up=%v down=%v", got, up, down)
		}
		click("Amount")
		tt.Key(0, ui.KeyUp)
		if got := value.Peek(); got != 0.3 {
			t.Fatal(got)
		}
		tt.Key(0, ui.KeyDown)
		if got := value.Peek(); got != 0.2 {
			t.Fatal(got)
		}
		selectAll()
		tt.Type("-")
		if got := value.Peek(); got != 0.2 {
			t.Fatal("partial input changed value")
		}
		tt.Type("0.7")
		if got := value.Peek(); got != -0.7 {
			t.Fatalf("typed %v", got)
		}
		selectAll()
		tt.Type("99")
		if got := value.Peek(); got != -0.7 {
			t.Fatal("out-of-range input changed value")
		}
		tt.Key(0, ui.KeyEnter)
		if got := draft(); got != "-0.7" {
			t.Fatalf("Enter did not restore value: %q", got)
		}
		selectAll()
		tt.Type("invalid")
		click("Outside")
		if got := draft(); got != "-0.7" {
			t.Fatal("blur did not restore value")
		}
		click("Amount")
		value.Set(0.95)
		tt.Frame()
		if got := draft(); got != "0.95" {
			t.Fatal("external update not displayed")
		}
		click("Amount Increase")
		if got := value.Peek(); got != 1 {
			t.Fatal("upper clamp", got)
		}
		before := changes
		click("Amount Increase")
		if changes != before {
			t.Fatal("bound reported change")
		}
		value.Set(-1)
		tt.Frame()
		click("Amount Decrease")
		if got := value.Peek(); got != -1 {
			t.Fatal("lower clamp")
		}
		disabled.Set(true)
		tt.Frame()
		click("Amount Increase")
		click("Amount")
		tt.Key(0, ui.KeyUp)
		tt.Type("0")
		if got := value.Peek(); got != -1 {
			t.Fatal("disabled changed")
		}
		input, _ := tt.Find("Amount")
		up, _ := tt.Find("Amount Increase")
		down, _ := tt.Find("Amount Decrease")
		if up.Y-1 != input.Y || down.Y+down.H+1 != input.Y+input.H || up.H != down.H {
			t.Fatalf("stepper must match text field height: %v %v %v", input, up, down)
		}
		if up.X+up.W != input.X+input.W-1 || down.X+down.W != input.X+input.W-1 {
			t.Fatalf("stepper must sit inside the editor's right border: %v %v %v", input, up, down)
		}
		if up.X <= input.X || up.Y >= down.Y || up.X != down.X || up.H <= 0 || down.H <= 0 {
			t.Fatalf("layout: %v %v %v", input, up, down)
		}
	}
}

func TestNumberInputClampAndIsolation(t *testing.T) {
	a, b := ui.NewSignal(20.0), ui.NewSignal(0.0)
	var changed bool
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			NumberInput(a, 0, 10, 1).Label("A").OnChange(func() { changed = true })
			NumberInput(b, 0, 10, 1).Label("B")
		})
	}, 300, 120)
	if a.Peek() != 10 || changed {
		t.Fatal("initial clamp")
	}
	if err := tt.Click("B Increase"); err != nil {
		t.Fatal(err)
	}
	if b.Peek() != 1 || a.Peek() != 10 {
		t.Fatal("state isolation")
	}
}

func TestNumberInputSuffix(t *testing.T) {
	value := ui.NewSignal(50.0)
	var control *NumberInputControl
	tt := ui.NewTester(func() {
		control = NumberInput(value, 0, 100, 5, NumberInputOptions{Suffix: " %"}).Label("Opacity")
	}, 300, 80)
	text := func() string {
		info, _ := tt.AccessNamed("Opacity")
		return info.Value
	}
	if got := text(); got != "50 %" {
		t.Fatalf("shown %q", got)
	}
	if err := tt.Click("Opacity Increase"); err != nil {
		t.Fatal(err)
	}
	if got := value.Peek(); got != 55 || text() != "55 %" {
		t.Fatalf("stepper: %v %q", got, text())
	}
	if err := tt.Click("Opacity"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if got := value.Peek(); got != 50 || text() != "50 %" {
		t.Fatalf("arrow: %v %q", got, text())
	}
	for _, c := range []struct {
		typed string
		want  float64
	}{{"12%", 12}, {"30 %", 30}, {"40", 40}} {
		typed, want := c.typed, c.want
		control.input.SetTextSelection(0, 100)
		tt.Frame()
		tt.Type(typed)
		if got := value.Peek(); got != want {
			t.Fatalf("typed %q: %v", typed, got)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if text() != "40 %" {
		t.Fatalf("after enter %q", text())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatal(u)
	}
}
