package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestIconButtonPlain(t *testing.T) {
	for _, dark := range []bool{false, true} {
		clicks := 0
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			c.Root().Style(s.Background(s.Transparent))
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				IconButton(lucide.Settings(), "Settings", IconButtonPlain).OnClick(func() {
					clicks++
				})
			})
		}, 200, 80)
		r, ok := tt.Find("Settings")
		if !ok || r.W != 32 || r.H != 32 {
			t.Fatalf("missing square icon button: %+v", r)
		}
		centre := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		sample := func() uint8 {
			return tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2)).A
		}
		tt.MoveTo(ui.Point{X: 190, Y: 70})
		if sample() != 0 {
			t.Fatal("resting button has a face")
		}
		tt.MoveTo(centre)
		hover := sample()
		if hover == 0 || hover == 255 {
			t.Fatalf("hover must be a translucent tint: %d", hover)
		}
		tt.Press(centre, 0)
		if sample() <= hover {
			t.Fatal("press must be a stronger translucent tint")
		}
		tt.Release(centre)
		if clicks != 1 {
			t.Fatalf("clicks=%d", clicks)
		}
	}
}

// TestIconButtonToolbarFace checks that the toolbar style keeps ButtonToolbar's
// raised, shadowed face instead of the plain tinted one.
func TestIconButtonToolbarFace(t *testing.T) {
	for _, dark := range []bool{false, true} {
		face, _, _, _ := toolbarFace(theme.Palette(dark))
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			IconButton(lucide.Settings(), "Settings", IconButtonToolbar)
		}, 200, 80)
		r, ok := tt.Find("Settings")
		if !ok || r.W != 32 || r.H != 32 {
			t.Fatalf("missing square icon button: %+v", r)
		}
		// Inside the horizontal padding, clear of the glyph and border.
		p := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
		if p.R != face.R || p.G != face.G || p.B != face.B {
			t.Fatalf("dark=%v: face %v, want %v", dark, p, face)
		}
	}
}
