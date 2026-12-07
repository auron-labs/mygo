package components

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestSpinnerRendering(t *testing.T) {
	for _, variant := range []SpinnerVariant{SpinnerRing, SpinnerSpokes, SpinnerVariant(99)} {
		for _, dark := range []bool{false, true} {
			for _, scale := range []float32{1, 1.5} {
				t.Run(fmt.Sprint(variant, "/", dark, "/", scale), func(t *testing.T) {
					var diameter float32
					tt := ui.NewTester(func() {
						c := ui.Current()
						c.SetTheme(theme.Palette(dark))
						diameter = c.Theme().Space(8)
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							Spinner(variant).Label("default")
							Spinner(variant).Style(s.Width(80), s.Height(40)).Label("wide")
						})
					}, 200, 150)
					tt.SetPreferences(ui.Preferences{TextScale: scale, ReduceMotion: true})
					if r, ok := tt.Find("default"); !ok || r.W != diameter || r.H != diameter {
						t.Fatalf("default bounds = %+v, want diameter %v", r, diameter)
					}
					if r, ok := tt.Find("wide"); !ok || r.W != 80 || r.H != 40 {
						t.Fatalf("custom bounds = %+v", r)
					}
					before := append([]byte(nil), tt.Image().Pix...)
					tt.Frame()
					if !bytes.Equal(before, tt.Image().Pix) {
						t.Fatal("reduced-motion rendering changed between frames")
					}
				})
			}
		}
	}
}

func TestSpinnerSpokesTextColor(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			tint := ui.NewSignal(s.Palette.TextMuted)
			render := func(attrs ...s.Attr) *ui.Tester {
				tt := ui.NewTester(func() {
					c := ui.Current()
					c.SetTheme(theme.Palette(dark))
					Spinner(SpinnerSpokes).Style(append([]s.Attr{s.Width(80), s.Height(40)}, attrs...)...).Label("loading")
				}, 100, 60)
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				return tt
			}
			tt := render(s.TextColor(tint))
			before := append([]byte(nil), render().Image().Pix...)
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("default spokes do not use the theme's muted text color")
			}
			for _, color := range []s.Color{s.RGB(255, 0, 0), s.RGB(0, 255, 0)} {
				tint.Set(color)
				tt.Frame()
				r, ok := tt.Find("loading")
				if !ok {
					t.Fatal("spinner lost its accessible label")
				}
				bias := 0
				img := tt.Image()
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						px := img.RGBAAt(x, y)
						delta := int(px.R) - int(px.G)
						if color.G > color.R {
							delta = -delta
						}
						bias = max(bias, delta)
					}
				}
				if bias < 60 {
					t.Fatalf("spokes ignored TextColor(%v): channel bias = %d", color, bias)
				}
			}
			tint.Set(s.Palette.TextMuted)
			tt.Frame()
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("removing TextColor did not restore muted spokes")
			}
		})
	}
}

func TestSpinnerSpokesCentered(t *testing.T) {
	render := func(width, height float32) (*ui.Tester, ui.Rect) {
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.LightPalette())
			Spinner(SpinnerSpokes).Style(s.Width(width), s.Height(height)).Label("spinner")
		}, 100, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		r, _ := tt.Find("spinner")
		return tt, r
	}
	wantTT, wantBox := render(40, 40)
	want := wantTT.Image()
	background := want.RGBAAt(99, 99)
	for _, size := range [][2]float32{{80, 40}, {40, 80}} {
		tt, box := render(size[0], size[1])
		got := tt.Image()
		// The 40 DIP circle sits in the middle of the box, whatever its shape.
		dx, dy := int(box.X-wantBox.X)+int(size[0]-40)/2, int(box.Y-wantBox.Y)+int(size[1]-40)/2
		for y := range 100 {
			for x := range 100 {
				pixel := background
				if wx, wy := x-dx, y-dy; wx >= 0 && wx < 100 && wy >= 0 && wy < 100 {
					pixel = want.RGBAAt(wx, wy)
				}
				if got.RGBAAt(x, y) != pixel {
					t.Fatalf("%v spinner is not circular and centered at pixel %d,%d", size, x, y)
				}
			}
		}
	}
}

func TestSpinnerRingMatchesProgressRing(t *testing.T) {
	render := func(spinner bool) []byte {
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.LightPalette())
			if spinner {
				Spinner(SpinnerRing).Style(s.Width(80), s.Height(40))
			} else {
				ProgressRing(-1).Style(s.Width(80), s.Height(40))
			}
		}, 100, 60)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		return append([]byte(nil), tt.Image().Pix...)
	}
	if !bytes.Equal(render(true), render(false)) {
		t.Fatal("ring spinner differs from indeterminate ProgressRing")
	}
}
