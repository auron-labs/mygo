package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestToggleButton(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, disabled := range []bool{false, true} {
			on, changes := ui.NewSignal(false), 0
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				ui.Column().Disabled(disabled).Children(func() {
					ToggleButton(on, "Bold").OnChange(func() { changes++ })
				})
			}, 300, 100)
			_ = tt.Click("Bold")
			if on.Peek() != !disabled {
				t.Fatalf("click: on=%v disabled=%v", on.Peek(), disabled)
			}
			_ = tt.Click("Bold")
			if on.Peek() {
				t.Fatal("second click did not turn off")
			}
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeySpace)
			if on.Peek() != !disabled {
				t.Fatalf("Space: on=%v disabled=%v", on.Peek(), disabled)
			}
			want := 3
			if disabled {
				want = 0
			}
			if changes != want {
				t.Fatalf("changes=%d want=%d", changes, want)
			}
		}
	}
}
