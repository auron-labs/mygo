package main

import (
	"github.com/auron-labs/mygo/framework/jobs"
	"github.com/auron-labs/mygo/framework/state"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/ui"
)

// init makes what the view and its handlers share. It returns s.
func (s *screen) init() *screen {
	s.importMessage = ui.NewSignal("")
	s.update = ui.NewSignal[*mygo.Update](nil)
	return s
}

// follows are the signals of what changes off the main thread: the
// preferences, the save error and the jobs. Each is made when the view first
// reads it and follows its source as long as the window lasts, for every
// part of the view that reads it.
type follows struct {
	prefs   *ui.Signal[preferences]
	saveErr *ui.Signal[error]
	jobs    map[string]*ui.Signal[jobState]
}

// follow returns a signal of src, kept current as src changes on any
// goroutine.
func follow[T comparable](src state.Source[T]) *ui.Signal[T] {
	c := ui.Current()
	sig := ui.NewSignal(src.Get())
	src.Subscribe(func(T) { c.Post(func() { sig.Set(src.Get()) }) })
	return sig
}

// prefsSignal is the preferences as a signal.
func (s *screen) prefsSignal() *ui.Signal[preferences] {
	if s.follows.prefs == nil {
		s.follows.prefs = follow(state.Source[preferences](s.prefs))
	}
	return s.follows.prefs
}

// saveErrSignal is the autosaver's latest error as a signal.
func (s *screen) saveErrSignal() *ui.Signal[error] {
	if s.follows.saveErr == nil {
		s.follows.saveErr = follow(s.saver.Err())
	}
	return s.follows.saveErr
}

// pref returns a signal of one preference, which the view's controls edit
// before the cell reports the change.
func pref[T comparable](prefs *ui.Signal[preferences], get func(preferences) T) *ui.Signal[T] {
	sig := ui.NewSignal(get(prefs.Peek()))
	ui.Watch(func() T { return get(prefs.Get()) }, func(v, _ T) { sig.Set(v) })
	return sig
}

// jobState is the latest status of a job, with whether it ever started.
type jobState struct {
	jobs.Status
	started bool
}

// jobSignal returns a signal of the named job's status. It reads the manager
// when it applies a change, so it never shows an older status than one
// already delivered.
func (s *screen) jobSignal(name string) *ui.Signal[jobState] {
	if sig := s.follows.jobs[name]; sig != nil {
		return sig
	}
	c := ui.Current()
	read := func() jobState {
		status, started := s.jobs.Status(name)
		return jobState{status, started}
	}
	sig := ui.NewSignal(read())
	s.jobs.Subscribe(func(status jobs.Status) {
		if status.Name == name {
			c.Post(func() { sig.Set(read()) })
		}
	})
	if s.follows.jobs == nil {
		s.follows.jobs = map[string]*ui.Signal[jobState]{}
	}
	s.follows.jobs[name] = sig
	return sig
}
