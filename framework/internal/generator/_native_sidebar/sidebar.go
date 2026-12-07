package main

import (
	"mygo-framework/locales"
	"strconv"

	"github.com/auron-labs/mygo/framework/jobs"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/shells/sidebar"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// shellOptions describes the window. The window restores its size and position
// from StateKey; the defaults apply on the first launch. Tabs, TopActions and
// OnBack carry the phone's navigation; on desktops the sidebar carries it and
// the shell ignores them.
func (s *screen) shellOptions() sidebar.ShellOptions {
	return sidebar.ShellOptions{
		Title: appName, Hidden: true, StateKey: "main", Theme: theme.Onevra,
		Width: defaultWidth, Height: defaultHeight, MinWidth: minWidth, MinHeight: minHeight,
		LeftWidth: defaultLeftWidth, LeftMinWidth: railWidth,
		Left: s.left, LeftToolbar: s.footer, ContentTitle: s.contentTitle, Content: s.content,
		Tabs: s.tabs, TopActions: s.topActions, OnBack: s.back,
	}
}

// view lays out the same regions without a window, for the headless tests and
// the MCP fixture: the phone layout on a phone, otherwise the sidebar, whose
// width comes from s.host, as in the window.
func (s *screen) view() {
	if s.onPhone {
		if s.phoneUI == nil {
			s.phoneUI = sidebar.PhoneView(s.shellOptions())
		}
		s.phoneUI()
		return
	}
	if s.host == nil {
		s.host = &staticLeft{width: defaultLeftWidth}
	}
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		// TODO(mygo 1.0): .Width(s.host.LeftWidth()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(s.host.LeftWidth()), style.NoShrink(true), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() { s.left() })
			ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(8)).Children(func() { s.footer() })
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill)).Children(func() {
			ui.Row().Style(style.Position(style.Absolute), style.Top(0), style.Left(16), style.Height(sidebar.HeaderHeight()), style.Align(style.Center)).Children(func() { s.contentTitle() })
			s.content()
		})
	})
}

// left is the navigation. It runs on the shell's frame, so it also keeps the
// sidebar's width in step with the window (see syncRail).
func (s *screen) left() {
	rail := s.syncRail()
	ui.Column().Style(style.Width(style.Fill), style.Padding(sidebar.HeaderHeight(), 0, 0, 0)).Children(func() {
		components.Sidebar().Children(func() {
			items := func() {
				for _, r := range routes() {
					if r.inNav {
						s.navItem(r, rail)
					}
				}
			}
			if rail {
				items()
			} else {
				components.SidebarSection(locales.NavigationLabel(), items)
			}
		})
	})
}

// navItem is one navigation entry: icon, label and optional count badge, or
// only the icon, with the label as tooltip, in the rail.
func (s *screen) navItem(r route, rail bool) {
	label := r.title()
	selected := s.current().id == r.id
	count := 0
	if r.count != nil {
		count = r.count(s)
	}
	var item ui.Element
	if rail {
		item = railItem(label, r.icon(), selected, count)
	} else {
		item = components.SidebarItemWithSlots(label, selected,
			func(size float32) {
				components.Icon(r.icon()).Size(size, size).TextColor(style.Palette.Accent)
			},
			badge(count))
	}
	// The accessible label differs from the visible text so that tools can tell
	// the button from its text.
	item.Label(locales.NavGoTo(label))
	item.OnClick(func() {
		s.navigate(r.id)
	})
}

// badge returns a trailing slot showing count, or nil for none.
func badge(count int) func(float32) {
	if count <= 0 {
		return nil
	}
	return func(_ float32) {
		components.Badge(strconv.Itoa(count), components.BadgeOptions{Tone: components.BadgeAccent})
	}
}

// railItem is an icon-only button. It keeps its label for accessibility and
// shows it as a tooltip.
func railItem(label string, icon *ui.SVG, selected bool, count int) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Key(label).Style(style.Width(style.Fill), style.Justify(style.Center), style.Align(style.Center), style.Padding(t.Space(2)), style.Gap(t.Space(1)), style.Radius(t.Radius), style.Background(style.Transparent), style.TextColor(style.Palette.
		Text)).Selected(selected)

	if selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(style.Palette.Text.Alpha(.1))
	}
	b.Children(func() {
		size := t.Space(4.5)
		components.Icon(icon).Size(size, size).TextColor(style.Palette.Accent)
		if count > 0 {
			components.Badge(strconv.Itoa(count), components.BadgeOptions{Tone: components.BadgeAccent})
		}
	})
	components.Tooltip(b, label)
	return b
}

