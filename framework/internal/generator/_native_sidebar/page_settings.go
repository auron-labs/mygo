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
	prefs := s.prefsSignal()
	compact := pref(prefs, func(p preferences) bool { return p.Compact })
	components.Checkbox(compact, locales.CompactSpacing()).Label(locales.CompactSpacingLabel()).OnChange(func() {
		s.prefs.Update(func(p *preferences) { p.Compact = compact.Peek() })
	})
	if !s.onPhone {
		closeToTray := pref(prefs, func(p preferences) bool { return p.CloseToTray })
		components.Checkbox(closeToTray, locales.CloseToTray()).Label(locales.CloseToTrayLabel()).OnChange(func() {
			s.prefs.Update(func(p *preferences) { p.CloseToTray = closeToTray.Peek() })
		})
	}
	units := pref(prefs, func(p preferences) string { return p.Units })
	ui.RadioGroup(func() {
		for _, option := range []struct{ value, label string }{{unitsMetric, locales.UnitsMetric()}, {unitsImperial, locales.UnitsImperial()}} {
			components.Radio(units, option.value, option.label).OnChange(func() {
				s.prefs.Update(func(p *preferences) { p.Units = units.Peek() })
			})
		}
	}).Label(locales.UnitsLabel())
	appearance := pref(prefs, func(p preferences) string { return p.Theme })
	ui.RadioGroup(func() {
		for _, option := range []struct{ value, label string }{{themeSystem, locales.ThemeSystem()}, {themeLight, locales.ThemeLight()}, {themeDark, locales.ThemeDark()}} {
			components.Radio(appearance, option.value, option.label).OnChange(func() {
				s.prefs.Update(func(p *preferences) { p.Theme = appearance.Peek() })
			})
		}
	}).Label(locales.ThemeLabel())
	if errorreport.Configured() {
		reports := pref(prefs, func(p preferences) bool { return p.ErrorReports })
		components.Checkbox(reports, locales.ErrorReports()).Label(locales.ErrorReportsLabel()).OnChange(func() {
			s.prefs.Update(func(p *preferences) { p.ErrorReports = reports.Peek() })
		})
	}
	components.Text(locales.PreferencesSavedAutomatically())
	saveErr := s.saveErrSignal()
	ui.Show(func() bool { return saveErr.Get() != nil }, func() { components.Text(locales.PreferencesSaveFailed()) })
	components.Button(locales.SaveSupportBundle(), components.ButtonSecondary).OnClick(s.saveSupportBundle)
}
