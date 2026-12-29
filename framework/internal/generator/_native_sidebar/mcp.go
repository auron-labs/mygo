package main

import (
	"context"

	"github.com/auron-labs/mygo/framework/jobs"
	"github.com/auron-labs/mygo/framework/state"

	mygomcp "github.com/auron-labs/mygo/mygomcp"
	"github.com/auron-labs/mygo/onevra/theme"
)

// nativeFixture is the screen in a window of a desktop's size, and
// phoneFixture the same screen as a phone shows it, under its safe area.
func nativeFixture() mygomcp.Fixture {
	return mygomcp.Fixture{
		Name: appName, Width: defaultWidth, Height: defaultHeight,
		Factory: func() (func(), func(), error) { return newFixtureView(false) },
	}
}

func phoneFixture() mygomcp.Fixture {
	return mygomcp.Fixture{
		Name: appName + " (phone)", Device: "iPhone 17",
		Factory: func() (func(), func(), error) { return newFixtureView(true) },
	}
}

func newFixtureView(onPhone bool) (func(), func(), error) {
	manager := jobs.New(context.Background())
	// The harness never persists preferences.
	cell := state.NewCell(preferences{Units: unitsMetric, Theme: themeSystem, Profile: "Default"})
	saver := state.Autosave(cell, saveDelay, func(context.Context, preferences) error { return nil })
	s := (&screen{prefs: cell, saver: saver, jobs: manager, work: sampleImport, version: "dev", onPhone: onPhone}).init()
	cleanup := func() {
		_ = saver.Close(context.Background())
		_ = manager.Shutdown(context.Background())
	}
	return func() { theme.Apply(); s.view() }, cleanup, nil
}
