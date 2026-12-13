package ui

import (
	"slices"
	"testing"
)

// AfterPresent runs once the frame showing a change was presented, not
// before, and asks for no frame of its own; what it changes asks for one.
func TestAfterPresent(t *testing.T) {
	var presented func() bool
	count := NewSignal(0)
	checked := NewSignal("")
	var events []string
	tt := NewTester(func() {
		Column().Children(func() {
			Button("Add").OnClick(func() {
				count.Set(count.Get() + 1)
				AfterPresent(func() {
					if presented() {
						events = append(events, "presented")
					}
					events = append(events, "checked")
					checked.Set("ok")
				})
			})
			Textf("%d", count)
			Text(checked)
		})
	}, 200, 200)
	// presented reports whether a frame was presented since the click.
	presented = func() bool { return tt.h.last != nil }
	tt.h.last = nil
	tt.Click("Add")
	if !slices.Equal(events, []string{"presented", "checked"}) {
		t.Fatalf("events %q, want the frame presented and then the check", events)
	}
	if !tt.FrameRequested() {
		t.Error("what the function changed asked for no frame")
	}
	tt.Frame()
	if got := tt.Texts(); !slices.Contains(got, "ok") || !slices.Contains(got, "1") {
		t.Errorf("texts %q", got)
	}
	events = nil
	tt.Frame()
	if len(events) != 0 || tt.FrameRequested() {
		t.Errorf("with nothing left to do: ran %q, frame asked for %v", events, tt.FrameRequested())
	}
}

// AfterPresent called while nothing changes runs after the frame on
// screen, at once, rather than wait for a frame that does not come; one
// called within a frame runs after that frame.
func TestAfterPresentWithoutChange(t *testing.T) {
	ran := 0
	var inFrame bool
	tt := NewTester(func() {
		Box().Measure(func(_, _ float32) (float32, float32) {
			if inFrame {
				inFrame = false
				AfterPresent(func() { ran++ })
			}
			return 10, 10
		})
	}, 200, 200)
	tt.e.handle(func() { AfterPresent(func() { ran++ }) })
	tt.Frame()
	if ran != 1 {
		t.Fatalf("ran %d times after a frame with nothing to show", ran)
	}
	if tt.FrameRequested() {
		t.Error("it asked for a frame")
	}
	inFrame = true
	tt.e.markAll(dirtyLayout)
	tt.Frame()
	if ran != 2 {
		t.Errorf("one called while the frame laid out ran %d times after it", ran-1)
	}
}

// Render runs what the view asked to run once presented, after its frame.
func TestAfterPresentRender(t *testing.T) {
	ran := false
	Render(func() {
		Box()
		AfterPresent(func() { ran = true })
	}, 10, 10, 1)
	if !ran {
		t.Error("Render did not run it")
	}
}
