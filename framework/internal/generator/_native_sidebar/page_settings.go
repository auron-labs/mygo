package main

import (
	"mygo-framework/locales"

	"github.com/auron-labs/mygo/framework/errorreport"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/ui"
)

// settingsPage edits the typed preferences. Controls bind to local copies and
// commit through the cell, which the autosaver persists.
func settingsPage(s *screen) {
	p := s.prefs.Get()
	compact := p.Compact
	components.Checkbox(&compact, locales.CompactSpacing()).Label(locales.CompactSpacingLabel()).OnChange(func() {
		s.prefs.Update(func(p *preferences) { p.Compact = compact })
	})
	if !s.onPhone {
		closeToTray := p.CloseToTray
		components.Checkbox(&closeToTray, locales.CloseToTray()).Label(locales.CloseToTrayLabel()).OnChange(func() {
			s.prefs.Update(func(p *preferences) { p.CloseToTray = closeToTray })
		})
	}
	units := p.Units
	ui.RadioGroup(func() {
		for _, option := range []struct{ value, label string }{{unitsMetric, locales.UnitsMetric()}, {unitsImperial, locales.UnitsImperial()}} {
			components.Radio(&units, option.value, option.label).OnChange(func() {
				s.prefs.Update(func(p *preferences) { p.Units = units })
			})
		}
	}).Label(locales.UnitsLabel())
	appearance := p.Theme
	ui.RadioGroup(func() {
		for _, option := range []struct{ value, label string }{{themeSystem, locales.ThemeSystem()}, {themeLight, locales.ThemeLight()}, {themeDark, locales.ThemeDark()}} {
			components.Radio(&appearance, option.value, option.label).OnChange(func() {
				s.prefs.Update(func(p *preferences) { p.Theme = appearance })
			})
		}
	}).Label(locales.ThemeLabel())
	if errorreport.Configured() {
		reports := p.ErrorReports
		components.Checkbox(&reports, locales.ErrorReports()).Label(locales.ErrorReportsLabel()).OnChange(func() {
			s.prefs.Update(func(p *preferences) { p.ErrorReports = reports })
		})
	}
	components.Text(locales.PreferencesSavedAutomatically()).Wrap()
	if s.saver.Err().Get() != nil {
		components.Text(locales.PreferencesSaveFailed()).Wrap()
	}
	if components.Button(locales.SaveSupportBundle(), components.ButtonSecondary).Clicked() {
		s.saveSupportBundle()
	}
}
