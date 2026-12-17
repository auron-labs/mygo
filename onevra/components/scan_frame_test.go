package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestScanWindowSizes(t *testing.T) {
	overlay := ui.Rect{X: 10, Y: 20, W: 400, H: 800}
	for _, tc := range []struct {
		name string
		o    ScanFrameOptions
		want ui.Rect
	}{
		{"default", ScanFrameOptions{Top: .225}, ui.Rect{X: 60, Y: 200, W: 300, H: 170.1}},
		{"square", ScanFrameOptions{Aspect: 1, Width: 200, Top: .5}, ui.Rect{X: 110, Y: 420, W: 200, H: 200}},
		{"height wins", ScanFrameOptions{Width: 100, Height: 50, Aspect: 1, Top: .1}, ui.Rect{X: 160, Y: 100, W: 100, H: 50}},
		{"clamped to the overlay", ScanFrameOptions{Width: 900, Height: 900, Top: .9}, ui.Rect{X: 10, Y: 20, W: 400, H: 800}},
		{"stays inside the bottom", ScanFrameOptions{Width: 100, Height: 100, Top: .99}, ui.Rect{X: 160, Y: 720, W: 100, H: 100}},
	} {
		got := scanWindow(tc.o, overlay)
		if abs32(got.X-tc.want.X) > .01 || abs32(got.Y-tc.want.Y) > .01 || abs32(got.W-tc.want.W) > .01 || abs32(got.H-tc.want.H) > .01 {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
	if w := scanWindow(ScanFrameOptions{}, ui.Rect{W: 200, H: 600}); w.W != 160 {
		t.Errorf("narrow overlay width: %v", w.W)
	}
}

func scanFrameTester(o ScanFrameOptions, w, h float32) *ui.Tester {
	return ui.NewTester(func() {
		ui.Current().SetTheme(theme.Palette(false))
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative), s.Background(s.Hex("#336699"))).Children(func() {
			ScanFrame(o)
		})
	}, w, h)
}

func TestScanFrameReportsTheWindow(t *testing.T) {
	var got []ui.Rect
	tt := scanFrameTester(ScanFrameOptions{Width: 200, Height: 100, Top: .25, OnWindow: func(r ui.Rect) { got = append(got, r) }}, 400, 400)
	tt.Frame()
	tt.Frame()
	if len(got) != 1 {
		t.Fatalf("calls: %v", got)
	}
	want := ui.Rect{X: .25, Y: .25, W: .5, H: .25}
	if abs32(got[0].X-want.X) > .001 || abs32(got[0].Y-want.Y) > .001 || abs32(got[0].W-want.W) > .001 || abs32(got[0].H-want.H) > .001 {
		t.Fatalf("window: %+v, want %+v", got[0], want)
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestScanFrameDimsOutsideAndLetsPointerThrough(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.Palette(false))
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative), s.Background(s.Hex("#ffffff"))).Children(func() {
			ui.Box().Label("under").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).OnClick(func() { clicks++ })
			ScanFrame(ScanFrameOptions{Width: 200, Height: 100, Top: .25, Hint: "Aim here"})
		})
	}, 400, 400)
	tt.Frame()
	img := tt.Image()
	lum := func(x, y int) uint8 { return img.RGBAAt(x, y).R }
	if lum(5, 5) > 150 || lum(200, 150) < 250 {
		t.Fatalf("outside %d, inside %d", lum(5, 5), lum(200, 150))
	}
	if !tt.HasText("Aim here") {
		t.Fatal("missing hint")
	}
	tt.ClickAt(ui.Point{X: 200, Y: 200})
	if clicks != 1 {
		t.Fatalf("the preview under the overlay got %d clicks", clicks)
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
