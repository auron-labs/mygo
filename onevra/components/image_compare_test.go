package components

import (
	"fmt"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestImageCompareInteraction(t *testing.T) {
	for _, orientation := range []Orientation{Horizontal, Vertical} {
		t.Run(fmt.Sprint(orientation), func(t *testing.T) {
			position, changes := ui.NewSignal(float32(50)), 0
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(false))
				ImageCompare(position, func() { ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Label("before") }, func() { ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Label("after") },
					ImageCompareOptions{Orientation: orientation, AspectRatio: 1, BeforeLabel: "Before", AfterLabel: "After"}).
					Label("Compare").OnChange(func() { changes++ }).Style(style.Width(200))
			}, 300, 300)
			tt.Advance(time.Second)
			before, _ := tt.Find("before")
			after, _ := tt.Find("after")
			if before.W != 200 || before.H != 200 || after.W != 200 || after.H != 200 {
				t.Fatalf("both sides lay out at the frame's size: %+v %+v", before, after)
			}
			if !tt.HasText("Before") || !tt.HasText("After") {
				t.Fatal("missing captions")
			}
			r, ok := tt.Find("Compare")
			if !ok {
				t.Fatal("missing handle")
			}
			along := func(f float32) ui.Point {
				if orientation == Vertical {
					return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H*f}
				}
				return ui.Point{X: r.X + r.W*f, Y: r.Y + r.H/2}
			}
			// A press anywhere moves the divider there.
			at := along(.25)
			tt.ClickAt(at)
			if position.Peek() != 25 || changes != 1 {
				t.Fatalf("press: %v changes=%d", position.Peek(), changes)
			}
			// A drag tracks the pointer and clamps at the edges.
			tt.Press(at, 0)
			tt.MoveTo(along(.75))
			if position.Peek() != 75 {
				t.Fatalf("drag: %v", position.Peek())
			}
			beyond := ui.Point{X: r.X + r.W + 50, Y: r.Y + r.H + 50}
			tt.MoveTo(beyond)
			if position.Peek() != 100 {
				t.Fatalf("drag past the edge: %v", position.Peek())
			}
			tt.Release(beyond)

			back, forth, wrong := ui.KeyLeft, ui.KeyRight, ui.KeyDown
			if orientation == Vertical {
				back, forth, wrong = ui.KeyUp, ui.KeyDown, ui.KeyRight
			}
			tt.Key(0, back)
			if position.Peek() != 99 {
				t.Fatalf("arrow: %v", position.Peek())
			}
			tt.Key(ui.Shift, back)
			if position.Peek() != 89 {
				t.Fatalf("Shift+arrow: %v", position.Peek())
			}
			tt.Key(0, wrong)
			if position.Peek() != 89 {
				t.Fatal("wrong-axis key moved the divider")
			}
			tt.Key(0, ui.KeyPageDown)
			tt.Key(0, forth)
			if position.Peek() != 80 {
				t.Fatalf("PageDown and arrow: %v", position.Peek())
			}
			tt.Key(0, ui.KeyHome)
			if position.Peek() != 0 {
				t.Fatalf("Home: %v", position.Peek())
			}
			tt.Key(0, ui.KeyEnd)
			if position.Peek() != 100 {
				t.Fatalf("End: %v", position.Peek())
			}
			n := changes
			tt.Key(0, ui.KeyEnd)
			if changes != n {
				t.Fatal("no-op reported a change")
			}

			if u := tt.Untracked(); len(u) > 0 {
				t.Fatalf("untracked reads: %v", u)
			}

			// Double-clicking the settled handle restores the default, and the
			// held second press does not move it back.
			position.Set(30)
			tt.Advance(time.Second)
			at = along(.3)
			tt.ClickAt(at)
			tt.PressButton(at, 0, 2)
			tt.Frame()
			if position.Peek() != 50 {
				t.Fatalf("double-click: %v", position.Peek())
			}
			tt.Release(at)
			if position.Peek() != 50 {
				t.Fatalf("release after double-click: %v", position.Peek())
			}
		})
	}
}

