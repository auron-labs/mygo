package components

import (
	"fmt"
	"math"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func splitPane(label string) func() {
	return func() { ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Label(label) }
}

func TestSplitInteraction(t *testing.T) {
	for _, orientation := range []Orientation{Horizontal, Vertical} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprint(orientation, "/", dark), func(t *testing.T) {
				size, changes := ui.NewSignal(float32(100)), 0
				tt := ui.NewTester(func() {
					ui.Current().SetTheme(theme.Palette(dark))
					Split(size, splitPane("first"), splitPane("second"), SplitOptions{Orientation: orientation}).
						OnChange(func() { changes++ }).Style(style.Width(style.Fill), style.Height(style.Fill))
				}, 300, 300)
				a, _ := tt.Find("first")
				b, _ := tt.Find("second")
				if orientation == Horizontal && (a.W != 100 || b.X != 101 || b.W != 199) || orientation == Vertical && (a.H != 100 || b.Y != 101 || b.H != 199) {
					t.Fatalf("pane geometry: %+v %+v", a, b)
				}
				r, ok := tt.Find("Divider")
				if !ok {
					t.Fatal("missing divider")
				}
				x, y := r.X+r.W/2, r.Y+r.H/2
				cursor := style.CursorResizeEW
				key, wrong := ui.KeyRight, ui.KeyDown
				dx, dy := float32(30), float32(0)
				if orientation == Vertical {
					cursor, key, wrong = style.CursorResizeNS, ui.KeyDown, ui.KeyRight
					dx, dy = 0, 30
				}
				tt.MoveTo(ui.Point{X: x, Y: y})
				if tt.Cursor() != cursor {
					t.Fatal("wrong resize cursor")
				}
				from, to := ui.Point{X: x, Y: y}, ui.Point{X: x + dx, Y: y + dy}
				tt.Press(from, 0)
				tt.MoveTo(to)
				tt.Release(to)
				if size.Peek() != 130 || changes != 1 {
					t.Fatalf("drag: size=%v changes=%d", size.Peek(), changes)
				}
				tt.Key(0, wrong)
				if size.Peek() != 130 {
					t.Fatal("wrong-axis key resized panes")
				}
				tt.Key(0, key)
				if size.Peek() != 140 || changes != 2 {
					t.Fatalf("keyboard: %v, %d", size.Peek(), changes)
				}
			})
		}
	}
}

func TestSplitDefault(t *testing.T) {
	size, changes := ui.NewSignal(float32(100)), 0
	tt := ui.NewTester(func() {
		Split(size, splitPane("first"), nil, SplitOptions{Default: 400}).OnChange(func() { changes++ }).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 300, 300)
	r, _ := tt.Find("Divider")
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.ClickCount(p, 1)
	if size.Peek() != 100 || changes != 0 {
		t.Fatalf("single click: %v, %d", size.Peek(), changes)
	}
	// The pane shows within the limits however large the default is.
	tt.ClickCount(p, 2)
	if a, _ := tt.Find("first"); size.Peek() != 400 || a.W != 259 || changes != 1 {
		t.Fatalf("double click: %v, %v, %d", size.Peek(), a.W, changes)
	}
}

func TestSplitMinimaAndRoom(t *testing.T) {
	size := ui.NewSignal(float32(170))
	width := ui.NewSignal(float32(300))
	tt := ui.NewTester(func() {
		Split(size, splitPane("first"), nil, SplitOptions{FirstMin: 60, SecondMin: 30}).
			Style(style.Width(width), style.Height(240))
	}, 400, 300)
	width.Set(61)
	tt.Frame()
	a, _ := tt.Find("first")
	if a.W != 60 || size.Peek() != 170 {
		t.Fatalf("small container: %+v %v", a, size.Peek())
	}
	width.Set(300)
	tt.Frame()
	if a, _ = tt.Find("first"); a.W != 170 {
		t.Fatalf("preferred size not restored: %+v", a)
	}
	size.Set(0)
	tt.Frame()
	if a, _ = tt.Find("first"); a.W != 60 {
		t.Fatalf("size below the minimum: %+v", a)
	}
}

func TestSplitDisabled(t *testing.T) {
	size, changes := ui.NewSignal(float32(100)), 0
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Disabled(true).Children(func() {
			Split(size, nil, nil).OnChange(func() { changes++ }).Style(style.Width(style.Fill), style.Height(style.Fill))
		})
	}, 300, 300)
	from, to := ui.Point{X: 100, Y: 150}, ui.Point{X: 200, Y: 150}
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Release(to)
	tt.Key(0, ui.KeyRight)
	if size.Peek() != 100 || changes != 0 {
		t.Fatalf("disabled: %v %d", size.Peek(), changes)
	}
}

