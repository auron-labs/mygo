package ui

import (
	"testing"

	sty "github.com/auron-labs/mygo/style"
)

func TestScrollViewKeepsToItsAxis(t *testing.T) {
	state := NewScrollState()
	tt := NewTester(func() {
		ScrollView().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).TrackScroll(state).Children(func() {
			Box().Style(sty.Width(600), sty.Height(800), sty.NoShrink(true))
		})
	}, 200, 200)
	state.ScrollTo(1000, 1000)
	tt.Frame()
	if state.MaxX() != 0 || state.X() != 0 || state.Y() != 600 {
		t.Fatalf("max x %v, at %v,%v, want max x 0 at 0,600", state.MaxX(), state.X(), state.Y())
	}
}
