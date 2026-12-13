package ui

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/internal/reactive"
)

// Interaction is something the user did that an element acted on, a click
// or a key, and how long its result took to show: from the input to the
// end of the frame that showed it, through the fetches it started and
// the work held for it.
type Interaction struct {
	// Kind is what the user did: "click", "tap" or "key".
	Kind string
	// Role is the role of the element acted on, RoleGroup for a key
	// nothing had the focus for, as a window's shortcut. Its text is
	// never told.
	Role AccessRole
	// Key is the key pressed, with its modifiers, for a key. A key that
	// types is never told.
	Key KeyShortcut
	// Start is when the input came, on the window's clock.
	Start time.Time
	// Latency is how long the input took to show its result.
	Latency time.Duration
	// Waited is how many fetches (NewAsync) and holds (HoldInteraction)
	// it waited for.
	Waited int
	// Complete is false when it ended before its result showed: another
	// input took its place, or it waited 30 seconds.
	Complete bool
}

// interactionCap is how long an interaction waits for its result before
// it is told incomplete.
const interactionCap = 30 * time.Second

// slowInteractionHook is OnSlowInteraction's hook, with the functions that
// follow interactions: the engine reaches them only through it, so that
// apps that never call OnSlowInteraction link none of them.
type slowInteractionHook struct {
	threshold time.Duration
	fn        func(Interaction)
	// event starts following an input that may act, and returns what runs
	// as it was handled, nil for one that cannot.
	event func(e *engine, ev *platform.SurfaceEvent) (done func())
	// acted says an element, id (0 for none), acted on the input.
	acted func(e *engine, id nodeID)
	// frame ends a frame.
	frame func(e *engine)
	// hold has the interaction wait for work, until release runs on the
	// main thread; nil while there is no interaction to wait.
	hold func(e *engine) (release func())
}

var slowInteraction atomic.Pointer[slowInteractionHook]

// OnSlowInteraction calls fn on the UI thread after any window's click,
// tap or key an element acted on whose result took at least threshold to
// show, as slow work in a handler, a fetch (NewAsync) the input started,
// or a change marked for a frame no one asked for, which shows only with
// a later frame. About 100 ms is where users notice. Work a handler starts on its own
// goroutines is waited for only when it holds the interaction
// (HoldInteraction). A later call replaces the earlier one; nil removes
// it. fn should not block: it holds up the window.
func OnSlowInteraction(threshold time.Duration, fn func(Interaction)) {
	if fn == nil {
		slowInteraction.Store(nil)
		return
	}
	slowInteraction.Store(&slowInteractionHook{
		threshold: threshold, fn: fn,
		event: interactionEvent, acted: interactionActed, frame: interactionFrame, hold: interactionHold,
	})
}

// HoldInteraction has the interaction being handled, or the one whose
// result is still to show, wait until release is called: for work a
// handler starts on a goroutine of its own, which posts its result
// (Post) before releasing it. Call it on the main thread, as in an event
// handler; release is safe from any goroutine, and once is enough.
// Without OnSlowInteraction's hook it does nothing.
func (c *Context) HoldInteraction() (release func()) {
	h := slowInteraction.Load()
	if h == nil {
		return func() {}
	}
	held := h.hold(c.e)
	if held == nil {
		return func() {}
	}
	var once sync.Once
	return func() { once.Do(func() { c.e.host.post(held) }) }
}

// interactions follows a window's interactions.
type interactions struct {
	// next is the interaction of the input being handled, until it ends;
	// open is the last whose result is still to show.
	next, open *interaction
	// key is the key of the input being handled.
	key KeyShortcut
}

type interaction struct {
	Interaction
	acted bool
	// holds counts what it waits for, stop stops its cap's timer, and
	// done says it was told or dropped.
	holds int
	stop  func()
	done  bool
}

func interactionsOf(e *engine) *interactions {
	s, _ := e.inter.(*interactions)
	if s == nil {
		s = &interactions{}
		e.inter = s
	}
	return s
}

func interactionEvent(e *engine, ev *platform.SurfaceEvent) func() {
	if e.handling > 1 || e.offscreen {
		return nil
	}
	kind, key := "click", KeyShortcut{}
	switch ev.Kind {
	case platform.PointerUp:
		if ev.Touch {
			kind = "tap"
		}
	case platform.KeyPressed, platform.KeyReleased:
		kind, key = "key", KeyShortcut{Mods: Modifiers(ev.Mods), Key: Key(ev.Key)}
	case platform.AccessAction:
	default:
		return nil
	}
	s := interactionsOf(e)
	s.key = key
	s.next = &interaction{Interaction: Interaction{Kind: kind, Start: e.clock()}}
	return func() {
		it := s.next
		s.next = nil
		if !it.acted {
			// Nothing acted on it: what it held waits for nothing.
			it.done = true
			return
		}
		if s.open != nil {
			s.end(e, s.open, false)
		}
		s.open = it
		s.settle(e, it)
	}
}

func interactionActed(e *engine, id nodeID) {
	s, _ := e.inter.(*interactions)
	if s == nil || s.next == nil || s.next.acted {
		return
	}
	it := s.next
	it.acted = true
	if x := e.ext[id]; id != 0 && x != nil {
		it.Role = x.role
	}
	it.Key = s.key
}

func interactionFrame(e *engine) {
	s, _ := e.inter.(*interactions)
	if s == nil || s.open == nil {
		return
	}
	if it := s.open; it.holds == 0 {
		s.end(e, it, true)
	}
}

func interactionHold(e *engine) func() {
	s, _ := e.inter.(*interactions)
	if s == nil {
		return nil
	}
	it := s.next
	if it == nil {
		it = s.open
	}
	if it == nil || it.done {
		return nil
	}
	it.holds++
	it.Waited++
	return func() {
		if it.done {
			return
		}
		// What the result woke runs first, as in a Tester's handler,
		// which runs it only as the handler returns.
		reactive.Flush()
		it.holds--
		s.settle(e, it)
	}
}

// settle ends it if nothing it waits for is left: no work it holds and no
// frame to come, nor anything changed for a frame no one asked for, which
// a later frame then shows (a repaint missed). While it waits, its cap
// runs. A change that marks nothing for a frame, as a painter reading a
// plain variable, cannot be told from a result that changed nothing: it
// ends here.
func (s *interactions) settle(e *engine, it *interaction) {
	if it != s.open || it.done {
		return
	}
	if it.holds == 0 && !e.inFrame && !e.asked && !e.needsFrame() {
		s.end(e, it, true)
		return
	}
	if it.stop == nil {
		it.stop = e.schedule(interactionCap, func() { s.end(e, it, false) })
	}
}

// end tells OnSlowInteraction's hook of it, if it was slow.
func (s *interactions) end(e *engine, it *interaction, complete bool) {
	if it.done {
		return
	}
	it.done = true
	if s.open == it {
		s.open = nil
	}
	if it.stop != nil {
		it.stop()
	}
	it.Latency, it.Complete = e.clock().Sub(it.Start), complete
	if h := slowInteraction.Load(); h != nil && it.Latency >= h.threshold {
		h.fn(it.Interaction)
	}
}
