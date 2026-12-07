package components

import (
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

type holdFixture struct {
	tt        *ui.Tester
	confirmed *ui.Signal[bool]
	hold      *HoldToConfirmControl
	changes   int
	x, y      float32
}

func (f *holdFixture) holding() bool { return f.hold.Holding().Peek() }

func newHoldFixture(t *testing.T, options HoldToConfirmOptions) *holdFixture {
	t.Helper()
	f := &holdFixture{confirmed: ui.NewSignal(false)}
	f.tt = ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		f.hold = HoldToConfirm(f.confirmed, "Hold to delete", options).OnChange(func() { f.changes++ })
	}, 320, 120)
	r, ok := f.tt.Find("Hold to delete")
	if !ok {
		t.Fatal("hold button not found")
	}
	f.x, f.y = r.X+r.W/2, r.Y+r.H/2
	return f
}

func (f *holdFixture) advance(d time.Duration) {
	f.tt.Advance(d)
	f.tt.Frame()
}

func TestHoldToConfirmPointer(t *testing.T) {
	f := newHoldFixture(t, HoldToConfirmOptions{ConfirmedLabel: "Deleted", Duration: time.Second})
	f.tt.Press(ui.Point{X: f.x, Y: f.y}, 0)
	if !f.holding() {
		t.Fatal("press did not start a hold")
	}
	f.advance(600 * time.Millisecond)
	if f.confirmed.Peek() || f.changes != 0 {
		t.Fatal("hold confirmed early")
	}
	f.advance(500 * time.Millisecond)
	if !f.confirmed.Peek() || f.changes != 1 || f.holding() {
		t.Fatalf("hold not completed: confirmed=%v changes=%d holding=%v", f.confirmed.Peek(), f.changes, f.holding())
	}
	if !f.tt.HasText("Deleted") || !slices.Contains(f.tt.Announcements(), "Deleted") {
		t.Fatalf("done label not shown and announced: %v", f.tt.Announcements())
	}
	f.tt.Release(ui.Point{X: f.x, Y: f.y})
	f.advance(2 * time.Second)
	if f.changes != 1 {
		t.Fatal("confirmed button accepted another hold")
	}

	// Resetting restores the label and accepts a new hold.
	f.confirmed.Set(false)
	f.advance(time.Second)
	if !f.tt.HasText("Hold to delete") {
		t.Fatal("reset did not restore the label")
	}
	f.tt.Press(ui.Point{X: f.x, Y: f.y}, 0)
	f.advance(1100 * time.Millisecond)
	if f.changes != 2 {
		t.Fatalf("hold after reset: %d confirmations", f.changes)
	}
}

func TestHoldToConfirmCancels(t *testing.T) {
	f := newHoldFixture(t, HoldToConfirmOptions{Duration: time.Second})
	f.tt.Press(ui.Point{X: f.x, Y: f.y}, 0)
	f.advance(700 * time.Millisecond)
	f.tt.Release(ui.Point{X: f.x, Y: f.y})
	f.advance(700 * time.Millisecond)
	if f.confirmed.Peek() || f.holding() {
		t.Fatal("early release confirmed")
	}

	// A quick re-press resumes from the fill that remains instead of starting over.
	f.tt.Press(ui.Point{X: f.x, Y: f.y}, 0)
	f.advance(150 * time.Millisecond)
	f.tt.Release(ui.Point{X: f.x, Y: f.y})
	f.tt.Press(ui.Point{X: f.x, Y: f.y}, 0)
	f.advance(900 * time.Millisecond)
	if !f.confirmed.Peek() {
		t.Fatal("re-press did not resume the fill")
	}
	f.tt.Release(ui.Point{X: f.x, Y: f.y})
	f.confirmed.Set(false)
	f.advance(time.Second)

	// Sliding well off the button cancels, as a native press does.
	f.tt.Press(ui.Point{X: f.x, Y: f.y}, 0)
	f.advance(500 * time.Millisecond)
	f.tt.MoveTo(ui.Point{X: f.x, Y: f.y + 200})
	f.advance(time.Second)
	f.tt.Release(ui.Point{X: f.x, Y: f.y + 200})
	if f.confirmed.Peek() || f.holding() {
		t.Fatal("hold continued off the button")
	}
}

func TestHoldToConfirmKeyboard(t *testing.T) {
	f := newHoldFixture(t, HoldToConfirmOptions{Duration: time.Second})
	f.tt.Key(0, ui.KeyTab)
	if !f.tt.Focused("Hold to delete") {
		t.Fatal("Tab did not focus the button")
	}
	f.tt.KeyPress(0, ui.KeySpace)
	f.advance(500 * time.Millisecond)
	f.tt.KeyRelease(0, ui.KeySpace)
	f.advance(time.Second)
	if f.confirmed.Peek() {
		t.Fatal("released Space confirmed")
	}
	f.tt.KeyPress(0, ui.KeyEnter)
	f.advance(1100 * time.Millisecond)
	f.tt.KeyRelease(0, ui.KeyEnter)
	if !f.confirmed.Peek() || f.changes != 1 {
		t.Fatalf("held Enter: confirmed=%v changes=%d", f.confirmed.Peek(), f.changes)
	}
}
