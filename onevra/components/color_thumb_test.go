package components

import (
	"fmt"
	"testing"
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestColorPlaneThumbOverhang(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, disabled := range []bool{false, true} {
			for _, corner := range [][2]float32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				t.Run(fmt.Sprint(dark, disabled, corner), func(t *testing.T) {
					value := ui.NewSignal(s.RGB(255, 0, 0))
					off, changes := ui.NewSignal(false), 0
					tt := ui.NewTester(func() {
						ui.Column().Style(s.Padding(30)).Disabled(off).Children(func() {
							ColorView(value).OnChange(func() { changes++ })
						})
					}, 360, 600)
					tt.SetDark(dark)
					r, _ := tt.Find("Saturation and brightness")
					cx, cy := r.X+r.W/2, r.Y+r.H/2
					x, y := r.X+corner[0]*r.W, r.Y+corner[1]*r.H
					tt.Press(ui.Point{X: cx, Y: cy}, 0)
					tt.MoveTo(ui.Point{X: x, Y: y})
					tt.Release(ui.Point{X: x, Y: y})
					before, count := value.Peek(), changes
					off.Set(disabled)
					tt.Advance(time.Second)
					// Start on the portion outside both edges of the plane.
					x += (corner[0]*2 - 1) * 4
					y += (corner[1]*2 - 1) * 4
					tt.Press(ui.Point{X: x, Y: y}, 0)
					tt.MoveTo(ui.Point{X: cx, Y: cy})
					tt.Release(ui.Point{X: cx, Y: cy})
					if disabled {
						if value.Peek() != before || changes != count {
							t.Fatal("disabled plane accepted thumb input")
						}
					} else if value.Peek() != s.RGB(128, 64, 64) || changes <= count || !tt.Focused("Saturation and brightness") {
						t.Fatalf("overhang drag did not focus/update plane: %v, changes=%d", value.Peek(), changes-count)
					}
				})
			}
		}
	}
}

func TestColorChannelOverhangSemantics(t *testing.T) {
	for _, hi := range []float64{1, 360} {
		for _, end := range []float64{0, hi} {
			for _, dark := range []bool{false, true} {
				value, disabled, changes := ui.NewSignal(end), ui.NewSignal(false), 0
				tt := ui.NewTester(func() {
					ui.Column().Style(s.Padding(30)).Disabled(disabled).Children(func() {
						colorChannel(value, hi, "Channel", func(p *ui.Painter, r ui.Rect) {
							p.Fill(r, s.RGB(200, 30, 100), 0)
						}).OnChange(func() { changes++ })
					})
				}, 300, 100)
				tt.SetDark(dark)
				r, _ := tt.Find("Channel")
				x, y := r.X+4, r.Y+r.H/2
				if end == hi {
					x = r.X + r.W - 4
				}
				tt.Press(ui.Point{X: x, Y: y}, 0)
				if value.Peek() != end || changes != 0 {
					t.Fatal("pressing the overhang changed an endpoint")
				}
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: y})
				tt.Release(ui.Point{X: r.X + r.W/2, Y: y})
				if value.Peek() != hi/2 || changes != 1 || !tt.Focused("Channel") {
					t.Fatalf("captured drag: value=%v changes=%d", value.Peek(), changes)
				}
				tt.Key(0, ui.KeyEnd)
				if value.Peek() != hi || changes != 2 {
					t.Fatal("keyboard behavior lost")
				}
				value.Set(end)
				disabled.Set(true)
				tt.Advance(time.Second)
				tt.Press(ui.Point{X: x, Y: y}, 0)
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: y})
				tt.Release(ui.Point{X: r.X + r.W/2, Y: y})
				if value.Peek() != end || changes != 2 {
					t.Fatal("disabled channel accepted overhang input")
				}
			}
		}
	}
}

// A finger drags the saturation/brightness plane and a hue strip on a phone's
// touch screen, and the raw touches a Linux or Windows touchscreen sends do
// too.
func TestColorViewFingerDrag(t *testing.T) {
	for _, touch := range []bool{false, true} {
		t.Run(fmt.Sprint("raw=", touch), func(t *testing.T) {
			value := ui.NewSignal(s.RGB(255, 0, 0))
			changes := 0
			var state *colorViewState
			tt := ui.NewTester(func() {
				v := ColorView(value).OnChange(func() { changes++ })
				state = v.state
			}, 360, 600)
			tt.Frame()
			down := func(p ui.Point) {
				if touch {
					tt.Touch(1, ui.TouchBegan, p)
					tt.Frame()
				} else {
					tt.FingerDown(p)
				}
			}
			move := func(p ui.Point) {
				if touch {
					tt.Touch(1, ui.TouchMoved, p)
					tt.Frame()
				} else {
					tt.FingerMove(p)
				}
			}
			up := func(p ui.Point) {
				if touch {
					tt.Touch(1, ui.TouchEnded, p)
				} else {
					tt.FingerUp(p)
				}
			}
			plane, ok := tt.Find("Saturation and brightness")
			if !ok {
				t.Fatal("missing plane")
			}
			down(ui.Point{X: plane.X + plane.W/2, Y: plane.Y + plane.H/2})
			move(ui.Point{X: plane.X - 10, Y: plane.Y + plane.H + 10})
			up(ui.Point{X: plane.X - 10, Y: plane.Y + plane.H + 10})
			if value.Peek() != s.RGB(0, 0, 0) || changes == 0 {
				t.Fatalf("plane drag set %v, changes=%d", value.Peek(), changes)
			}

			value.Set(s.RGB(255, 0, 0))
			changes = 0
			tt.Advance(time.Second)
			hue, ok := tt.Find("Hue")
			if !ok {
				t.Fatal("missing hue strip")
			}
			down(ui.Point{X: hue.X + 4, Y: hue.Y + hue.H/2})
			move(ui.Point{X: hue.X + hue.W/2, Y: hue.Y + hue.H/2})
			up(ui.Point{X: hue.X + hue.W/2, Y: hue.Y + hue.H/2})
			if c := value.Peek(); c.G == 0 || c.B == 0 || changes == 0 {
				t.Fatalf("hue drag set %v, changes=%d", c, changes)
			}
			if h := state.hsv.Peek().h; h < 170 || h > 200 {
				t.Fatalf("hue drag left hue at %v, want about half", h)
			}
		})
	}
}
