package sidebar

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestIconButton(t *testing.T) {
	for _, dark := range []bool{false, true} {
		clicks := 0
		disabled := ui.NewSignal(false)
		var buttonBounds ui.Rect
		var size float32
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.Root().Style(s.Background(s.Transparent))
			ui.Watch(func() float32 { return max(32, c.Theme().Rem(2)) }, func(v, _ float32) { size = v })
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Cursor(s.CursorText)).DragWindow().Children(func() {
				button := IconButton(lucide.Settings(), "Settings").Disabled(disabled).
					DrawOver(func(_ *ui.Painter, r ui.Rect) { buttonBounds = r })
				button.OnClick(func() {
					clicks++
				})
			})
		}, 200, 80)
		tt.SetDark(dark)
		r, ok := tt.Find("Settings")
		if !ok || r.W != 32 || r.H != 32 {
			t.Fatal("missing accessible square button", r)
		}
		alpha := func() uint8 { return tt.Image().RGBAAt(5, 40).A }
		tt.MoveTo(ui.Point{X: 150, Y: 50})
		if alpha() != 0 {
			t.Fatal("resting button has a face")
		}
		tt.MoveTo(ui.Point{X: 5, Y: 40})
		if tt.Cursor() != s.CursorDefault {
			t.Fatal("icon button inherited the titlebar cursor")
		}
		hover := alpha()
		if hover == 0 || hover == 255 {
			t.Fatal("hover must be translucent", hover)
		}
		tt.Press(ui.Point{X: 5, Y: 40}, 0)
		if alpha() <= hover || alpha() == 255 {
			t.Fatal("press must be a stronger translucent tint", alpha())
		}
		tt.Release(ui.Point{X: 5, Y: 40})
		if clicks != 1 {
			t.Fatal("click lost to draggable titlebar", clicks)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeySpace)
		if clicks != 3 {
			t.Fatal("keyboard activation failed", clicks)
		}
		disabled.Set(true)
		tt.Frame()
		if err := tt.Click("Settings"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if clicks != 3 || alpha() != 0 {
			t.Fatal("disabled button still reacts", clicks, alpha())
		}
		tt.SetPreferences(ui.Preferences{TextScale: 1.5})
		if r := buttonBounds; r.W != size || r.H != size {
			t.Fatal("button does not scale", r)
		}
	}
}