func TestImageCompareRevealsBefore(t *testing.T) {
	for _, orientation := range []Orientation{Horizontal, Vertical} {
		t.Run(fmt.Sprint(orientation), func(t *testing.T) {
			position := ui.NewSignal(float32(150))
			tt := ui.NewTester(func() {
				ImageCompare(position, func() {
					ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(255, 0, 0)))
				}, func() {
					ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.RGB(0, 0, 255)))
				},
					ImageCompareOptions{Orientation: orientation, AspectRatio: -1}).Style(style.Width(200), style.Height(100))
			}, 200, 100)
			tt.Advance(time.Second)
			if position.Peek() != 150 {
				t.Fatal("clamping wrote back the position")
			}
			if p := tt.Image().RGBAAt(190, 90); p.R < 200 || p.B > 50 {
				t.Fatalf("an out-of-range position shows before everywhere: %v", p)
			}
			position.Set(25)
			tt.Advance(time.Second)
			// A quarter of the frame: 50 DIPs of its width, or 25 of its height.
			beforeAt, afterAt := ui.Point{X: 20, Y: 10}, ui.Point{X: 150, Y: 90}
			if p := tt.Image().RGBAAt(int(beforeAt.X), int(beforeAt.Y)); p.R < 200 || p.B > 50 {
				t.Fatalf("before behind the divider: %v", p)
			}
			if p := tt.Image().RGBAAt(int(afterAt.X), int(afterAt.Y)); p.B < 200 || p.R > 50 {
				t.Fatalf("after past the divider: %v", p)
			}
		})
	}
}

func TestImageCompareRejectsInvalidValues(t *testing.T) {
	nan := float32(0)
	nan /= nan
	for name, build := range map[string]func(){
		"nil": func() { ImageCompare(nil, nil, nil) },
		"nan": func() { ImageCompare(ui.NewSignal(nan), nil, nil) },
		"ratio": func() {
			ImageCompare(ui.NewSignal(float32(50)), nil, nil, ImageCompareOptions{AspectRatio: nan})
		},
		"double": func() {
			ImageCompare(ui.NewSignal(float32(50)), nil, nil, ImageCompareOptions{}, ImageCompareOptions{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			ui.NewTester(build, 100, 100)
		})
	}
}

// A finger drags the divider on a phone's touch screen, and the raw touches
// a Linux or Windows touchscreen sends drag it too. A touchpad's scrolling,
// which reports no touches, moves nothing.
func TestImageCompareFingerDrag(t *testing.T) {
	for _, orientation := range []Orientation{Horizontal, Vertical} {
		t.Run(fmt.Sprint(orientation), func(t *testing.T) {
			position := ui.NewSignal(float32(50))
			changed := false
			tt := ui.NewTester(func() {
				ImageCompare(position, func() { ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)) }, func() { ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)) },
					ImageCompareOptions{Orientation: orientation, AspectRatio: 1}).
					Label("Compare").OnChange(func() { changed = true }).Style(style.Width(200))
			}, 300, 300)
			tt.Frame()
			r, ok := tt.Find("Compare")
			if !ok {
				t.Fatal("comparison not found")
			}
			along := func(f float32) ui.Point {
				if orientation == Vertical {
					return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H*f}
				}
				return ui.Point{X: r.X + r.W*f, Y: r.Y + r.H/2}
			}
			tt.FingerDown(along(.25))
			tt.FingerMove(along(.75))
			tt.FingerUp(along(.75))
			if position.Peek() != 75 {
				t.Fatalf("finger drag set %v, want 75", position.Peek())
			}
			if !changed {
				t.Fatal("finger drag reported no change")
			}
			position.Set(50)
			changed = false
			tt.Frame()
			at := along(.5)
			if orientation == Vertical {
				tt.Scroll(at, 0, -50)
			} else {
				tt.Scroll(at, -50, 0)
			}
			if position.Peek() != 50 || changed {
				t.Fatalf("touchpad scroll set %v (changed %v), want no change", position.Peek(), changed)
			}
			tt.Touch(1, ui.TouchBegan, at)
			tt.Frame()
			at = along(.75)
			tt.Touch(1, ui.TouchMoved, at)
			tt.Frame()
			tt.Touch(1, ui.TouchEnded, at)
			if position.Peek() != 75 {
				t.Fatalf("touchscreen drag set %v, want 75", position.Peek())
			}
			if !changed {
				t.Fatal("touchscreen drag reported no change")
			}
		})
	}
}
