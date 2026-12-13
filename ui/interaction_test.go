package ui

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/internal/wait"
)

// interactionsSeen installs OnSlowInteraction's hook with no threshold for
// the test, and returns what it was told.
func interactionsSeen(t *testing.T) *[]Interaction {
	t.Helper()
	var got []Interaction
	OnSlowInteraction(0, func(i Interaction) { got = append(got, i) })
	t.Cleanup(func() { OnSlowInteraction(0, nil) })
	return &got
}

func onlyInteraction(t *testing.T, got []Interaction) Interaction {
	t.Helper()
	if len(got) != 1 {
		t.Fatalf("%d interactions told, want 1: %+v", len(got), got)
	}
	return got[0]
}

// A click whose handler changes what shows ends with the next frame.
func TestInteractionEndsWithTheFrameShowingIt(t *testing.T) {
	got := interactionsSeen(t)
	n := NewSignal(0)
	tt := NewTester(func() {
		Button("add").OnClick(func() { n.Set(n.Peek() + 1) })
		Text(func() string { return "count " + string(rune('0'+n.Get())) })
	}, 200, 100)

	if err := tt.Click("add"); err != nil {
		t.Fatal(err)
	}
	i := onlyInteraction(t, *got)
	if i.Kind != "click" || i.Role != RoleButton || !i.Key.IsZero() || i.Latency != refresh || !i.Complete || i.Waited != 0 {
		t.Errorf("interaction %+v, want a complete click of a button taking one frame", i)
	}
}

// A fetch the click started holds it until its result shows.
func TestInteractionWaitsForTheFetchItStarted(t *testing.T) {
	got := interactionsSeen(t)
	f := newFetcher()
	id := NewSignal("a")
	tt := NewTester(func() {
		user := NewAsync(id.Get, f.fetch)
		Button("next").OnClick(func() { id.Set("b") })
		Text(func() string { return "user " + user.Peek() })
		Text(func() string { return "shown " + user.Get() })
	}, 200, 100)
	land(t, tt, f.next(t), fetchReply{v: "A"})
	if len(*got) != 0 {
		t.Fatalf("a fetch nothing asked for told %+v", *got)
	}

	if err := tt.Click("next"); err != nil {
		t.Fatal(err)
	}
	c := f.next(t)
	if len(*got) != 0 {
		t.Fatalf("the click ended before its fetch: %+v", *got)
	}
	tt.Advance(300 * time.Millisecond)
	land(t, tt, c, fetchReply{v: "B"})
	i := onlyInteraction(t, *got)
	if i.Latency < 300*time.Millisecond || i.Waited != 1 || !i.Complete {
		t.Errorf("interaction %+v, want a complete one over 300 ms that waited for one fetch", i)
	}
	if !tt.HasText("shown B") {
		t.Errorf("texts %q", tt.Texts())
	}
}

