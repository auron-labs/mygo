package components

import (
	"fmt"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestScaledControlCoordinates(t *testing.T) {
	for _, scale := range []float32{.75, 1.5} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			low, high := 20.0, 80.0
			color := s.RGB(255, 0, 0)
			size := float32(100)
			tt := ui.NewTester(func() {
				// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Column().Style(s.Width(300), s.Gap(12)).Scale(scale, scale).TransformOrigin(0, 0).Children(func() {
					Slider(&low, 0, 100, SliderOptions{Range: &high, Step: 10}).Label("Price").Width(240)
					Split(&size, nil, nil).Size(300, 100)
					ColorView(&color)
				})
			}, 500, 950)
			r, _ := tt.Find("Price")
			tt.ClickAt(r.X+r.W*.35, r.Y+r.H/2)
			if low != 30 || high != 80 {
				t.Fatalf("scaled range = %v, %v", low, high)
			}
			// The handle over the line takes the press and focuses it.
			r, _ = tt.Find("Divider")
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			tt.Key(0, ui.KeyEnd)
			if size != 259 {
				t.Fatalf("scaled split maximum = %v", size)
			}
			r, _ = tt.Find("Saturation and brightness")
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			want := s.RGB(128, 64, 64)
			near := func(a, b uint8) bool { return max(int(a)-int(b), int(b)-int(a)) <= 1 }
			if !near(color.R, want.R) || !near(color.G, want.G) || !near(color.B, want.B) {
				t.Fatalf("scaled color midpoint = %v, want %v", color, want)
			}
		})
	}
}

func TestScaledTabsUnderline(t *testing.T) {
	for _, dark := range []bool{false, true} {
		selected := 0
		var list ui.Rect
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Column().Scale(1.5, 1.5).TransformOrigin(0, 0).Children(func() {
				parts := Tabs(&selected, TabsUnderline, "General", "Appearance")
				list = parts.List.Bounds()
			})
		}, 500, 130)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		if err := tt.Click("Appearance"); err != nil {
			t.Fatal(err)
		}
		tt.Move(490, 120)
		tt.Frame()
		r, ok := tt.Find("Appearance")
		if !ok {
			t.Fatal("selected tab is missing")
		}
		accent := theme.Palette(dark).Accent
		img := tt.Image()
		x, bottom := int(r.X+r.W/2), int(list.Y+list.H)
		// The three-pixel underline can start between pixel rows.
		found := false
		for y := bottom - 3; y <= bottom; y++ {
			// TODO(mygo 1.0): .RGBAAt is not in 1.0: see docs/ui/migration.md
			p := img.RGBAAt(x, y)
			found = found || p.R == accent.R && p.G == accent.G && p.B == accent.B
		}
		if !found {
			t.Fatalf("no accent underline below transformed tab at x=%d, y=%d", x, bottom)
		}
	}
}
