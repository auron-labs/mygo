package command_test

import (
	"runtime"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/components/command"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func ExampleCommandDialog() {
	var state command.State
	var open bool
	var destination string
	inputSource := ""
	if runtime.GOOS == "darwin" {
		inputSource = command.InputSourceABC
	}
	items := []command.Item{{ID: "settings", Title: "Settings", Keywords: []string{"preferences"}}}
	view := func() {
		// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Shortcut(ui.Cmd, ui.KeyF, func() {
			open = true
		})
		command.CommandDialog(&open, &state, items, command.Options{
			// Omit this to show results immediately, even with an empty query.
			InputSource:    inputSource,
			ExpandOnSearch: true,
			OnActivate:     func(id string) { destination = id; open = false },
		}, components.DialogOptions{})
	}
	// Also call state.ReleaseInputSource on the UI thread before destroying
	// the host window. Normal dialog dismissal restores the source automatically.
	_ = view // Supply to a MyGo window or Onevra Shell content builder.
	_ = destination
}

func ExampleCommandView() {
	var state command.State
	items := []command.Item{{ID: "settings", Title: "Settings"}}
	view := func() {
		// A bounded parent, such as a panel window's content, sizes the view.
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			command.CommandView(&state, items, command.Options{
				OnActivate: func(id string) { /* Run id; hide the window if needed. */ },
			})
		})
	}
	// After showing a hidden host window, call state.Focus so typing reaches
	// search. Embedded hosts call state.ReleaseInputSource when removing the view.
	_ = view
}
