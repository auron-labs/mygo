package components

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestSettingsPreservesHostBackground(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, narrow := range []bool{false, true} {
			for _, dialog := range []bool{false, true} {
				t.Run(fmt.Sprintf("%v/narrow=%v/dialog=%v", dark, narrow, dialog), func(t *testing.T) {
					state := SettingsState{}
					open, showSettings := ui.NewSignal(true), ui.NewSignal(false)
					backdrop := ui.NewSignal(s.RGB(0, 0, 0))
					var bounds ui.Rect
					tt := ui.NewTester(func() {
						c := ui.Current()
						c.SetTheme(theme.Palette(dark))
						ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(800), s.Height(600), s.Background(backdrop))
						build := func(panel ui.Element) {
							panel.Style(s.Width(700), s.Height(500), s.Padding(0), s.Gap(0)).DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
							ui.Show(showSettings, func() { Settings(&state, settingsFixture(), SettingsOptions{Narrow: narrow}) })
						}
						if dialog {
							Dialog(open, DialogOptions{}, build)
						} else {
							panel := ui.Column()
							panel.Children(func() { build(panel) })
						}
					}, 800, 600)
					sample := func(x float32) color.RGBA {
						t.Helper()
						tt.Advance(time.Second)
						// Empty space below the settings rows, clear of borders and controls.
						return tt.Image().RGBAAt(int(bounds.X+x), int(bounds.Y+bounds.H-60))
					}
					for _, bg := range []s.Color{s.RGB(0, 0, 0), s.RGB(255, 255, 255)} {
						backdrop.Set(bg)
						showSettings.Set(false)
						wantContent, wantNav := sample(500), sample(100)
						showSettings.Set(true)
						if got := sample(500); got != wantContent {
							t.Fatalf("content obscures host: got %v, want %v", got, wantContent)
						}
						if !narrow {
							got := sample(100)
							for i, channel := range []uint8{got.R, got.G, got.B} {
								want := []uint8{wantNav.R, wantNav.G, wantNav.B}[i]
								if delta := int(channel) - int(want); delta < -10 || delta > 10 {
									t.Fatalf("navigation obscures host: got %v, want near %v", got, wantNav)
								}
							}
						}
					}
				})
			}
		}
	}
}