func TestSplitFocusAndCapture(t *testing.T) {
	for _, orientation := range []Orientation{Horizontal, Vertical} {
		size := ui.NewSignal(float32(100))
		tt := ui.NewTester(func() {
			Split(size, func() { Button("Before", ButtonOutline) }, func() { Button("After", ButtonOutline) }, SplitOptions{Orientation: orientation}).
				Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20))
		}, 300, 300)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Divider") {
			t.Fatal("divider missing from pane tab order")
		}
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Divider") {
			t.Fatal("Tab did not leave divider")
		}
		r, _ := tt.Find("Divider")
		at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		tt.Press(at, 0)
		if orientation == Horizontal {
			at.X = 500
		} else {
			at.Y = 500
		}
		tt.MoveTo(at)
		if size.Peek() != 219 {
			t.Fatalf("capture beyond pane: %v", size.Peek())
		}
		tt.Release(at)
		tt.MoveTo(ui.Point{})
		if size.Peek() != 219 {
			t.Fatal("capture retained after release")
		}
	}
}

func TestSplitInvalidInputs(t *testing.T) {
	valid := ui.NewSignal(float32(100))
	nan, inf := ui.NewSignal(float32(math.NaN())), ui.NewSignal(float32(math.Inf(1)))
	fnan, finf := float32(math.NaN()), float32(math.Inf(1))
	for _, test := range []struct {
		size    *ui.Signal[float32]
		options []SplitOptions
	}{
		{nil, nil},
		{nan, nil},
		{inf, nil},
		{valid, []SplitOptions{{FirstMin: -1}}},
		{valid, []SplitOptions{{SecondMin: fnan}}},
		{valid, []SplitOptions{{FirstMin: finf}}},
		{valid, []SplitOptions{{}, {}}},
		{valid, []SplitOptions{{Default: -1}}},
		{valid, []SplitOptions{{Default: finf}}},
	} {
		for name, build := range map[string]func(*ui.Signal[float32], func(), func(), ...SplitOptions) *SplitControl{"Split": Split, "SplitPercent": SplitPercent} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%s accepted invalid input", name)
					}
				}()
				ui.NewTester(func() { build(test.size, nil, nil, test.options...) }, 300, 300)
			}()
		}
	}
}

func TestSplitPercent(t *testing.T) {
	percent, width := ui.NewSignal(float32(25)), ui.NewSignal(float32(301))
	changes := 0
	tt := ui.NewTester(func() {
		SplitPercent(percent, splitPane("first"), nil, SplitOptions{FirstMin: 60, SecondMin: 30, Default: 40}).
			OnChange(func() { changes++ }).Style(style.Width(width), style.Height(201))
	}, 700, 400)
	a, _ := tt.Find("first")
	if a.W != 75 {
		t.Fatalf("share of 300: %+v", a)
	}
	// Both panes follow the room in proportion, without writing the share.
	width.Set(601)
	tt.Frame()
	if a, _ = tt.Find("first"); a.W != 150 || percent.Peek() != 25 || changes != 0 {
		t.Fatalf("share of 600: %+v %v %d", a, percent.Peek(), changes)
	}
	// The minimum applies without replacing the preferred share.
	width.Set(201)
	tt.Frame()
	if a, _ = tt.Find("first"); a.W != 60 || percent.Peek() != 25 {
		t.Fatalf("minimum: %+v %v", a, percent.Peek())
	}
	width.Set(601)
	tt.Frame()
	r, _ := tt.Find("Divider")
	p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(p, 0)
	p.X += 150
	tt.MoveTo(p)
	tt.Release(p)
	if percent.Peek() != 50 || changes != 1 {
		t.Fatalf("drag: %v %d", percent.Peek(), changes)
	}
	// Double-clicking the divider restores the default share.
	r, _ = tt.Find("Divider")
	p = ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.ClickCount(p, 2)
	if percent.Peek() != 40 {
		t.Fatalf("double click: %v", percent.Peek())
	}
}
