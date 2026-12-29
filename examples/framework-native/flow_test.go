package main

import (
	"testing"

	"github.com/auron-labs/mygo/examples/framework-notes/locales"

	"github.com/auron-labs/mygo/apptest/flow"
)

// TestPreferencesFlow is a user setting their preferences, on a phone.
func TestPreferencesFlow(t *testing.T) {
	f := flow.Start(t, flow.Options{})
	f.Screenshot("start")
	f.Tap(locales.CompactSpacingLabel())
	f.Tap(locales.UnitsImperial())
	f.Tap(locales.ThemeDark())
	for _, label := range []string{locales.CompactSpacingLabel(), locales.UnitsImperial(), locales.ThemeDark()} {
		f.Wait(label+" to be chosen", func() bool {
			n, ok := f.Find(label)
			return ok && n.Has("checked")
		})
	}
	f.Screenshot("chosen")
}
