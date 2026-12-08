package main

import (
	"math"

	"github.com/auron-labs/mygo/ui"
)

const (
	// railBreakpoint is the window width below which the sidebar shrinks to an
	// icon-only rail. The shell has no breakpoint of its own.
	railBreakpoint = 720
	// railWidth is the rail's width, and the shell's minimum sidebar width.
	railWidth = 64
	// defaultLeftWidth is the sidebar's width until the user drags it.
	defaultLeftWidth = 240
	// The window's default and minimum sizes. The minimum is narrower than
	// railBreakpoint so the rail is reachable.
	defaultWidth, defaultHeight = 960, 640
	minWidth, minHeight         = 520, 480
)

// leftHost is the part of sidebar.Shell that sizes the sidebar. The window
// passes its shell; headless views pass staticLeft. LeftWidth reads as a
// signal where it is read in a binding.
type leftHost interface {
	LeftWidth() float32
	SetLeftWidth(width float32)
}

// staticLeft is a leftHost without a window, for the headless views.
type staticLeft struct{ width *ui.Signal[float32] }

func newStaticLeft(width float32) *staticLeft { return &staticLeft{ui.NewSignal(width)} }

func (h *staticLeft) LeftWidth() float32     { return h.width.Get() }
func (h *staticLeft) SetLeftWidth(w float32) { h.width.Set(w) }

// followRail keeps the sidebar at the width of the window: the rail's below
// railBreakpoint, the user's above it. It remembers the width the user chose
// when the rail takes over and restores it when the window widens again, and
// undoes a drag of the rail's separator. It only calls SetLeftWidth when the
// width must change, since each call requests another frame.
func (s *screen) followRail() {
	if s.host == nil {
		return
	}
	type railState struct {
		rail  bool
		width float32
	}
	ui.Watch(func() railState { return railState{s.compactWindow(), s.host.LeftWidth()} }, func(st, _ railState) {
		switch {
		case st.rail && !s.railActive:
			s.railActive = true
			if st.width > railWidth {
				s.expandedWidth = st.width
			}
			s.host.SetLeftWidth(railWidth)
		case st.rail && !sameWidth(st.width, railWidth):
			// The rail has a fixed width; undo a drag of the separator.
			s.host.SetLeftWidth(railWidth)
		case !st.rail && s.railActive:
			s.railActive = false
			if s.expandedWidth <= railWidth {
				s.expandedWidth = defaultLeftWidth
			}
			s.host.SetLeftWidth(s.expandedWidth)
		}
	})
}

func sameWidth(a, b float32) bool { return math.Abs(float64(a-b)) < 0.5 }
