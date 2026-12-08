package main

import (
	"mygo-framework/locales"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// homePage greets the user. It reads the shared state and nothing else.
func homePage(s *screen) {
	prefs := s.prefsSignal()
	components.Text(locales.HomeWelcome(appName)).Style(style.FontSize(22), style.FontWeight(style.Bold))
	components.Text(locales.HomeHint())
	ui.Text(func() string { return locales.HomeProfile(prefs.Get().Profile) })
}
