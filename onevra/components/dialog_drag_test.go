package components

import (
	"testing"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestDialogWindowDragStrip(t *testing.T) {
	outer, inner := ui.NewSignal(true), ui.NewSignal(true)
	backgroundClicks, outerClicks := 0, 0
	tt := ui.NewTester(func() {
		Button("Background", ButtonPrimary).OnClick(func() {
			backgroundClicks++
		})
		Dialog(outer, DialogOptions{Inset: 48, WindowDragHeight: 48}, func(p ui.Element) {
			Button("Outer action", ButtonPrimary).OnClick(func() {
				outerClicks++
			})
			Dialog(inner, DialogOptions{Inset: 48, WindowDragHeight: 48}, func(p ui.Element) {
				Text("Inner")
			})
		})
	}, 600, 500)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	for _, x := range []float32{2, 300, 598} {
		for _, y := range []float32{2, 24, 47} {
			tt.ClickAt(ui.Point{X: x, Y: y})
			tt.Drag(ui.Point{X: x, Y: y}, ui.Point{X: x + 20, Y: y + 80})
			if !outer.Peek() || !inner.Peek() || backgroundClicks != 0 || outerClicks != 0 {
				t.Fatalf("drag strip leaked at %g,%g: outer=%v inner=%v background=%d actions=%d", x, y, outer.Peek(), inner.Peek(), backgroundClicks, outerClicks)
			}
		}
	}
	tt.ClickAt(ui.Point{X: 2, Y: 60})
	if !outer.Peek() || inner.Peek() {
		t.Fatal("backdrop did not dismiss only the top layer")
	}
	tt.Frame()
	tt.ClickAt(ui.Point{X: 300, Y: 24})
	if !outer.Peek() {
		t.Fatal("outer drag strip dismissed dialog")
	}
	if err := tt.Click("Outer action"); err != nil {
		t.Fatal(err)
	}
	if outerClicks != 1 {
		t.Fatal("panel action not interactive")
	}
	tt.Key(0, ui.KeyEscape)
	if outer.Peek() {
		t.Fatal("Escape did not dismiss outer dialog")
	}
}

func TestDialogCustomClearance(t *testing.T) {
	for _, inset := range []float32{0, 24, 48, 64} {
		for _, dragHeight := range []float32{0, 48, 64} {
			open := ui.NewSignal(true)
			var bounds ui.Rect
			tt := ui.NewTester(func() {
				Dialog(open, DialogOptions{Inset: inset, WindowDragHeight: dragHeight}, func(p ui.Element) {
					p.Style(s.Width(1000), s.Height(1000)).DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
				})
			}, 360, 480)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			want := inset
			if want <= 0 {
				want = 20
			}
			want = max(want, dragHeight)
			if bounds.X < want-.5 || bounds.Y < want-.5 || bounds.X+bounds.W > 360-want+.5 || bounds.Y+bounds.H > 480-want+.5 {
				t.Fatalf("inset=%g drag=%g: %+v", inset, dragHeight, bounds)
			}
		}
	}
}