// footer is the sidebar's bottom area: the update prompt, account card,
// Settings and the version.
func (s *screen) footer() {
	c := ui.Current()
	rail := s.compactWindow()
	p := s.prefs.Get()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
		if rail {
			s.railFooter(p.Profile)
			return
		}
		s.updateView()
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(t.Space(2)), style.Padding(t.Space(1), t.Space(2))).Children(func() {
			components.Avatar(p.Profile, components.AvatarOptions{})
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				components.Text(locales.AccountName(p.Profile)).Bold().SingleLine().Ellipsis("…")
				components.Text(locales.AccountCaption()).TextColor(style.Palette.TextMuted).SingleLine().Ellipsis("…")
			})
		})
		s.settingsItem(false)
		components.Text(locales.VersionLabel(s.version)).TextColor(style.Palette.TextMuted).Padding(t.Space(1), t.Space(2))
	})
}

func (s *screen) railFooter(profile string) {
	if s.update != nil {
		b := sidebar.IconButton(lucide.Download(), locales.RailUpdateAvailable())
		if b.Clicked() {
			if status, started := s.jobs.Status(updateInstallJob); !started || status.State == jobs.Failed {
				s.installUpdate()
			}
		}
	}
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		components.Tooltip(components.Avatar(profile, components.AvatarOptions{}), locales.AccountName(profile))
	})
	s.settingsItem(true)
}

// settingsItem selects the Settings page.
func (s *screen) settingsItem(rail bool) {
	for _, r := range routes() {
		if r.id == pageSettings {
			s.navItem(r, rail)
		}
	}
}

// tabs lists the phone's tab bar: the sidebar's navigation routes, whose
// selection follows the current page. A footer route leaves none chosen, which
// the shell shows as a pushed screen with back.
func (s *screen) tabs() []sidebar.Tab {
	current := s.current().id
	var tabs []sidebar.Tab
	for _, r := range routes() {
		if !r.inNav {
			continue
		}
		count := 0
		if r.count != nil {
			count = r.count(s)
		}
		tabs = append(tabs, sidebar.Tab{
			Icon: r.icon(), Label: r.title(), Selected: r.id == current, Badge: count,
			OnSelect: func() { s.navigate(r.id) },
		})
	}
	return tabs
}

// topActions opens the footer routes from the phone's top bar, as the sidebar's
// footer does on a desktop.
func (s *screen) topActions() {
	for _, r := range routes() {
		if r.inNav {
			continue
		}
		if sidebar.IconButton(r.icon(), locales.NavGoTo(r.title())).Clicked() {
			s.navigate(r.id)
		}
	}
}

// back returns from a pushed footer route to the page before it. A launch that
// restores a footer route has no page before, and returns to Home.
func (s *screen) back() {
	s.syncPhoneRouter()
	if s.router.CanGoBack() {
		s.router.Back()
		return
	}
	s.navigate(routes()[0].id)
}

// compactWindow reports whether the window is narrower than the breakpoint.
func (s *screen) compactWindow() bool {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	return width < railBreakpoint
}

// contentTitle is the top bar slot: the selected page's title.
func (s *screen) contentTitle() {
	components.Text(s.current().title()).Bold().SingleLine()
}

// content builds the selected page below the top bar. On a phone the router
// moves between pages, so a slide shows two of them at once.
func (s *screen) content() {
	if !s.onPhone {
		s.page(s.current())
		return
	}
	s.syncPhoneRouter()
	s.router.View(func(r *ui.Route) {
		page := routes()[0]
		for _, candidate := range routes() {
			if r.Match("/" + candidate.id) {
				page = candidate
			}
		}
		r.Title(page.title())
		s.page(page)
	})
}

// page builds the page r in a scrolling column.
func (s *screen) page(r route) {
	gap := float32(24)
	if s.prefs.Get().Compact {
		gap = 8
	}
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(sidebar.HeaderHeight()+16, 24, 24, 24), style.Gap(gap)).Children(func() { r.view(s) })
	})
}
