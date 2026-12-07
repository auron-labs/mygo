package components

import (
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestNativeSelect(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, disabled := range []bool{false, true} {
			choice, changes := ui.NewSignal(1), 0
			options := []NativeSelectOption[int]{{1, "Small", false}, {2, "Large", false}, {3, "Unavailable", true}}
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				ui.Column().Disabled(disabled).Children(func() {
					NativeSelect(choice, options).OnChange(func() { changes++ }).Trigger.Label("Size")
				})
			}, 280, 200)
			if err := tt.Click("Size"); err != nil {
				t.Fatal(err)
			}
			if disabled {
				if len(tt.Menu()) != 0 {
					t.Fatal("disabled menu opened")
				}
				continue
			}
			if !slices.Equal(tt.Menu(), []string{"Small", "Large", "Unavailable"}) {
				t.Fatal(tt.Menu())
			}
			if err := tt.ChooseMenuItem("Small"); err != nil {
				t.Fatal(err)
			}
			if changes != 0 {
				t.Fatal("same value reported change")
			}
			tt.Key(0, ui.KeyDown)
			if err := tt.ChooseMenuItem("Large"); err != nil {
				t.Fatal(err)
			}
			if choice.Peek() != 2 || changes != 1 || !tt.HasText("Large") {
				t.Fatalf("choice=%d changes=%d", choice.Peek(), changes)
			}
			tt.Key(0, ui.KeyDown)
			_ = tt.ChooseMenuItem("Unavailable")
			if choice.Peek() != 2 || changes != 1 {
				t.Fatal("disabled option changed selection")
			}
			tt.CloseMenu()
			_ = tt.Click("Size")
			tt.CloseMenu()
			if changes != 1 {
				t.Fatal("dismissal changed selection")
			}
		}
	}
}

func TestNativeSelectEmpty(t *testing.T) {
	choice := ui.NewSignal("unknown")
	tt := ui.NewTester(func() {
		NativeSelect(choice, []NativeSelectOption[string]{}).Trigger.Label("Empty")
	}, 200, 100)
	if err := tt.Click("Empty"); err != nil {
		t.Fatal(err)
	}
	if len(tt.Menu()) != 0 || choice.Peek() != "unknown" {
		t.Fatal("empty select changed")
	}
}
