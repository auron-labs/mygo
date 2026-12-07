package main

import (
	"mygo-framework/locales"

	"github.com/auron-labs/mygo/onevra/components"
)

// homePage greets the user. It reads the shared state and nothing else.
func homePage(s *screen) {
	p := s.prefs.Get()
	components.Text(locales.HomeWelcome(appName)).FontSize(22).Bold().Wrap()
	components.Text(locales.HomeHint()).Wrap()
	components.Text(locales.HomeProfile(p.Profile)).Wrap()
}
