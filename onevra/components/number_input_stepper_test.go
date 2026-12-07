package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestNumberInputStepperInnerCorners(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := 5.0
		var hover, pressed s.Color
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			hover, pressed = s.Palette.SurfaceHover, s.Palette.SurfacePressed
			NumberInput(&value, 0, 10, 1).Label("Amount")
		}, 200, 80)
		for _, label := range []string{"Amount Increase", "Amount Decrease"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatal(label)
			}
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Move(x, y)
			for _, down := range []bool{false, true} {
				want := hover
				if down {
					tt.Press(x, y)
					want = pressed
				}
				img := tt.Image()
				// Sample both corners adjacent to the separator, outside the icon.
				py := int(r.Y+r.H) - 2
				if label == "Amount Decrease" {
					py = int(r.Y) + 1
				}
				for _, px := range []int{int(r.X) + 1, int(r.X+r.W) - 2} {
					// TODO(mygo 1.0): .RGBAAt is not in 1.0: see docs/ui/migration.md
					got := img.RGBAAt(px, py)
					if got.R != want.R || got.G != want.G || got.B != want.B {
						t.Fatalf("%v %s pressed=%t: inner corner %v, want %v", dark, label, down, got, want)
					}
				}
			}
			tt.Release(x, y)
		}
	}
}
