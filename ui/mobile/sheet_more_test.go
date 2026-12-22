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

// A fit-content sheet hugs a short content and the bottom safe inset, and
// opens and closes as any sheet does.
func TestSheetFitContent(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		Sheet(open, SheetOptions{FitContent: true, NoGrabber: true, Label: "sheet"}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(120)).Label("content")
		})
	}, 400, 800)
	tt.SetInsets(0, 0, 34, 0)
	advance(tt, 2*time.Second)
	panel, ok := tt.Find("sheet")
	if !ok {
		t.Fatal("no sheet shows")
	}
	if panel.H != 154 || panel.Y+panel.H != 800 {
		t.Errorf("the sheet is %v high at %v, want 154 at the bottom", panel.H, panel.Y)
	}
	content, _ := tt.Find("content")
	if content.Y+content.H != 800-34 {
		t.Errorf("its content ends at %v, want %v", content.Y+content.H, 800-34)
	}
	// A tap outside closes it.
	tt.FingerDown(ui.Point{X: 200, Y: 100})
	tt.FingerUp(ui.Point{X: 200, Y: 100})
	if open.Peek() {
		t.Error("a tap outside left it open")
	}
	advance(tt, 2*time.Second)
	if _, ok := tt.Find("sheet"); ok {
		t.Error("closed, it stays")
	}
}

// Taller content than MaxDetent of the window is capped there and scrolls.
func TestSheetFitContentCapsAndScrolls(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		Sheet(open, SheetOptions{FitContent: true, MaxDetent: 0.5, NoGrabber: true, Label: "sheet"}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(1000)).Label("content")
		})
	}, 400, 800)
	advance(tt, 2*time.Second)
	panel, ok := tt.Find("sheet")
	if !ok {
		t.Fatal("no sheet shows")
	}
	if panel.H != 400 || panel.Y != 400 {
		t.Fatalf("the sheet is %v high at %v, want 400 at 400", panel.H, panel.Y)
	}
	top, _ := tt.Find("content")
	// A finger going up scrolls the content, not the sheet.
	swipe(tt, ui.Point{X: 200, Y: 700}, ui.Point{X: 200, Y: 480})
	if !open.Peek() {
		t.Fatal("up its content, the sheet closed")
	}
	scrolled, _ := tt.Find("content")
	if scrolled.Y >= top.Y {
		t.Errorf("up its content, it stays at %v", scrolled.Y)
	}
	// Down the content from where it scrolled scrolls it back, not the
	// sheet.
	swipe(tt, ui.Point{X: 200, Y: 500}, ui.Point{X: 200, Y: 700})
	if !open.Peek() {
		t.Fatal("down its scrolled content, the sheet closed")
	}
	if back, _ := tt.Find("content"); back.Y <= scrolled.Y {
		t.Errorf("down its scrolled content, it stays at %v", back.Y)
	}
}

// MaxDetent defaults to 0.9 of the window's height and is clamped to it.
func TestSheetFitContentMaxDetent(t *testing.T) {
	for _, tc := range []struct {
		max, want float32
	}{{0, 720}, {2, 800}} {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			Sheet(open, SheetOptions{FitContent: true, MaxDetent: tc.max, NoGrabber: true, Label: "sheet"}, func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(1000)).Label("content")
			})
		}, 400, 800)
		advance(tt, 2*time.Second)
		panel, ok := tt.Find("sheet")
		if !ok {
			t.Fatalf("max %v: no sheet shows", tc.max)
		}
		if panel.H != tc.want {
			t.Errorf("max %v: the sheet is %v high, want %v", tc.max, panel.H, tc.want)
		}
	}
}

// A fit-content sheet resizes when its content does, without remaking it.
func TestSheetFitContentFollowsContent(t *testing.T) {
	open := ui.NewSignal(true)
	height := ui.NewSignal[float32](120)
	made := 0
	tt := ui.NewTester(func() {
		ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
		Sheet(open, SheetOptions{FitContent: true, NoGrabber: true, Label: "sheet"}, func() {
			made++
			ui.Box().Label("content").Style(style.Width(style.Fill), style.Dynamic(func() style.Attr {
				return style.Height(height.Get())
			}))
		})
	}, 400, 800)
	advance(tt, 2*time.Second)
	at := func() ui.Rect {
		r, ok := tt.Find("sheet")
		if !ok {
			t.Fatal("no sheet shows")
		}
		return r
	}
	if r := at(); r.H != 120 || r.Y+r.H != 800 {
		t.Fatalf("at 120, the sheet is %v high at %v", r.H, r.Y)
	}
	height.Set(300)
	advance(tt, 2*time.Second)
	if r := at(); r.H != 300 || r.Y+r.H != 800 {
		t.Errorf("at 300, the sheet is %v high at %v", r.H, r.Y)
	}
	if made != 1 || !open.Peek() {
		t.Errorf("its content made %d times, open %v", made, open.Peek())
	}
}

// A drag down dismisses a fit-content sheet, unless NoDismiss keeps it.
func TestSheetFitContentDragDismiss(t *testing.T) {
	for _, noDismiss := range []bool{false, true} {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
			Sheet(open, SheetOptions{FitContent: true, NoDismiss: noDismiss, NoGrabber: true, Label: "sheet"}, func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(200)).Label("content")
			})
		}, 400, 800)
		advance(tt, 2*time.Second)
		swipe(tt, ui.Point{X: 200, Y: 650}, ui.Point{X: 200, Y: 790})
		if noDismiss {
			if !open.Peek() {
				t.Error("NoDismiss: the drag closed it")
			}
			if r, ok := tt.Find("sheet"); !ok || r.H != 200 || r.Y != 600 {
				t.Errorf("NoDismiss: let go, it rests at %v, want 600", r)
			}
			continue
		}
		if open.Peek() {
			t.Error("dragged down, it stays open")
		}
		if _, ok := tt.Find("sheet"); ok {
			t.Error("dragged down, it stays")
		}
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
