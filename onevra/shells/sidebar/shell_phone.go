package sidebar

import (
	"strconv"

	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/onevra/internal/phone"
	"github.com/auron-labs/mygo/onevra/internal/shelltheme"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Tab is one destination of the phone's bottom tab bar, as the sidebar's
// navigation items are on a desktop. ShellOptions.Tabs builds them again when
// the signals it reads change, so selection and badges follow the
// application's route state.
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
	// No Clip: the tab bar's background extends past the column's box, under
	// the home indicator.
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(background)).Children(func() {
		ui.DynamicOn(s.pageGen.Get, func(int) {
			if s.page != nil {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), style.Background(background)).Children(func() { s.page() })
				return
			}
			ui.Column().Key("content").Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.Overflow(style.Clip)).Children(func() {
				if s.options.Content != nil {
					s.options.Content()
				}
			})
			ui.Dynamic(func() {
				if tabs := s.phoneTabs(); len(tabs) > 0 && anyTabSelected(tabs) {
					s.phoneTabBar(tabs)
				}
			})
		})
	})
	ui.Show(func() bool { return !s.hasPage.Get() }, func() {
		ui.DynamicOn(s.phoneTopBarMode, s.phoneTopBar)
	})
	s.toastViewport(phone.ToastOptions)
}

// PhoneView returns the phone layout of a shell with options, without a
// window, for headless tests of an application's phone screens. It draws the
// phone layout on every system.
func PhoneView(options ShellOptions) func() {
	s := newShell(options)
	return func() {
		shelltheme.Install(s.options.Theme)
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

// topBarMode is what the phone's top bar shows beside the title: the back
// button of a pushed screen or the actions of a tab's.
type topBarMode struct{ back, actions bool }

func (s *Shell) phoneTopBarMode() topBarMode {
	tabs := s.phoneTabs()
	pushed := len(tabs) > 0 && !anyTabSelected(tabs)
	return topBarMode{back: pushed && s.options.OnBack != nil, actions: !pushed && s.options.TopActions != nil}
}

// phoneTopBar floats over the content, as the desktop's header does, so
// content keeps one clearance, HeaderHeight, on every platform. It paints from
// the top of the window through the status bar's room, and its controls sit
// below the safe area. A pushed screen shows the back button instead of the
// top actions.
func (s *Shell) phoneTopBar(mode topBarMode) {
	c := ui.Current()
	if !mode.back && !mode.actions && s.options.ContentTitle == nil {
		return
	}
	safe := c.SafeArea()
	ui.Row().Key("top-bar").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Align(style.Center), style.Background(style.Palette.Background.Alpha(1)),
		style.Dynamic(func() style.Attr {
			in := safe.Get()
			return style.Of(style.Height(in.Top+headerHeight(c)), style.Padding(in.Top, max(4, in.Right), 4, max(4, in.Left)))
		})).Children(func() {
		if mode.back {
			iconButton(lucide.ChevronLeft(), l10n.In(c.Locale()).Text("goBack"), func(t *ui.Theme) float32 { return max(20, t.Rem(1.25)) }).OnClick(s.options.OnBack)
			// The system's back, as Android's button and the Back key, takes
			// the pushed screen away too.
			ui.Shortcut(0, ui.KeyBack, s.options.OnBack)
		}
		if s.options.ContentTitle != nil {
			ui.Row().Key("top-title").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip), style.Padding(0, 8, 0, 8)).Children(func() { s.options.ContentTitle() })
		} else {
			ui.Row().Style(style.Grow(1))
		}
		if mode.actions {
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
	safe := ui.Current().SafeArea()
	colors := s.options.TabBar
	background, selected, unselected := style.Palette.Surface, style.Palette.Accent, style.Palette.TextMuted
	if colors.Background.IsSet() {
		background = colors.Background
	}
	if colors.Selected.IsSet() {
		selected = colors.Selected
	}
	if colors.Unselected.IsSet() {
		unselected = colors.Unselected
	}
	barStyle := style.Of(
		style.Width(style.Fill), style.NoShrink(true), style.Background(background),
		style.Padding(func() style.Edges { return style.Pad(0, 0, safe.Get().Bottom, 0) }),
		style.Margin(func() style.Edges { return style.Pad(0, 0, -safe.Get().Bottom, 0) }),
	)
	if colors.TopBorder.IsSet() {
		barStyle = style.Of(barStyle, style.BorderWidth(1, 0, 0, 0), style.BorderColor(colors.TopBorder))
	}
	bar := ui.Row().Key("tab-bar").Style(barStyle).Role(ui.RoleTabList)
	bar.Hidden(func() bool { return safe.Get().Bottom > keyboardCoversBar })
	bar.Children(func() {
		for i, tab := range tabs {
			color := unselected
			if tab.Selected {
				color = selected
			}
			item := ui.Column().Key(i).Style(style.Grow(1), style.Basis(0), style.Align(style.Center), style.Justify(style.Center), style.Gap(2),
				themed(func(t *ui.Theme) style.Attr { return style.Height(max(52, t.Rem(3.5))) })).
				Role(ui.RoleTab).Label(tab.Label).Checked(tab.Selected)
			item.Children(func() {
				components.Icon(tab.Icon).Style(style.TextColor(color), themed(func(t *ui.Theme) style.Attr {
					return style.Of(style.Width(t.Rem(1.5)), style.Height(t.Rem(1.5)))
				}))
				if tab.Badge > 0 {
					components.Badge(strconv.Itoa(tab.Badge), components.BadgeOptions{Tone: components.BadgeAccent}).
						Style(style.Position(style.Absolute), style.Top(-6), style.Right(-14))
				}
				components.Text(tab.Label).Style(style.TextColor(color), style.NoWrap(true), themed(func(t *ui.Theme) style.Attr { return style.FontSize(t.Rem(.75)) }))
			})
			item.OnClick(func() {
				if !tab.Selected && tab.OnSelect != nil {
					tab.OnSelect()
				}
			})
		}
	})
}
