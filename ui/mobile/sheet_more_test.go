package mobile

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// sheetTester shows a sheet resting at detents, with a box labeled
// "content" filling it, and returns where the content's top is.
func sheetTester(open *ui.Signal[bool], detents []float32) (*ui.Tester, func() float32) {
	tt := ui.NewTester(func() {
		Sheet(open, SheetOptions{Detents: detents}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Grow(1)).Label("content")
		})
	}, 400, 800)
	return tt, func() float32 {
		r, ok := tt.Find("content")
		if !ok {
			return -1
		}
		return r.Y
	}
}

// A sheet's list scrolls within the height of its current detent: at the
// smaller one, its last row comes into view above the home indicator, and
// stays there at the taller one.
func TestSheetContentFitsDetent(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		Sheet(open, SheetOptions{Detents: []float32{0.6, 0.92}}, func() {
			ui.Text("Title").Style(style.Height(30), style.NoShrink(true))
			ui.ScrollView().Style(style.Width(style.Fill), style.Grow(1)).Children(func() {
				for i := range 30 {
					row := ui.Box().Style(style.Height(46), style.NoShrink(true))
					if i == 29 {
						row.Label("last")
					}
				}
			})
		})
	}, 390, 780)
	advance(tt, 2*time.Second)
	limit := float32(780)
	last := func() ui.Rect {
		r, ok := tt.Find("last")
		if !ok {
			t.Fatal("no last row")
		}
		return r
	}
	scrollEnd := func() {
		tt.Scroll(ui.Point{X: 195, Y: 500}, 0, 5000)
		advance(tt, time.Second)
	}
	scrollEnd()
	if r := last(); r.Y+r.H > limit {
		t.Errorf("at the smaller detent, the last row ends at %v, below %v", r.Y+r.H, limit)
	}
	// Resizing the window keeps the list within the smaller detent's new
	// height.
	tt.Resize(390, 900)
	scrollEnd()
	if r := last(); r.Y+r.H > 900 {
		t.Errorf("resized taller, the last row ends at %v, below 900", r.Y+r.H)
	}
	tt.Resize(390, 780)
	scrollEnd()
	if r := last(); r.Y+r.H > limit {
		t.Errorf("resized back, the last row ends at %v, below %v", r.Y+r.H, limit)
	}
	// Dragging its title expands it to the taller detent.
	swipe(tt, ui.Point{X: 195, Y: 340}, ui.Point{X: 195, Y: 100})
	if r, _ := tt.Find("Title"); r.Y > 200 {
		t.Errorf("dragged up, the title is at %v", r.Y)
	}
	scrollEnd()
	if r := last(); r.Y+r.H > limit {
		t.Errorf("at the taller detent, the last row ends at %v, below %v", r.Y+r.H, limit)
	}
	if !open.Peek() {
		t.Error("the sheet closed")
	}
}

// At a smaller detent the list also clears the home indicator's safe area.
func TestSheetContentFitsDetentWithSafeArea(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		Sheet(open, SheetOptions{Detents: []float32{0.6, 0.92}}, func() {
			ui.ScrollView().Style(style.Width(style.Fill), style.Grow(1)).Children(func() {
				for i := range 30 {
					row := ui.Box().Style(style.Height(46), style.NoShrink(true))
					if i == 29 {
						row.Label("last")
					}
				}
			})
		})
	}, 390, 780)
	tt.SetInsets(0, 0, 34, 0)
	advance(tt, 2*time.Second)
	tt.Scroll(ui.Point{X: 195, Y: 500}, 0, 5000)
	advance(tt, time.Second)
	r, ok := tt.Find("last")
	if !ok {
		t.Fatal("no last row")
	}
	if limit := float32(780 - 34); r.Y+r.H > limit {
		t.Errorf("at the smaller detent, the last row ends at %v, below %v", r.Y+r.H, limit)
	}
}

// A sheet of one detent leaves its content where it was: down to the
// home indicator's safe area.
func TestSheetSingleDetentContent(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		Sheet(open, SheetOptions{Detents: []float32{0.6}}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Grow(1)).Label("content")
		})
	}, 390, 780)
	tt.SetInsets(0, 0, 34, 0)
	advance(tt, 2*time.Second)
	r, ok := tt.Find("content")
	if !ok {
		t.Fatal("no content")
	}
	if r.Y+r.H != 780-34 {
		t.Errorf("the single-detent sheet's content ends at %v, not %v", r.Y+r.H, 780-34)
	}
}

// The window turned, a sheet stays open at its detent of the new height.
func TestSheetTurns(t *testing.T) {
	open := ui.NewSignal(true)
	tt, top := sheetTester(open, []float32{0.5, 1})
	advance(tt, 2*time.Second)
	tt.Resize(800, 300)
	tt.Frame()
	advance(tt, 2*time.Second)
	if !open.Peek() {
		t.Fatal("turned: it closed")
	}
	if y := top(); y < 130 || y > 170 {
		t.Errorf("turned: its content shows at %v of 300", y)
	}
}

// Opened again as it closes, it opens.
func TestSheetReopens(t *testing.T) {
	open := ui.NewSignal(true)
	tt, top := sheetTester(open, []float32{0.5})
	advance(tt, 2*time.Second)
	open.Set(false)
	tt.Frame()
	advance(tt, 50*time.Millisecond)
	open.Set(true)
	tt.Frame()
	advance(tt, 2*time.Second)
	if y := top(); !open.Peek() || y < 0 || y > 420 {
		t.Errorf("reopened: open %v, its content shows at %v", open.Peek(), y)
	}
}
