// Package demo contains a small application view shared by the harness and tests.
package demo

import (
	"time"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// State is owned by the caller's UI execution path.
type State struct {
	Editing   bool
	Text      string
	Submitted string
	Ready     bool
	due       time.Time
}

// New creates independent application state; View never recreates it.
func New() *State { return &State{} }

// View uses ordinary MyGo controls and handlers, without automation-specific routing.
func (s *State) View() {
	c := ui.Current()
	ui.Column().Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !s.Editing {
			// TODO(mygo 1.0): this handler changes s.Editing, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Button("Edit").Style(style.Width(200), style.Height(40)).OnClick(func() {
				s.Editing = true
			})
			return
		}
		// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep s.Text in a *ui.Signal and pass it
		ui.TextInput(&s.Text).Label("Message").Style(style.Width(200), style.Height(40))
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		submit := ui.Button("Submit").Style(style.Width(200), style.Height(40)).Clicked()
		// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
		if c.Shortcut(ui.Cmd, ui.KeyEnter) || submit {
			s.Submitted = s.Text
			s.Ready = false
			s.due = c.Now().Add(100 * time.Millisecond)
		}
		if !s.due.IsZero() && !s.Ready {
			if !c.Now().Before(s.due) {
				s.Ready = true
			} else {
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(s.due.Sub(c.Now()))
			}
		}
		ui.Text("Submitted: " + s.Submitted)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if s.Ready {
			ui.Text("Ready")
		}
	})
}
