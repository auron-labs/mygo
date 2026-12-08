package sidebar

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestShellDialogWindowDrag(t *testing.T) {
	for _, replacement := range []bool{false, true} {
		open := ui.NewSignal(true)
		actions := 0
		var height float32
		content := func() {
			height = HeaderHeight()
			components.Dialog(open, components.DialogOptions{Label: "Modal"}, func(p ui.Element) {
				p.Style(style.Width(1000), style.Height(1000))
			})
		}
		s := newShell(ShellOptions{
			Content: content,
			ContentTitle: func() {
				components.Button("Header action", components.ButtonPrimary).OnClick(func() { actions++ })
			},
		})
		if replacement {
			s.SetPage(content)
		}
		tt := ui.NewTester(s.view, 820, 600)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		for _, x := range []float32{2, 100, 400, 818} {
			tt.ClickAt(ui.Point{X: x, Y: height / 2})
			tt.Press(ui.Point{X: x, Y: height / 2}, 0)
			tt.MoveTo(ui.Point{X: x + 10, Y: height + 10})
			tt.Release(ui.Point{X: x + 10, Y: height + 10})
			if !open.Peek() || actions != 0 || !s.LeftExpanded() {
				t.Fatal("modal header leaked input")
			}
		}
		r, ok := tt.Find("Modal")
		if !ok || r.Y < height-.5 {
			t.Fatalf("panel overlaps inherited strip: %+v", r)
		}
		tt.ClickAt(ui.Point{X: 2, Y: height + 10})
		if open.Peek() {
			t.Fatal("backdrop no longer dismisses dialog")
		}
	}
}
