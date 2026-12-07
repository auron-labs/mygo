// Package demo contains a small application view shared by the harness and tests.
package demo

import (
	"time"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// State is owned by the caller's UI execution path.
type State struct {
	Editing   *ui.Signal[bool]
	Text      *ui.Signal[string]
	Submitted *ui.Signal[string]
	Ready     *ui.Signal[bool]
}

// New creates independent application state; View never recreates it.
func New() *State {
	return &State{Editing: ui.NewSignal(false), Text: ui.NewSignal(""), Submitted: ui.NewSignal(""), Ready: ui.NewSignal(false)}
}

func (s *State) submit() {
	s.Submitted.Set(s.Text.Get())
	s.Ready.Set(false)
	ui.Current().After(100*time.Millisecond, func() { s.Ready.Set(true) })
}

// View uses ordinary MyGo controls and handlers, without automation-specific routing.
func (s *State) View() {
	ui.Column().Children(func() {
		ui.Show(func() bool { return !s.Editing.Get() }, func() {
			ui.Button("Edit").Style(style.Width(200), style.Height(40)).OnClick(func() {
				s.Editing.Set(true)
			})
		}, func() {
			ui.TextInput(s.Text).Label("Message").Style(style.Width(200), style.Height(40))
			ui.Button("Submit").Style(style.Width(200), style.Height(40)).OnClick(s.submit)
			ui.Shortcut(ui.Cmd, ui.KeyEnter, s.submit)
			ui.Textf("Submitted: %s", s.Submitted)
			ui.Show(s.Ready, func() { ui.Text("Ready") })
		})
	})
}