// Work on a goroutine of the handler's own holds the interaction while
// the handler asked it to.
func TestHoldInteraction(t *testing.T) {
	got := interactionsSeen(t)
	result := NewSignal("")
	finish := make(chan struct{})
	finished := make(chan struct{})
	tt := NewTester(func() {
		Button("work").OnClick(func() {
			c := Current()
			release := c.HoldInteraction()
			go func() {
				<-finish
				c.Post(func() { result.Set("done") })
				release()
				close(finished)
			}()
		})
		Text(result)
	}, 200, 100)

	if err := tt.Click("work"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if len(*got) != 0 {
		t.Fatalf("told before the work was done: %+v", *got)
	}
	close(finish)
	wait.For(t, "the work released", finished)
	tt.Frame()
	i := onlyInteraction(t, *got)
	if i.Latency < 200*time.Millisecond || i.Waited != 1 || !i.Complete {
		t.Errorf("interaction %+v, want a complete one over 200 ms that waited once", i)
	}
}

// A result that marks nothing for a frame ends the interaction as it
// lands, rather than when some later frame comes.
func TestInteractionEndsAsAResultChangingNothingLands(t *testing.T) {
	got := interactionsSeen(t)
	f := newFetcher()
	id := NewSignal("a")
	var applied string
	tt := NewTester(func() {
		user := NewAsync(id.Get, f.fetch)
		Watch(user.Get, func(v, _ string) { applied = v })
		Button("next").OnClick(func() { id.Set("b") })
	}, 200, 100)
	land(t, tt, f.next(t), fetchReply{v: "A"})

	if err := tt.Click("next"); err != nil {
		t.Fatal(err)
	}
	c := f.next(t)
	tt.Advance(200 * time.Millisecond)
	// It lands with no frame after it, as in a window nothing asks one of.
	c.reply <- fetchReply{v: "B"}
	wait.Until(t, "the result posted", tt.h.pending)
	for _, fn := range tt.h.takePosted() {
		tt.e.handle(fn)
	}
	if applied != "B" {
		t.Fatalf("applied %q, want B", applied)
	}
	i := onlyInteraction(t, *got)
	if i.Latency < 200*time.Millisecond || i.Waited != 1 || !i.Complete {
		t.Errorf("interaction %+v, want a complete one ended as the result landed", i)
	}
	tt.Advance(time.Second)
	if len(*got) != 1 {
		t.Errorf("a later frame told %+v", (*got)[1:])
	}
}

// An interaction waiting longer than its cap is told incomplete.
func TestInteractionCapped(t *testing.T) {
	got := interactionsSeen(t)
	f := newFetcher()
	id := NewSignal("a")
	tt := NewTester(func() {
		user := NewAsync(id.Get, f.fetch)
		Button("next").OnClick(func() { id.Set("b") })
		Text(func() string { return "user " + user.Peek() })
	}, 200, 100)
	land(t, tt, f.next(t), fetchReply{v: "A"})

	if err := tt.Click("next"); err != nil {
		t.Fatal(err)
	}
	c := f.next(t)
	tt.Advance(interactionCap)
	i := onlyInteraction(t, *got)
	if i.Latency != interactionCap || i.Waited != 1 || i.Complete {
		t.Errorf("interaction %+v, want an incomplete one of %v", i, interactionCap)
	}
	land(t, tt, c, fetchReply{v: "B"})
	if len(*got) != 1 {
		t.Errorf("the capped interaction's fetch told %+v", (*got)[1:])
	}
}

// A new input takes the place of one still waiting, which is told
// incomplete.
func TestInteractionSupersededIsIncomplete(t *testing.T) {
	got := interactionsSeen(t)
	f := newFetcher()
	id := NewSignal("a")
	n := NewSignal(0)
	tt := NewTester(func() {
		user := NewAsync(id.Get, f.fetch)
		Button("next").OnClick(func() { id.Set("b") })
		Button("other").OnClick(func() { n.Set(1) })
		Text(func() string { return "user " + user.Peek() })
		Text(func() string { return string(rune('0' + n.Get())) })
	}, 200, 100)
	land(t, tt, f.next(t), fetchReply{v: "A"})

	if err := tt.Click("next"); err != nil {
		t.Fatal(err)
	}
	c := f.next(t)
	if err := tt.Click("other"); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 2 || (*got)[0].Complete || (*got)[0].Waited != 1 || !(*got)[1].Complete {
		t.Fatalf("told %+v, want the first incomplete, then the second complete", *got)
	}
	land(t, tt, c, fetchReply{v: "B"})
	if len(*got) != 2 {
		t.Errorf("the superseded interaction's fetch told %+v", (*got)[2:])
	}
}

// Without the hook nothing is followed.
func TestNoInteractionHookFollowsNothing(t *testing.T) {
	OnSlowInteraction(0, nil)
	tt := NewTester(func() {
		Button("add").OnClick(func() {})
	}, 200, 100)
	if err := tt.Click("add"); err != nil {
		t.Fatal(err)
	}
	if tt.e.inter != nil {
		t.Error("interactions were followed without a hook")
	}
}

// Keys that type are never told; a shortcut is, by its key.
func TestInteractionKeysNeverTellText(t *testing.T) {
	got := interactionsSeen(t)
	text := NewSignal("")
	saved := NewSignal(false)
	tt := NewTester(func() {
		Shortcut(Ctrl, KeyS, func() { saved.Set(true) })
		TextInput(text).Label("name")
		Text(func() string {
			if saved.Get() {
				return "saved"
			}
			return ""
		})
	}, 200, 100)
	if err := tt.Focus("name"); err != nil {
		t.Fatal(err)
	}
	*got = nil
	tt.Key(0, KeyA)
	tt.Type("secret")
	tt.Key(Shift, KeyB)
	if len(*got) != 0 {
		t.Fatalf("typing told %+v", *got)
	}
	tt.Key(Ctrl, KeyS)
	i := onlyInteraction(t, *got)
	if i.Kind != "key" || i.Key != (KeyShortcut{Mods: Ctrl, Key: KeyS}) || !i.Complete {
		t.Errorf("interaction %+v, want the Ctrl+S shortcut", i)
	}
}
