package components

import (
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestToastsActionAndClose(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var undone, closed int
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			Button("Delete", ButtonSecondary).OnClick(func() {
				c.AddToast(ui.Toast{
					ID: "deleted", Title: "Note deleted", Description: "Moved to trash", Type: ToastSuccess,
					Timeout: -1, Action: "Undo", OnAction: func() { undone++ }, OnClose: func() { closed++ },
				})
			})
			Toasts()
		}, 480, 360)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		if err := tt.Click("Delete"); err != nil {
			t.Fatal(err)
		}
		// Onevra's look replaces MyGo's: its text and its accessible name are
		// all the title there is, and only it has a close button.
		if n := len(slices.DeleteFunc(tt.Texts(), func(s string) bool { return s != "Note deleted" })); n != 2 {
			t.Fatalf("title shown %d times: %q", n, tt.Texts())
		}
		if _, ok := tt.Find("Close"); !ok {
			t.Fatalf("missing Onevra's close button: %q", tt.Texts())
		}
		if !tt.HasText("Moved to trash") {
			t.Fatalf("missing description: %q", tt.Texts())
		}
		r, ok := tt.Find("Note deleted")
		if !ok || r.Y > 80 || r.X < 60 || r.X+r.W > 420 {
			t.Fatalf("toast is not at the top center: %+v", r)
		}
		if err := tt.Click("Undo"); err != nil {
			t.Fatal(err)
		}
		if undone != 1 || closed != 1 {
			t.Fatalf("undo: undone %d, closed %d", undone, closed)
		}
		if err := tt.Click("Delete"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Close"); err != nil {
			t.Fatal(err)
		}
		if undone != 1 || closed != 2 {
			t.Fatalf("close: undone %d, closed %d", undone, closed)
		}
	}
}

