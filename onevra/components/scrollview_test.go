package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestScrollViewAxes(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, axes := range []ScrollAxes{ScrollVertical, ScrollHorizontal, ScrollBoth, ScrollAxes(255)} {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				ScrollView(ScrollViewOptions{Axes: axes}).Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(state).Children(func() {
					ui.Box().Style(s.Width(600), s.Height(800), s.NoShrink(true)).Label("content")
				})
			}, 200, 200)
			x, y := float32(0), float32(600)
			if axes == ScrollHorizontal || axes == ScrollBoth {
				x = 400
			}
			if axes == ScrollHorizontal {
				y = 0
			}
			if state.MaxX() != x || state.MaxY() != y {
				t.Fatalf("dark=%v axes=%v: bounds %v,%v, want %v,%v", dark, axes, state.MaxX(), state.MaxY(), x, y)
			}
			initial, _ := tt.Find("content")
			tt.Scroll(ui.Point{X: 100, Y: 100}, 50, 70)
			if state.X() != min(x, 50) || state.Y() != min(y, 70) {
				t.Fatalf("axes=%v: wheel %v,%v", axes, state.X(), state.Y())
			}
			state.ScrollTo(1000, 1000)
			tt.Frame()
			if state.X() != x || state.Y() != y {
				t.Fatalf("axes=%v: programmatic clamping %v,%v", axes, state.X(), state.Y())
			}
			r, _ := tt.Find("content")
			if r.X != initial.X-x || r.Y != initial.Y-y {
				t.Fatalf("axes=%v: content %+v", axes, r)
			}
		}
	}
}

func TestScrollViewArrangement(t *testing.T) {
	for _, axes := range []ScrollAxes{ScrollVertical, ScrollHorizontal, ScrollBoth} {
		tt := ui.NewTester(func() {
			ScrollView(ScrollViewOptions{Axes: axes}).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true)).Label("first")
				ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true)).Label("second")
			})
		}, 200, 200)
		a, _ := tt.Find("first")
		b, _ := tt.Find("second")
		if axes == ScrollHorizontal {
			if b.X != a.X+40 || b.Y != a.Y {
				t.Fatalf("horizontal arrangement: %+v %+v", a, b)
			}
		} else if b.Y != a.Y+40 || b.X != a.X {
			t.Fatalf("column arrangement: %+v %+v", a, b)
		}
	}
}

func TestScrollViewInsets(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, axes := range []ScrollAxes{ScrollVertical, ScrollHorizontal} {
			state := ui.NewScrollState()
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				ScrollView(ScrollViewOptions{Axes: axes}).Style(s.Width(s.Fill), s.Height(s.Fill)).
					ScrollbarInsets(s.Pad(40, 10, 20, 30)).TrackScroll(state).Children(func() {
					ui.Box().Style(s.Width(600), s.Height(800), s.NoShrink(true)).Label("content")
				})
			}, 200, 200)
			r, _ := tt.Find("content")
			if r.X != 0 || r.Y != 0 {
				t.Fatalf("insets moved content: %+v", r)
			}
			if axes == ScrollVertical {
				// The vertical thumb begins below the top inset, inset from the right.
				// MyGo shows the bars while the view is hovered, and only a shown bar
				// takes a press.
				tt.MoveTo(ui.Point{X: 184, Y: 48})
				tt.Press(ui.Point{X: 184, Y: 48}, 0)
				tt.MoveTo(ui.Point{X: 184, Y: 178})
				tt.Release(ui.Point{X: 184, Y: 178})
				if state.Y() != state.MaxY() || state.Y() == 0 {
					t.Fatalf("vertical inset track drag: %v of %v", state.Y(), state.MaxY())
				}
			} else {
				// The horizontal thumb begins after the left inset, above the bottom inset.
				tt.MoveTo(ui.Point{X: 40, Y: 174})
				tt.Press(ui.Point{X: 40, Y: 174}, 0)
				tt.MoveTo(ui.Point{X: 188, Y: 174})
				tt.Release(ui.Point{X: 188, Y: 174})
				if state.X() != state.MaxX() || state.X() == 0 {
					t.Fatalf("horizontal inset track drag: %v of %v", state.X(), state.MaxX())
				}
			}
		}
	}
}
