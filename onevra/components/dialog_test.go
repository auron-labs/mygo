package components

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestDialogLayers(t *testing.T) {
	for _, protected := range []bool{false, true} {
		outer, inner := ui.NewSignal(true), ui.NewSignal(true)
		tt := ui.NewTester(func() {
			Dialog(outer, DialogOptions{Label: "Outer"}, func(p ui.Element) {
				Button("Outer action", ButtonPrimary)
				Dialog(inner, DialogOptions{Label: "Inner", DisableBackdropClose: protected}, func(p ui.Element) {
					Button("Inner action", ButtonPrimary)
				})
			})
		}, 600, 500)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.ClickAt(ui.Point{X: 2, Y: 2})
		if !outer.Peek() || inner.Peek() != protected {
			t.Fatalf("backdrop: outer=%v inner=%v protected=%v", outer.Peek(), inner.Peek(), protected)
		}
		if protected {
			tt.Key(0, ui.KeyEscape)
		}
		if inner.Peek() || !outer.Peek() {
			t.Fatal("top layer dismissal")
		}
		tt.Frame()
		tt.ClickAt(ui.Point{X: 2, Y: 2})
		if outer.Peek() {
			t.Fatal("outer layer did not dismiss")
		}
	}
}

func TestAlertDialogResults(t *testing.T) {
	for _, action := range []string{"OK", "Cancel", "backdrop", "escape"} {
		open := ui.NewSignal(true)
		var results []DialogResult
		tt := ui.NewTester(func() {
			AlertDialog(open, AlertDialogOptions{
				Title: "Question", Message: "Continue?", ConfirmLabel: "OK", CancelLabel: "Cancel",
				OnResult: func(r DialogResult) { results = append(results, r) },
			})
		}, 600, 500)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		switch action {
		case "backdrop":
			tt.ClickAt(ui.Point{X: 2, Y: 2})
		case "escape":
			tt.Key(0, ui.KeyEscape)
		default:
			if err := tt.Click(action); err != nil {
				t.Fatal(err)
			}
		}
		tt.Frame()
		want := DialogCancelled
		if action == "OK" {
			want = DialogConfirmed
		}
		if open.Peek() || len(results) != 1 || results[0] != want {
			t.Fatalf("%s: open=%v results=%v", action, open.Peek(), results)
		}
	}
}

func TestDialogViewportClearance(t *testing.T) {
	for _, size := range [][2]int{{360, 480}, {820, 600}, {820, 900}, {1440, 1000}, {600, 240}} {
		for _, height := range []float32{80, 320, 720, 1400} {
			t.Run(fmt.Sprintf("%dx%d/panel-%g", size[0], size[1], height), func(t *testing.T) {
				open := ui.NewSignal(true)
				var bounds ui.Rect
				tt := ui.NewTester(func() {
					Dialog(open, DialogOptions{Label: "Geometry"}, func(p ui.Element) {
						p.Style(s.Width(1000), s.Height(height)).DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
						Text("Content")
					})
				}, float32(size[0]), float32(size[1]))
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Frame()
				w, h := float32(size[0]), float32(size[1])
				if bounds.X < 19.5 || bounds.Y < 19.5 || bounds.X+bounds.W > w-19.5 || bounds.Y+bounds.H > h-19.5 {
					t.Fatalf("dialog escaped 20px margins: %+v", bounds)
				}
				wantY := 20 + (h-40-bounds.H)/3
				if math.Abs(float64(bounds.X-(w-bounds.W)/2)) > 1 || math.Abs(float64(bounds.Y-wantY)) > 1 {
					t.Fatalf("not centered with remaining space biased upward: %+v, want y=%g", bounds, wantY)
				}
				if math.Abs(float64(bounds.H-min(height, h-40))) > 1 {
					t.Fatalf("panel height unnecessarily restricted: %+v", bounds)
				}
			})
		}
	}
}

func TestDialogGeometryAndNotice(t *testing.T) {
	open := ui.NewSignal(true)
	var bounds ui.Rect
	tt := ui.NewTester(func() {
		Dialog(open, DialogOptions{DisableEscapeClose: true, DisableBackdropClose: true}, func(p ui.Element) {
			p.DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
			Text("Body")
		})
	}, 280, 480)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if bounds.X < 20 || bounds.X+bounds.W > 260 || bounds.Y < 20 || bounds.Y+bounds.H > 460 || bounds.Y+bounds.H/2 >= 240 {
		t.Fatalf("bounds: %+v", bounds)
	}
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(ui.Point{X: 2, Y: 2})
	if !open.Peek() {
		t.Fatal("protected dialog closed")
	}
	notice := ui.NewTester(func() {
		AlertDialog(open, AlertDialogOptions{Title: "Notice", ConfirmLabel: "OK", CancelLabel: "Cancel", HideCancel: true})
	}, 400, 400)
	if notice.HasText("Cancel") || !notice.HasText("OK") {
		t.Fatal("notice actions")
	}
}

func TestDialogTransitions(t *testing.T) {
	for _, nested := range []bool{false, true} {
		outer, open := ui.NewSignal(nested), ui.NewSignal(false)
		checked, choice := ui.NewSignal(false), ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255)))
			inner := func() {
				Dialog(open, DialogOptions{Label: "Inner"}, func(ui.Element) {
					Text("Inner")
					// Their paint callbacks must survive the exiting copy's later passes.
					IconButton(lucide.Settings(), "Settings", IconButtonPlain)
					Checkbox(checked, "Check")
					Radio(choice, 1, "Choice")
					FloatingButtonGroup("Actions", FloatingButtonGroupMuted, ui.Horizontal, []FloatingButtonGroupItem{{ID: "share", Label: "Share", Toggle: true, On: true}})
				})
			}
			if nested {
				Dialog(outer, DialogOptions{Label: "Outer"}, func(ui.Element) { inner() })
			} else {
				inner()
			}
		}, 400, 300)
		dim := func() uint8 {
			return 255 - tt.Image().RGBAAt(2, 2).R
		}
		tt.Frame()
		base := dim()
		open.Set(true)
		tt.Frame()
		entering := dim()
		tt.Advance(time.Second)
		if r, ok := tt.Find("Share"); ok {
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Advance(time.Second)
		}
		if r, ok := tt.Find("Settings"); ok {
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		}
		shown := dim()
		if shown <= base || entering >= shown {
			t.Fatalf("nested=%v: backdrop did not fade in: base %d, entering %d, shown %d", nested, base, entering, shown)
		}
		open.Set(false)
		tt.Frame()
		if leaving := dim(); nested && leaving != base || !nested && leaving <= base {
			t.Fatalf("nested=%v: dim right after closing %d, base %d", nested, leaving, base)
		}
		tt.Advance(time.Second)
		if dim() != base || tt.HasText("Inner") {
			t.Fatalf("nested=%v: exit did not finish", nested)
		}
	}
}
