package components

import (
	"math"
	"reflect"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestGridPositions(t *testing.T) {
	for _, tc := range []struct {
		name   string
		length float32
		step   float64
		want   []float32
	}{
		{"origin", 40, 16, []float32{16, 32}},
		{"trailing edge", 32, 16, []float32{16}},
		{"major lines", 160, 64, []float32{64, 128}},
		{"fractional", 12, 4.5, []float32{4.5, 9}},
		{"smaller than cell", 3, 16, nil},
		{"empty", 0, 16, nil},
		{"negative length", -1, 16, nil},
		{"invalid length", float32(math.Inf(1)), 16, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []float32
			gridPositions(tc.length, tc.step, func(x float32) { got = append(got, x) })
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPixelGridRendering(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, spacing := range []float32{0, -1, 16, float32(math.NaN()), float32(math.Inf(1))} {
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				PixelGrid(PixelGridOptions{Spacing: spacing, MajorEvery: 4}).Style(s.Width(80), s.Height(80))
			}, 100, 100)
			img := tt.Image()
			// TODO(mygo 1.0): .RGBAAt is not in 1.0: see docs/ui/migration.md
			background := img.RGBAAt(8, 8)
			if img.RGBAAt(0, 8) != background || img.RGBAAt(8, 0) != background || img.RGBAAt(0, 0) != background {
				t.Fatalf("dark=%v spacing=%v: unexpected leading border", dark, spacing)
			}
			minor := img.RGBAAt(16, 8)
			major := img.RGBAAt(64, 8)
			if background == minor || minor == major || major == background {
				t.Fatalf("dark=%v spacing=%v: missing grid contrast", dark, spacing)
			}
		}
	}
}

func TestPixelGridClippingAndChildren(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 0, 0)), s.Padding(10)).Children(func() {
			PixelGrid(PixelGridOptions{Spacing: 0.1, MajorEvery: -1}).Style(s.Width(80), s.Height(80)).Children(func() {
				// TODO(mygo 1.0): this handler changes clicked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				Button("Content", ButtonPrimary).OnClick(func() {
					clicked = true
				})
			})
		})
	}, 120, 120)
	img := tt.Image()
	// TODO(mygo 1.0): .RGBAAt is not in 1.0: see docs/ui/migration.md
	if img.RGBAAt(9, 70) != img.RGBAAt(90, 70) || img.RGBAAt(90, 70) != img.RGBAAt(110, 70) {
		t.Fatal("grid paints outside its bounds")
	}
	if img.RGBAAt(13, 70) == img.RGBAAt(14, 70) {
		t.Fatal("minimum spacing not applied")
	}
	if img.RGBAAt(14, 70) != img.RGBAAt(42, 70) {
		t.Fatal("major emphasis was not disabled")
	}
	if err := tt.Click("Content"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Fatal("grid blocked child interaction")
	}
}
