package sidebar

import (
	"strconv"

	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/onevra/internal/phone"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Tab is one destination of the phone's bottom tab bar, as the sidebar's
// navigation items are on a desktop. ShellOptions.Tabs builds them per frame,
// so selection and badges follow the application's route state.
type Tab struct {
	// Icon draws above the label, sized by the bar, as a Lucide glyph.
	Icon *ui.SVG
	// Label names the destination, shown under the icon and to tools.
	Label string
	// Selected marks the destination the application is on; the bar
	// highlights it. While no tab is selected, the shell shows Content as a
	// pushed screen with back.
	Selected bool
	// Badge counts what is new at the destination; zero shows none.
	Badge int
	// OnSelect runs when the user taps the tab.
	OnSelect func()
}

// keyboardCoversBar is the window's bottom inset that tells a keyboard rather
// than the system's bar, as MyGo's ui/mobile.BottomBar tells it: the bar hides
// while one covers it.
const keyboardCoversBar = 120

// phoneView builds the phone's window: the system owns its chrome, so there is
// no header to drag, no caption buttons and no sidebars to resize. The routes
// the sidebar lists become tabs in a bottom bar, and the rest shows as pushed
// screens with back. MyGo's root already keeps content inside the safe area and
// fills the bars with the background, so only what draws over them applies
// Context.SafeArea itself: the top bar reaches into the status bar's room, the
// tab bar under the home indicator, and the toasts at their edge.
func (s *Shell) phoneView() {
	background := style.Palette.Background.Alpha(1)
	tabs := s.phoneTabs()
	pushed := len(tabs) > 0 && !anyTabSelected(tabs)
	// No Clip: the tab bar's background extends past the column's box, under
	// the home indicator.
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(background))
	root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if s.page != nil {
			// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Key(true).Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), style.Background(background)).Children(func() { s.page() })
			return
		}
		ui.Column().Key("content").Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.Overflow(style.Clip)).Children(func() {
			if s.options.Content != nil {
				s.options.Content()
			}
		})
		if !pushed && len(tabs) > 0 {
			s.phoneTabBar(tabs)
		}
	})
	if s.page == nil {
		s.phoneTopBar(pushed)
	}
	components.Toasts(phone.ToastOptions(s.options.Toasts))
}

// PhoneView returns the phone layout of a shell with options, without a
// window, for headless tests of an application's phone screens. It draws the
// phone layout on every system.
func PhoneView(options ShellOptions) func() {
	s := newShell(options)
	return func() {
		c := ui.Current()
		if s.options.Theme != nil {
			c.SetTheme(s.options.Theme())
		}
		s.phoneView()
	}
}

// phoneTabs reads the destinations of the frame, nil without the option.
func (s *Shell) phoneTabs() []Tab {
	if s.options.Tabs == nil {
		return nil
	}
	return s.options.Tabs()
}

// anyTabSelected reports whether one of the tabs is the route shown, whose
// absence tells a pushed screen instead.
func anyTabSelected(tabs []Tab) bool {
	for _, tab := range tabs {
		if tab.Selected {
			return true
		}
	}
	return false
}

// phoneTopBar floats over the content, as the desktop's header does, so
// content keeps one clearance, HeaderHeight, on every platform. It paints from
// the top of the window through the status bar's room, and its controls sit
// below the safe area. A pushed screen shows the back button instead of the
// top actions.
func (s *Shell) phoneTopBar(pushed bool) {
	c := ui.Current()
	back := pushed && s.options.OnBack != nil
	actions := !pushed && s.options.TopActions != nil
	if !back && !actions && s.options.ContentTitle == nil {
		return
	}
	t := c.Theme()
	// TODO(mygo 1.0): c.SafeArea() returns a ui.Reader[ui.Insets] in 1.0: read it with Get in a binding to follow it
	top, right, _, left := c.SafeArea()
	height := HeaderHeight()
	// TODO(mygo 1.0): .Height(top + height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(style.Palette.Background.Alpha(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(top) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key("top-bar").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Height(top+height), style.Align(style.Center), style.Background(style.Palette.
		Background.Alpha(1)), style.Padding(top, max(4, right), 4, max(4, left))).Children(func() {
		if back {
			b := iconButton(lucide.ChevronLeft(), l10n.In(c.Locale()).Text("goBack"), max(20, t.Rem(1.25)))
			// The system's back, as Android's button and the Back key, takes
			// the pushed screen away too: asking for the key this frame tells
			// MyGo the window takes it.
			// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
			key := c.Shortcut(0, ui.KeyBack)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() || key {
				s.options.OnBack()
			}
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if s.options.ContentTitle != nil {
			ui.Row().Key("top-title").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip), style.Padding(0, 8, 0, 8)).Children(func() { s.options.ContentTitle() })
		} else {
			ui.Row().Style(style.Grow(1))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if actions {
			ui.Row().Key("top-actions").Style(style.NoShrink(true), style.Gap(4)).Children(func() { s.options.TopActions() })
		}
	})
}

// phoneTabBar draws the bottom tab bar in Onevra's style: MyGo's
// ui/mobile.BottomBar layout with Lucide icons and the theme's colors, in the
// one window, so what the app draws — headless tests and tools included — sees
// it. The bar's background reaches the screen's edge under the home indicator,
// and it hides while the keyboard covers it, as the system's bar does.
func (s *Shell) phoneTabBar(tabs []Tab) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): c.SafeArea() returns a ui.Reader[ui.Insets] in 1.0: read it with Get in a binding to follow it
	_, _, bottom, _ := c.SafeArea()
	// TODO(mygo 1.0): .Padding(bottom) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Margin(-bottom) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Row().Key("tab-bar").Style(style.Width(style.Fill), style.NoShrink(true), style.Background(style.Palette.Surface), style.Padding(0, 0, bottom, 0), style.Margin(0, 0, -bottom, 0)).Role(ui.RoleTabList)
	if bottom > keyboardCoversBar {
		bar.Hidden(true)
		return
	}
	height := max(52, t.Rem(3.5))
	bar.Children(func() {
		for i, tab := range tabs {
			color := style.Palette.TextMuted
			if tab.Selected {
				color = style.Palette.Accent
			}
			// TODO(mygo 1.0): .Height(height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			item := ui.Column().Key(i).Style(style.Grow(1), style.Basis(0), style.Height(height), style.Align(style.Center), style.Justify(style.Center), style.Gap(2)).
				Role(ui.RoleTab).Label(tab.Label).Checked(tab.Selected)
			item.Children(func() {
				components.Icon(tab.Icon).Size(t.Rem(1.5), t.Rem(1.5)).TextColor(color)
				if tab.Badge > 0 {
					components.Badge(strconv.Itoa(tab.Badge), components.BadgeOptions{Tone: components.BadgeAccent}).
						Absolute().Top(-6).Right(-14)
				}
				components.Text(tab.Label).FontSize(t.Rem(.75)).TextColor(color).NoWrap()
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if item.Clicked() && !tab.Selected && tab.OnSelect != nil {
				tab.OnSelect()
			}
		}
	})
}
