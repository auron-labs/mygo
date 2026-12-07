package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestNumberInputStepperInnerCorners(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := ui.NewSignal(5.0)
		th := theme.Palette(dark)
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(th)
			NumberInput(value, 0, 10, 1).Label("Amount")
		}, 200, 80)
		for _, label := range []string{"Amount Increase", "Amount Decrease"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatal(label)
			}
			at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			tt.MoveTo(at)
			for _, down := range []bool{false, true} {
				want := th.SurfaceHover
				if down {
					tt.Press(at, 0)
					want = th.SurfacePressed
				}
				img := tt.Image()
				// Sample both corners adjacent to the separator, outside the icon.
				py := int(r.Y+r.H) - 2
				if label == "Amount Decrease" {
					py = int(r.Y) + 1
				}
				for _, px := range []int{int(r.X) + 1, int(r.X+r.W) - 2} {
					got := img.RGBAAt(px, py)
					if got.R != want.R || got.G != want.G || got.B != want.B {
						t.Fatalf("%v %s pressed=%t: inner corner %v, want %v", dark, label, down, got, want)
					}
				}
			}
			tt.Release(at)
		}
	}
}
