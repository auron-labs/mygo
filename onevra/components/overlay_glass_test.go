package components

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Glass must sample the backdrop while remaining close to the original surface
// color, including Tooltip's inverted palette. Existing interaction tests cover
// placement, dismissal, focus and caller overrides independently of rendering.
func TestOverlayGlassTint(t *testing.T) {
	for _, mode := range []bool{false, true} {
		for _, kind := range []string{"Dialog", "Popover", "Tooltip", "Select"} {
			t.Run(fmt.Sprintf("%v/%s", mode, kind), func(t *testing.T) {
				backdrop := s.RGB(0, 0, 0)
				open := true
				selected := "A"
				var bounds ui.Rect
				var tint s.Color
				tt := ui.NewTester(func() {
					c := ui.Current()
					c.SetTheme(theme.Palette(mode))
					tint = s.Palette.Background
					ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(480), s.Height(361), s.Background(backdrop))
					style := func(panel ui.Element) {
						// TODO(mygo 1.0): .Size is an attribute now: put s.Width(…), s.Height(…) in the element's Style, given a signal or a function of the state
						panel.Size(180, 120).DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
					}
					switch kind {
					case "Dialog":
						Dialog(&open, DialogOptions{}, style)
					case "Popover":
						anchor := Button("Anchor", ButtonSecondary).Style(s.Position(s.Absolute), s.Left(100), s.Top(160), s.Width(100), s.Height(32))
						style(Popover(anchor, &open, nil))
					case "Tooltip":
						tint = s.Palette.Text
						anchor := Button("Anchor", ButtonSecondary).Style(s.Position(s.Absolute), s.Left(100), s.Top(160))
						style(Tooltip(anchor, "Hint"))
					case "Select":
						sel := Select(&selected)
						// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Absolute is an attribute now: put s.Position(s.Absolute) in the element's Style, given a signal or a function of the state
						sel.Trigger.Label("Anchor").Absolute().Left(100).Top(160)
						sel.Popup(style)
					}
				}, 480, 361)
				if kind == "Tooltip" {
					tt.Key(0, ui.KeyTab)
				}
				if kind == "Select" {
					if err := tt.Click("Anchor"); err != nil {
						t.Fatal(err)
					}
				}
				sample := func() color.RGBA {
					t.Helper()
					tt.Frame()
					if bounds.W <= 0 || bounds.H <= 0 {
						t.Fatal("missing surface")
					}
					// TODO(mygo 1.0): .RGBAAt is not in 1.0: see docs/ui/migration.md
					return tt.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y+bounds.H/2))
				}
				dark := sample()
				if kind == "Dialog" || kind == "Popover" {
					palette := theme.LightPalette()
					if mode {
						palette = theme.DarkPalette()
					}
					edge := tt.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y))
					want := palette.Border
					if kind == "Dialog" {
						want = palette.Background.Mix(palette.Text, .25)
					}
					if edge.R != want.R || edge.G != want.G || edge.B != want.B {
						t.Fatalf("panel border = %v, want %v", edge, want)
					}
				}
				backdrop = s.RGB(255, 255, 255)
				light := sample()
				if dark == light {
					t.Fatal("surface is opaque: backdrop does not affect glass")
				}
				minBackdropDelta := 15
				if kind == "Dialog" {
					// Dialog uses a stronger tint than the other overlay panels.
					minBackdropDelta = 12
				}
				if kind != "Tooltip" && int(light.R)-int(dark.R) < minBackdropDelta {
					t.Fatalf("panel glass obscures its backdrop: dark=%v light=%v", dark, light)
				}
				for _, pixel := range []color.RGBA{dark, light} {
					for i, got := range []uint8{pixel.R, pixel.G, pixel.B} {
						want := []uint8{tint.R, tint.G, tint.B}[i]
						delta := int(got) - int(want)
						if delta < -40 || delta > 40 {
							t.Fatalf("surface lost theme tint: pixel=%v tint=%v", pixel, tint)
						}
					}
				}
			})
		}
	}
}