func TestToastsLocalizedClose(t *testing.T) {
	var closed int
	tt := ui.NewTester(func() {
		c := ui.Current()
		Button("Upload", ButtonSecondary).OnClick(func() {
			c.AddToast(ui.Toast{Title: "Uploading", Timeout: -1, OnClose: func() { closed++ }})
		})
		Toasts()
	}, 480, 360)
	tt.SetLocale("zh-Hans")
	if err := tt.Click("Upload"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Uploading") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(time.Second) // The toast enters from beyond the window's edge.
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if closed != 1 {
		t.Fatalf("localized close did not close: %d", closed)
	}
}

// Toasts replaces a viewport made before it.
func TestToastsReplaceEarlierViewport(t *testing.T) {
	tt := ui.NewTester(func() {
		c := ui.Current()
		Button("Show", ButtonSecondary).OnClick(func() {
			c.Toast("Saved")
		})
		ui.ToastViewportBase(func(ui.Element) {}, func(parts ui.ToastParts) {
			ui.Text(parts.Title)
		})
		Toasts()
	}, 480, 360)
	if err := tt.Click("Show"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Close"); !ok {
		t.Fatalf("Onevra's toast is missing its close button: %q", tt.Texts())
	}
}

func TestToastsPlacement(t *testing.T) {
	for _, tc := range []struct {
		placement ToastPlacement
		top       bool
		align     style.Alignment
	}{
		{ToastBottom, false, style.Center},
		{ToastBottomStart, false, style.Start},
		{ToastBottomEnd, false, style.End},
		{ToastTop, true, style.Center},
		{ToastTopStart, true, style.Start},
		{ToastTopEnd, true, style.End},
	} {
		added := false
		tt := ui.NewTester(func() {
			c := ui.Current()
			if !added {
				added = true
				c.AddToast(ui.Toast{Title: "Older", Timeout: -1})
				c.AddToast(ui.Toast{Title: "Newer", Timeout: -1})
			}
			Toasts(ToastOptions{Placement: tc.placement, Inset: 40})
		}, 800, 600)
		older, ok1 := tt.Find("Older")
		newer, ok2 := tt.Find("Newer")
		if !ok1 || !ok2 {
			t.Fatalf("%v: missing toasts %q", tc.placement, tt.Texts())
		}
		if tc.top {
			// Top toasts clear the inset and stack downward, newest first.
			if newer.Y < 40 || newer.Y > 120 || older.Y <= newer.Y {
				t.Fatalf("%v: newer %+v, older %+v", tc.placement, newer, older)
			}
		} else if older.Y > newer.Y || newer.Y > 600-40 || newer.Y < 400 {
			t.Fatalf("%v: newer %+v, older %+v", tc.placement, newer, older)
		}
		switch x := newer.X; tc.align {
		case style.Start:
			if x > 100 {
				t.Fatalf("%v: not at the start: %v", tc.placement, x)
			}
		case style.End:
			if x < 400 {
				t.Fatalf("%v: not at the end: %v", tc.placement, x)
			}
		default:
			if x < 200 || x > 400 {
				t.Fatalf("%v: not centered: %v", tc.placement, x)
			}
		}
	}
}

// Older toasts tuck behind the newest, smaller and peeking toward the window,
// and fan out while the pointer rests on the stack.
func TestToastsStack(t *testing.T) {
	for _, placement := range []ToastPlacement{ToastBottom, ToastTop} {
		added := false
		tt := ui.NewTester(func() {
			c := ui.Current()
			if !added {
				added = true
				for _, title := range []string{"Toast A", "Toast B", "Toast C"} {
					c.AddToast(ui.Toast{Title: title, Timeout: -1})
				}
			}
			Toasts(ToastOptions{Placement: placement})
		}, 800, 600)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		find := func() (a, b, c ui.Rect) {
			t.Helper()
			var rs [3]ui.Rect
			for i, s := range []string{"Toast A", "Toast B", "Toast C"} {
				r, ok := tt.Find(s)
				if !ok {
					t.Fatalf("%v: missing %q in %q", placement, s, tt.Texts())
				}
				rs[i] = r
			}
			return rs[0], rs[1], rs[2]
		}
		// dy is how far toward the window an older toast is from a newer one.
		dy := func(older, newer ui.Rect) float32 {
			if placement.Top() {
				return older.Y - newer.Y
			}
			return newer.Y - older.Y
		}
		a, b, c := find()
		if d1, d2 := dy(b, c), dy(a, b); d1 <= 0 || d1 > 20 || d2 <= 0 || d2 > 20 {
			t.Fatalf("%v: collapsed toasts do not peek: %+v %+v %+v", placement, a, b, c)
		}
		if !(a.W < b.W && b.W < c.W) {
			t.Fatalf("%v: collapsed toasts do not shrink with depth: %+v %+v %+v", placement, a, b, c)
		}
		tt.MoveTo(ui.Point{X: c.X, Y: c.Y})
		tt.Frame()
		a, b, c = find()
		if dy(b, c) < 40 || dy(a, b) < 40 || a.W != c.W {
			t.Fatalf("%v: hovered toasts do not fan out: %+v %+v %+v", placement, a, b, c)
		}
		tt.MoveTo(ui.Point{X: 1, Y: 1})
		tt.Frame()
		if a, b, c = find(); dy(b, c) > 20 {
			t.Fatalf("%v: toasts stay fanned out: %+v %+v %+v", placement, a, b, c)
		}
	}
}

// A pointer that cannot hover cannot fan the stack out, so it stays open and a
// finger reaches every toast's action, not only the newest one's.
func TestToastsReachEveryActionWithoutHover(t *testing.T) {
	for _, placement := range []ToastPlacement{ToastTop, ToastBottom} {
		var acted []string
		added := false
		tt := ui.NewTester(func() {
			c := ui.Current()
			if !added {
				added = true
				for _, title := range []string{"Toast A", "Toast B", "Toast C"} {
					c.AddToast(ui.Toast{
						ID: title, Title: title, Action: "Undo " + title, Timeout: -1,
						OnAction: func() { acted = append(acted, title) },
					})
				}
			}
			Toasts(ToastOptions{Placement: placement})
		}, 800, 600)
		tt.SetPreferences(ui.Preferences{
			ReduceMotion: true, TextScale: 1,
			Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true,
		})
		// dy is how far toward the window an older toast is from a newer one.
		dy := func(older, newer ui.Rect) float32 {
			if placement.Top() {
				return older.Y - newer.Y
			}
			return newer.Y - older.Y
		}
		var rects [3]ui.Rect
		for i, title := range []string{"Toast A", "Toast B", "Toast C"} {
			r, ok := tt.Find(title)
			if !ok {
				t.Fatalf("%v: missing %q in %q", placement, title, tt.Texts())
			}
			rects[i] = r
		}
		if d1, d2 := dy(rects[1], rects[2]), dy(rects[0], rects[1]); d1 < 40 || d2 < 40 {
			t.Fatalf("%v: the stack is not open without hover: %+v", placement, rects)
		}
		// Oldest first, so each tap proves that toast's controls are uncovered.
		for _, title := range []string{"Toast A", "Toast B", "Toast C"} {
			r, ok := tt.Find("Undo " + title)
			if !ok {
				t.Fatalf("%v: %q is not reachable: %q", placement, "Undo "+title, tt.Texts())
			}
			tt.FingerDown(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.FingerUp(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		}
		if want := []string{"Toast A", "Toast B", "Toast C"}; !slices.Equal(acted, want) {
			t.Fatalf("%v: taps chose %q, want %q", placement, acted, want)
		}
	}
}

// countdownWidth is how much of the row of pixels at y the countdown's color
// fills.
func countdownWidth(tt *ui.Tester, y int) int {
	img, accent, n := tt.Image(), theme.LightPalette().Accent, 0
	ar, ag, ab := accent.R, accent.G, accent.B
	for x := range img.Rect.Dx() {
		if c := img.RGBAAt(x, y); c.R == ar && c.G == ag && c.B == ab {
			n++
		}
	}
	return n
}

func TestToastsCountdown(t *testing.T) {
	var closed bool
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		c.AddToast(ui.Toast{ID: "t", Title: "Note deleted", Timeout: 10 * time.Second, Action: "Undo", OnClose: func() { closed = true }})
		Toasts(ToastOptions{Countdown: true})
	}, 480, 360)
	tt.Advance(time.Second)
	r, ok := tt.AccessByRole(ui.RoleStatus, "Note deleted")
	if !ok {
		t.Fatal("no toast")
	}
	y := int(r.Bounds.Y+r.Bounds.H) - 2
	start := countdownWidth(tt, y)
	tt.Advance(4 * time.Second)
	half := countdownWidth(tt, y)
	if start < 200 || half >= start-80 || half < 60 {
		t.Fatalf("the line went from %d to %d", start, half)
	}
	// It rests with the toast's time, under the pointer.
	tt.MoveTo(ui.Point{X: r.Bounds.X + 40, Y: r.Bounds.Y + 10})
	tt.Advance(20 * time.Second)
	if rest := countdownWidth(tt, y); closed || rest < half-8 || rest > half {
		t.Fatalf("held at %d, from %d, closed %v", rest, half, closed)
	}
	tt.MoveTo(ui.Point{X: 5, Y: 350})
	tt.Advance(3 * time.Second)
	if left := countdownWidth(tt, y); closed || left >= half-40 {
		t.Fatalf("ran on to %d, from %d, closed %v", left, half, closed)
	}
	tt.Advance(4 * time.Second)
	if !closed {
		t.Fatal("the toast outlived its time")
	}
}
