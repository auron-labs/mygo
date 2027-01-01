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

// A sheet and a drawer opened from closed slide in from off the window,
// as they slide out closing, rather than showing at rest at once.
func TestOpensSliding(t *testing.T) {
	for _, drawer := range []bool{false, true} {
		open := ui.NewSignal(false)
		content := func() { ui.Box().Style(style.Width(style.Fill), style.Grow(1)).Label("content") }
		tt := ui.NewTester(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
			if drawer {
				Drawer(open, DrawerOptions{Width: 300}, content)
			} else {
				Sheet(open, SheetOptions{Detents: []float32{0.5}}, content)
			}
		}, 400, 800)
		tt.Frame()
		open.Set(true)
		tt.Frame()
		var path []ui.Rect
		for range 30 {
			r, _ := tt.Find("content")
			path = append(path, r)
			tt.Advance(16 * time.Millisecond)
		}
		first, rest := path[0], path[len(path)-1]
		if drawer && (first.X > -250 || rest.X < -1) || !drawer && (first.Y < 750 || rest.Y > 420) {
			t.Errorf("drawer %v: it went %v … %v", drawer, first, rest)
		}
		between := 0
		for _, r := range path {
			if r != first && r != rest {
				between++
			}
		}
		if between < 3 {
			t.Errorf("drawer %v: it showed %d frames on its way in", drawer, between)
		}
	}
}

// Dragged past its tallest detent, a sheet gives less and less, and its top
// never goes under the system's bar or out of the window.
func TestSheetHeldBelowTop(t *testing.T) {
	const bar = 59
	for _, tc := range []struct {
		detents []float32
		from    float32
	}{
		{[]float32{0.92}, 90},
		{[]float32{0.6, 0.92}, 350},
		{[]float32{0.3}, 590},
		{[]float32{1}, 20},
	} {
		open := ui.NewSignal(true)
		tt, top := sheetTester(open, tc.detents)
		tt.SetInsets(bar, 0, 34, 0)
		advance(tt, 2*time.Second)
		tallest := 800 * (1 - tc.detents[len(tc.detents)-1])
		const grabber = 17 // above the content
		tt.FingerDown(ui.Point{X: 200, Y: tc.from})
		was, step := top(), float32(0)
		for y := tc.from; y > -400; y -= 20 {
			tt.FingerMove(ui.Point{X: 200, Y: y})
			tt.Advance(16 * time.Millisecond)
			now := top()
			if now > was+0.01 {
				t.Fatalf("%v: the finger goes up, the sheet from %v to %v", tc.detents, was, now)
			}
			// Past its detent each step is shorter than the one before.
			if past := now < tallest+grabber-1; past && step > 0 && was-now > step+0.01 {
				t.Errorf("%v: past its detent it goes %v after %v", tc.detents, was-now, step)
			} else if past {
				step = was - now
			}
			was = now
		}
		if limit := min(tallest, bar) + grabber; was < limit-0.01 {
			t.Errorf("%v: pulled up, its content starts at %v, past %v", tc.detents, was, limit)
		}
		tt.FingerUp(ui.Point{X: 200, Y: -400})
		advance(tt, 2*time.Second)
		if y := top(); !open.Peek() || y < tallest+grabber-1 || y > tallest+grabber+1 {
			t.Errorf("%v: let go, open %v, its content starts at %v", tc.detents, open.Peek(), y)
		}
		tt.Close()
	}
}
