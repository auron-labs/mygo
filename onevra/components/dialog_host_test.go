package components

import (
	"testing"

	"github.com/auron-labs/mygo/ui"
)

func TestDialogWindowDragScope(t *testing.T) {
	height := float32(48)
	other := ui.NewTester(func() {
		if got := dialogWindowDrag(); got != 0 {
			t.Fatalf("another window inherited %g", got)
		}
	}, 600, 500)
	tt := ui.NewTester(func() {
		check := func(want float32) {
			t.Helper()
			if got := dialogWindowDrag(); got != want {
				t.Fatalf("height=%g, want %g", got, want)
			}
		}
		check(0)
		WithDialogWindowDrag(height, func() {
			check(height)
			other.Frame()
			WithDialogWindowDrag(72, func() { check(72) })
			check(height)
			WithDialogWindowDrag(-1, func() { check(0) })
			check(height)
			func() {
				defer func() { _ = recover() }()
				WithDialogWindowDrag(100, func() { panic("restore scope") })
			}()
			check(height)
		})
		check(0)
	}, 600, 500)
	height = 64
	tt.Frame()
}

func TestDialogInheritedWindowDrag(t *testing.T) {
	for _, tc := range []struct {
		name      string
		options   DialogOptions
		y         float32
		staysOpen bool
	}{
		{"inherit", DialogOptions{}, 24, true},
		{"below host strip", DialogOptions{}, 60, false},
		{"override", DialogOptions{WindowDragHeight: 80}, 60, true},
		{"smaller override", DialogOptions{WindowDragHeight: 16}, 24, false},
		{"disabled", DialogOptions{DisableWindowDrag: true}, 24, false},
		{"disabled explicit", DialogOptions{DisableWindowDrag: true, WindowDragHeight: 80}, 24, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outer, inner := ui.NewSignal(true), ui.NewSignal(true)
			result := DialogNone
			tt := ui.NewTester(func() {
				WithDialogWindowDrag(48, func() {
					Dialog(outer, DialogOptions{}, func(ui.Element) {
						AlertDialog(inner, AlertDialogOptions{
							DialogOptions: tc.options, Title: "Inner", ConfirmLabel: "OK",
							OnResult: func(r DialogResult) { result = r },
						})
					})
				})
			}, 600, 500)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.ClickAt(ui.Point{X: 2, Y: tc.y})
			if inner.Peek() != tc.staysOpen || !outer.Peek() {
				t.Fatalf("outer=%v inner=%v", outer.Peek(), inner.Peek())
			}
			if !tc.staysOpen && result != DialogCancelled {
				t.Fatal("missing cancellation result")
			}
			if tc.staysOpen {
				tt.Key(0, ui.KeyEscape)
				if inner.Peek() || !outer.Peek() {
					t.Fatal("Escape did not dismiss only the inner layer")
				}
			}
			tt.Frame()
			tt.ClickAt(ui.Point{X: 2, Y: 24})
			if !outer.Peek() {
				t.Fatal("outer layer did not inherit drag strip")
			}
		})
	}
}
