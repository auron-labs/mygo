// Package shelltheme installs a shell's Theme option in its window.
package shelltheme

import (
	"reflect"

	"github.com/auron-labs/mygo/ui"
)

// Install has the window show what theme returns, now and whenever the
// signals it reads change. theme may pick by the window's appearance, as
// Onevra's palettes do, so Install asks it once under each appearance and
// gives the window the pair, which then follows the system's appearance.
// Themes of equal content leave the window as it is: a theme read from the
// window's own theme would otherwise be set again at every run it caused.
func Install(theme func() *ui.Theme) {
	if theme == nil {
		return
	}
	c := ui.Current()
	ui.WatchFunc(theme, func(_, _ *ui.Theme) {
		dark := c.Theme().Dark
		c.SetTheme(ui.LightTheme())
		light := theme()
		c.SetTheme(ui.DarkTheme())
		darkTheme := theme()
		if !dark {
			// SetThemes keeps the appearance the window ends this on.
			c.SetTheme(ui.LightTheme())
		}
		c.SetThemes(light, darkTheme)
	}, func(a, b *ui.Theme) bool { return reflect.DeepEqual(a, b) })
}
