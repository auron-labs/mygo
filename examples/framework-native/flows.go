//go:build flow

// What the flow tests (flow_test.go) drive the app through. Only builds with
// the "flow" tag have it, never a release.
package main

import (
	"github.com/auron-labs/mygo/apptest/flow"
	_ "github.com/auron-labs/mygo/plugins/automation"
)

func init() { //nolint:gochecknoinits // The stand-in for a phone replaces the desktop before main makes it.
	flow.Install()
}
