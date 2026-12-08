package sidebar

import (
	"testing"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestShellContentTitle(t *testing.T) {
	s, _ := fixture()
	var title ui.Rect
	s.options.ContentTitle = func() {
		ui.Text("Current document").Style(style.SingleLine(true), style.Grow(1), style.MinWidth(0)).DrawOver(func(_ *ui.Painter, r ui.Rect) { title = r })
	}
	tt := ui.NewTester(s.view, 820, 600)
	tt.SetTitleBar(ui.TitleBar{Height: 48, Left: 80})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if r := title; r.X != 236 || r.Y < 0 || r.Y+r.H > 48 {
		t.Fatal("title is not on the leading main-content titlebar", r)
	}
	for _, width := range []int{360, 820} {
		for _, scale := range []float32{1, 1.5, 2} {
			for _, leftOpen := range []bool{true, false} {
				title = ui.Rect{}
				s.SetLeftExpanded(leftOpen)
				tt.Resize(float32(width), 600)
				tt.SetPreferences(ui.Preferences{TextScale: scale, ReduceMotion: true})
				left, _ := tt.Find("Toggle sidebar")
				r := title
				if r.W == 0 {
					continue // no room left for it, as beside Windows' caption buttons: not drawn
				}
				if r.X < left.X+left.W || r.X+r.W > float32(width)-8 || r.Y < 0 || r.Y+r.H > max(48, 48*scale) {
					t.Fatalf("width=%d scale=%v left=%v: title overlaps controls: %+v, left %+v", width, scale, leftOpen, r, left)
				}
			}
		}
	}
	s.SetPage(func() {})
	tt.Frame()
	if tt.HasText("Current document") {
		t.Fatal("replacement page retained content title")
	}
	s.SetPage(nil)
	tt.Frame()
	if !tt.HasText("Current document") {
		t.Fatal("returning did not restore content title")
	}
}
