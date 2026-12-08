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
			low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
			color := ui.NewSignal(s.RGB(255, 0, 0))
			size := ui.NewSignal(float32(100))
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Width(300), s.Gap(12), s.Scale(scale), s.Origin(0, 0)).Children(func() {
					Slider(low, 0, 100, SliderOptions{Range: high, Step: 10}).Label("Price").Style(s.Width(240))
					Split(size, nil, nil).Style(s.Width(300), s.Height(100))
					ColorView(color)
				})
			}, 500, 950)
			r, _ := tt.Find("Price")
			tt.ClickAt(ui.Point{X: r.X + r.W*.35, Y: r.Y + r.H/2})
			if low.Peek() != 30 || high.Peek() != 80 {
				t.Fatalf("scaled range = %v, %v", low.Peek(), high.Peek())
			}
			// The handle over the line takes the drag, however far past the end.
			r, _ = tt.Find("Divider")
			tt.Drag(r.Center(), ui.Point{X: r.X + 1000, Y: r.Y + r.H/2})
			if size.Peek() != 259 {
				t.Fatalf("scaled split maximum = %v", size.Peek())
			}
			r, _ = tt.Find("Saturation and brightness")
			tt.ClickAt(r.Center())
			want := s.RGB(128, 64, 64)
			near := func(a, b uint8) bool { return max(int(a)-int(b), int(b)-int(a)) <= 1 }
			got := color.Peek()
			if !near(got.R, want.R) || !near(got.G, want.G) || !near(got.B, want.B) {
				t.Fatalf("scaled color midpoint = %v, want %v", got, want)
			}
		})
	}
}

func TestScaledTabsUnderline(t *testing.T) {
	for _, dark := range []bool{false, true} {
		selected := ui.NewSignal(0)
		var tabs *ui.TabsParts
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			ui.Column().Style(s.Scale(1.5), s.Origin(0, 0)).Children(func() {
				tabs = Tabs(selected, TabsUnderline, "General", "Appearance")
			})
		}, 500, 130)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		if err := tt.Click("Appearance"); err != nil {
			t.Fatal(err)
		}
		tt.MoveTo(ui.Point{X: 490, Y: 120})
		tt.Frame()
		r, ok := tt.Find("Appearance")
		if !ok {
			t.Fatal("selected tab is missing")
		}
		accent := theme.Palette(dark).Accent
		img := tt.Image()
		list := tabs.List.Bounds()
		x, bottom := int(r.X+r.W/2), int(list.Y+list.H)
		// The three-pixel underline can start between pixel rows.
		found := false
		for y := bottom - 3; y <= bottom; y++ {
			p := img.RGBAAt(x, y)
			found = found || p.R == accent.R && p.G == accent.G && p.B == accent.B
		}
		if !found {
			t.Fatalf("no accent underline below transformed tab at x=%d, y=%d", x, bottom)
		}
	}
}
