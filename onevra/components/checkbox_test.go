package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestCheckboxToggle(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := false
		if dark {
			mode = true
		}
		checked := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			Checkbox(checked, "Agree")
		}, 300, 100)
		if err := tt.Click("Agree"); err != nil {
			t.Fatal(err)
		}
		if !checked.Peek() {
			t.Errorf("dark=%v: click did not check", dark)
		}
		if err := tt.Click("Agree"); err != nil {
			t.Fatal(err)
		}
		if checked.Peek() {
			t.Errorf("dark=%v: click did not uncheck", dark)
		}
	}
}

func TestCheckboxKeyboard(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		Checkbox(checked, "Agree")
	}, 300, 100)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !checked.Peek() {
		t.Error("Space did not toggle the focused check box")
	}
}
