package theme

import (
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// Onevra pairs warm white and warm charcoal surfaces with a terracotta accent.
	// Dark mode lifts the accent for legibility without changing its color family.
	// Spacing and font size keep following MyGo.
)

// LightPalette returns Onevra's light palette.
func LightPalette() *ui.Theme {
	t := ui.LightTheme()
	accent := style.Hex("#bd481b")
	black := style.RGB(0, 0, 0)
	t.Background = style.Hex("#fcfbf9")
	t.Surface = style.Hex("#fefefd")
	t.SurfaceHover = style.Hex("#eceae4")
	t.SurfacePressed = style.Hex("#d9d7d2")
	t.Border = style.Hex("#deded5")
	t.Text = style.Hex("#33332f")
	t.TextMuted = style.Hex("#72726a")
	t.Accent = accent
	t.AccentHover = accent.Mix(black, 0.12)
	t.AccentPressed = accent.Mix(black, 0.25)
	t.AccentText = style.Hex("#ffffff")
	t.Danger = style.Hex("#b4444c")
	// Amber complements the warm accent while remaining distinct from danger.
	t.Warning = style.Hex("#b45309")
	t.Success = style.Hex("#059669")
	t.Selection = style.RGBA(230, 101, 43, 0.22)
	t.Focus = style.RGBA(185, 71, 22, 0.55)
	t.Scrollbar = t.Text.Alpha(.30)
	t.Radius = 8
	return t
}

// DarkPalette returns Onevra's dark palette.
// MyGo widgets branch on the Dark flag, so it stays set.
func DarkPalette() *ui.Theme {
	t := ui.DarkTheme()
	t.Dark = true
	accent := style.Hex("#ed986e")
	black := style.RGB(0, 0, 0)
	white := style.RGB(255, 255, 255)
	t.Background = style.Hex("#211f1c")
	t.Surface = style.Hex("#2b2925")
	t.SurfaceHover = style.Hex("#36332e")
	t.SurfacePressed = style.Hex("#403c36")
	t.Border = style.Hex("#504b43")
	t.Text = style.Hex("#eeeae2")
	t.TextMuted = style.Hex("#bdb6aa")
	t.Accent = accent
	t.AccentHover = accent.Mix(white, 0.12)
	t.AccentPressed = accent.Mix(black, 0.12)
	t.AccentText = style.Hex("#291b14")
	t.Danger = style.Hex("#e58f95")
	// Muted semantic colors stay readable without overpowering the accent.
	t.Warning = style.Hex("#e6b567")
	t.Success = style.Hex("#79bea1")
	t.Selection = accent.Alpha(0.24)
	t.Focus = accent.Alpha(0.8)
	t.Scrollbar = t.Text.Alpha(.35)
	t.Radius = 8
	return t
}

// Palette returns Onevra's dark palette when dark is set, and its light
// palette otherwise. It ignores the desktop's preferences; see Onevra.
func Palette(dark bool) *ui.Theme {
	if dark {
		return DarkPalette()
	}
	return LightPalette()
}

// Onevra returns the palette matching the window's light or dark appearance,
// which follows mygo.Theme's source. Like MyGo's default theme, it follows the
// desktop's text scale and higher contrast; it keeps Onevra's own accent
// rather than the desktop's.
//
// Its signature fits a Shell's Theme option. Windows a Shell does not create
// install it with Apply.
func Onevra() *ui.Theme {
	c := ui.Current()
	return Follow(Palette(c.Theme().Dark), c.Preferences())
}

// Follow applies the desktop's text scale (multiplying FontSize) and higher
// contrast (moving Border and TextMuted toward Text, making Focus opaque, and
// strengthening Scrollbar) to t, as MyGo's default theme does.
//
// Follow mutates and returns t, so pass a fresh theme (one built per call), not
// a shared one. An app with its own palette can use it where it supplies a
// theme, such as a Shell's Theme option:
//
//	func() *ui.Theme { return theme.Follow(myTheme(c.Theme().Dark), ui.Current().Preferences()) }
//
// Or it can follow preference changes with ui.Watch:
//
//	ui.Watch(c.Preferences, func(p, _ ui.Preferences) {
//		c.SetThemes(theme.Follow(light(), p), theme.Follow(dark(), p))
//	})
func Follow(t *ui.Theme, p ui.Preferences) *ui.Theme {
	if p.HighContrast {
		t.Border = t.Border.Mix(t.Text, 0.45)
		t.TextMuted = t.TextMuted.Mix(t.Text, 0.4)
		t.Focus.A = 255
		t.Scrollbar = t.Scrollbar.Alpha(1.6)
	}
	if s := p.TextScale; s > 0 && s != 1 {
		t.FontSize *= s
	}
	return t
}

// Apply installs Onevra in the current window: its light and dark palettes
// follow the system's appearance, and its text scale and higher contrast
// follow the desktop's preferences as they change.
func Apply() {
	c := ui.Current()
	ui.Watch(c.Preferences, func(p, _ ui.Preferences) {
		c.SetThemes(Follow(LightPalette(), p), Follow(DarkPalette(), p))
	})
}
