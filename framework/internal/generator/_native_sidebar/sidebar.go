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
		s.host = newStaticLeft(defaultLeftWidth)
	}
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(s.host.LeftWidth), style.NoShrink(true), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() { s.left() })
			ui.Column().Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(8)).Children(func() { s.footer() })
		})
		ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill)).Children(func() {
			ui.Row().Style(style.Position(style.Absolute), style.Top(0), style.Left(16), style.Height(sidebar.HeaderHeight), style.Align(style.Center)).Children(func() { s.contentTitle() })
			s.content()
		})
	})
}

// themed is a style that reads the window's theme, so a theme change restyles
// the element.
func themed(attrs func(t *ui.Theme) style.Attr) style.Attr {
	c := ui.Current()
	return style.Dynamic(func() style.Attr { return attrs(c.Theme()) })
}

// left is the navigation. It runs on the shell's frame, so it also keeps the
// sidebar's width in step with the window (see followRail).
func (s *screen) left() {
	s.followRail()
	ui.Column().Style(style.Width(style.Fill), style.PaddingTop(sidebar.HeaderHeight)).Children(func() {
		components.Sidebar().Children(func() {
			ui.DynamicOn(s.compactWindow, func(rail bool) {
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
	})
}

// navItem is one navigation entry: icon, label and optional count badge, or
// only the icon, with the label as tooltip, in the rail.
func (s *screen) navItem(r route, rail bool) {
	label := r.title()
	selected := func() bool { return s.current().id == r.id }
	count := func() int {
		if r.count == nil {
			return 0
		}
		return r.count(s)
	}
	var item ui.Element
	if rail {
		item = railItem(label, r.icon(), selected, count)
	} else {
		item = components.SidebarItemWithSlots(label, selected,
			func(size float32) {
				components.Icon(r.icon()).Style(style.Width(size), style.Height(size), style.TextColor(style.Palette.Accent))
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

// badge returns a trailing slot showing count while it is above zero.
func badge(count func() int) func(float32) {
	return func(_ float32) {
		ui.Show(func() bool { return count() > 0 }, func() {
			components.Badge(func() string { return strconv.Itoa(count()) }, components.BadgeOptions{Tone: components.BadgeAccent})
		})
	}
}

// railItem is an icon-only button. It keeps its label for accessibility and
// shows it as a tooltip.
func railItem(label string, icon *ui.SVG, selected func() bool, count func() int) ui.Element {
	b := ui.ButtonBase().Key(label).Checked(selected)
	b.Style(style.Width(style.Fill), style.Justify(style.Center), style.Align(style.Center), style.Background(style.Transparent), style.TextColor(style.Palette.Text),
		style.Checked(style.Background(style.Palette.Text.Alpha(.1))),
		themed(func(t *ui.Theme) style.Attr {
			return style.Of(style.Padding(t.Space(2)), style.Gap(t.Space(1)), style.Radius(t.Radius))
		}))
	b.Children(func() {
		components.Icon(icon).Style(style.TextColor(style.Palette.Accent), themed(func(t *ui.Theme) style.Attr {
			return style.Of(style.Width(t.Space(4.5)), style.Height(t.Space(4.5)))
		}))
		badge(count)(0)
	})
	components.Tooltip(b, label)
	return b
}

// footerState is what the sidebar's footer is built from: whether it is the
// rail's, and whose account it shows.
type footerState struct {
	rail    bool
	profile string
}

// footer is the sidebar's bottom area: the update prompt, account card,
// Settings and the version.
func (s *screen) footer() {
	prefs := s.prefsSignal()
	ui.Column().Style(style.Width(style.Fill), themed(func(t *ui.Theme) style.Attr { return style.Gap(t.Space(2)) })).Children(func() {
		ui.DynamicOn(func() footerState { return footerState{s.compactWindow(), prefs.Get().Profile} }, func(f footerState) {
			if f.rail {
				s.railFooter(f.profile)
				return
			}
			s.updateView()
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), themed(func(t *ui.Theme) style.Attr {
				return style.Of(style.Gap(t.Space(2)), style.Padding(t.Space(1), t.Space(2)))
			})).Children(func() {
				components.Avatar(f.profile, components.AvatarOptions{})
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
					components.Text(locales.AccountName(f.profile)).Style(style.FontWeight(style.Bold), style.SingleLine(true), style.Ellipsis("…"))
					components.Text(locales.AccountCaption()).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"))
				})
			})
			s.settingsItem(false)
			components.Text(locales.VersionLabel(s.version)).Style(style.TextColor(style.Palette.TextMuted),
				themed(func(t *ui.Theme) style.Attr { return style.Padding(t.Space(1), t.Space(2)) }))
		})
	})
}

func (s *screen) railFooter(profile string) {
	install := s.jobSignal(updateInstallJob)
	ui.Show(func() bool { return s.update.Get() != nil }, func() {
		sidebar.IconButton(lucide.Download(), locales.RailUpdateAvailable()).OnClick(func() {
			if status := install.Peek(); !status.started || status.State == jobs.Failed {
				s.installUpdate()
			}
		})
	})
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
// the shell shows as a pushed screen with back. The shell builds the bar again
// when the signals this reads change.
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
		sidebar.IconButton(r.icon(), locales.NavGoTo(r.title())).OnClick(func() { s.navigate(r.id) })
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

// compactWindow reports whether the window is narrower than the breakpoint. It
// reads the window's size as a signal.
func (s *screen) compactWindow() bool {
	return ui.Current().Size().Get().Width < railBreakpoint
}

// contentTitle is the top bar slot: the selected page's title.
func (s *screen) contentTitle() {
	ui.Text(func() string { return s.current().title() }).Style(style.FontWeight(style.Bold), style.SingleLine(true))
}

// content builds the selected page below the top bar. On a phone the router
// moves between pages, so a slide shows two of them at once.
func (s *screen) content() {
	if !s.onPhone {
		ui.DynamicOn(func() string { return s.current().id }, func(id string) { s.page(routeByID(id)) })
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
	prefs := s.prefsSignal()
	gap := func() float32 {
		if prefs.Get().Compact {
			return 8
		}
		return 24
	}
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(func() style.Edges { return style.Pad(sidebar.HeaderHeight()+16, 24, 24, 24) }), style.Gap(gap)).Children(func() { r.view(s) })
	})
}
