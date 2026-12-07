package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestRadioSelect(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := false
		if dark {
			mode = true
		}
		selected := ui.NewSignal("a")
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			Radio(selected, "a", "Alpha")
			Radio(selected, "b", "Beta")
		}, 300, 100)
		if err := tt.Click("Beta"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != "b" {
			t.Errorf("dark=%v: selected=%q, want b", dark, selected.Peek())
		}
		// Clicking the chosen one keeps it.
		if err := tt.Click("Beta"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != "b" {
			t.Errorf("dark=%v: selected=%q, want b", dark, selected.Peek())
		}
		if err := tt.Click("Alpha"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != "a" {
			t.Errorf("dark=%v: selected=%q, want a", dark, selected.Peek())
		}
	}
}

func TestRadioKeyboard(t *testing.T) {
	selected := ui.NewSignal("a")
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		Radio(selected, "a", "Alpha")
		Radio(selected, "b", "Beta")
	}, 300, 100)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if selected.Peek() != "b" {
		t.Errorf("Space did not choose the focused radio, selected=%q", selected.Peek())
	}
}
