package components

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// cardStackTester builds a stack of three cards. Reduced Motion settles
// cards at once, keeping the tests to a few frames.
func cardStackTester(state *CardStackState, events *[]CardStackEvent) *ui.Tester {
	if state.Decisions == nil {
		state.Decisions = NewCardStackState().Decisions
	}
	items := []CardStackItem{{ID: "a", Label: "Lisbon"}, {ID: "b", Label: "Porto"}, {ID: "c", Label: "Faro"}}
	for i := range items {
		label := items[i].Label
		items[i].Content = func(_ float32) { Text(label) }
	}
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.Palette(false))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			CardStack(state, CardStackOptions{Items: items, Label: "Trips", OnEvent: func(e CardStackEvent) {
				*events = append(*events, e)
			}})
		})
	}, 400, 500)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	return tt
}

func settleCardStack(tt *ui.Tester) {
	tt.Advance(time.Second)
	tt.Frame()
}

func TestCardStackButtonsDecideUndoAndReset(t *testing.T) {
	state := NewCardStackState()
	var events []CardStackEvent
	tt := cardStackTester(state, &events)
	tt.Frame()
	if _, ok := tt.Find("Lisbon, 1 of 3"); !ok {
		t.Fatal("top card not named with its position")
	}
	if err := tt.Click("Keep"); err != nil {
		t.Fatal(err)
	}
	settleCardStack(tt)
	if want := []CardStackDecision{{"a", CardRight}}; !slices.Equal(state.Decisions.Peek(), want) {
		t.Fatalf("decisions %v, want %v", state.Decisions.Peek(), want)
	}
	if len(events) != 1 || events[0] != (CardStackEvent{CardStackDecided, "a", CardRight}) {
		t.Fatalf("events %v", events)
	}
	if _, ok := tt.Find("Porto, 2 of 3"); !ok {
		t.Fatal("next card not on top")
	}
	if tt.HasText("Lisbon") {
		t.Fatal("thrown card still built after its flight")
	}
	if a := tt.Announcements(); len(a) == 0 || a[len(a)-1] != "Lisbon: Keep. 2 left." {
		t.Fatalf("announcements %q", a)
	}

	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	settleCardStack(tt)
	if len(state.Decisions.Peek()) != 0 || events[len(events)-1] != (CardStackEvent{CardStackUndone, "a", CardRight}) {
		t.Fatalf("undo left %v, events %v", state.Decisions.Peek(), events)
	}
	if _, ok := tt.Find("Lisbon, 1 of 3"); !ok {
		t.Fatal("undone card not back on top")
	}

	for _, action := range []string{"Pass", "Keep", "Pass"} {
		if err := tt.Click(action); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	settleCardStack(tt)
	if len(state.Decisions.Peek()) != 3 || !tt.HasText("All cards reviewed") {
		t.Fatalf("decisions %v; empty state shown %v", state.Decisions.Peek(), tt.HasText("All cards reviewed"))
	}
	if err := tt.Click("Start over"); err != nil {
		t.Fatal(err)
	}
	settleCardStack(tt)
	if len(state.Decisions.Peek()) != 0 || events[len(events)-1].Action != CardStackReset {
		t.Fatalf("reset left %v, events %v", state.Decisions.Peek(), events)
	}
	if _, ok := tt.Find("Lisbon, 1 of 3"); !ok || tt.HasText("All cards reviewed") {
		t.Fatal("reset did not deal the cards back")
	}
}

func TestCardStackDragThrowsOrReturns(t *testing.T) {
	state := NewCardStackState()
	var events []CardStackEvent
	tt := cardStackTester(state, &events)
	tt.Frame()
	r, ok := tt.Find("Lisbon, 1 of 3")
	if !ok {
		t.Fatal("no top card")
	}
	x, y := r.X+r.W/2, r.Y+r.H/4
	drag := func(dx float32) {
		tt.Press(ui.Point{X: x, Y: y}, 0)
		for i := 1; i <= 3; i++ {
			tt.Advance(16 * time.Millisecond)
			tt.MoveTo(ui.Point{X: x + dx*float32(i)/3, Y: y})
		}
		tt.Advance(16 * time.Millisecond)
		tt.Release(ui.Point{X: x + dx, Y: y})
		settleCardStack(tt)
	}

	// A short, slow drag springs back home.
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(16 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x - 30, Y: y})
	tt.Advance(200 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x - 30, Y: y})
	tt.Advance(200 * time.Millisecond)
	tt.Release(ui.Point{X: x - 30, Y: y})
	settleCardStack(tt)
	if len(state.Decisions.Peek()) != 0 {
		t.Fatalf("short drag decided %v", state.Decisions.Peek())
	}
	if back, _ := tt.Find("Lisbon, 1 of 3"); back.X != r.X || back.Y != r.Y {
		t.Fatalf("card not home: %+v, was %+v", back, r)
	}

	drag(-200)
	if want := []CardStackDecision{{"a", CardLeft}}; !slices.Equal(state.Decisions.Peek(), want) {
		t.Fatalf("far drag left decided %v", state.Decisions.Peek())
	}
	drag(200)
	if want := []CardStackDecision{{"a", CardLeft}, {"b", CardRight}}; !slices.Equal(state.Decisions.Peek(), want) {
		t.Fatalf("far drag right decided %v", state.Decisions.Peek())
	}
}

func TestCardStackKeys(t *testing.T) {
	state := NewCardStackState()
	var events []CardStackEvent
	tt := cardStackTester(state, &events)
	tt.Frame()
	if err := tt.Click("Trips"); err != nil {
		t.Fatal(err)
	}
	settleCardStack(tt)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	settleCardStack(tt)
	if want := []CardStackDecision{{"a", CardRight}, {"b", CardLeft}}; !slices.Equal(state.Decisions.Peek(), want) {
		t.Fatalf("arrow keys decided %v", state.Decisions.Peek())
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	settleCardStack(tt)
	if len(state.Decisions.Peek()) != 0 {
		t.Fatalf("undo keys left %v", state.Decisions.Peek())
	}
}

func TestCardStackCanceledDragReturns(t *testing.T) {
	state := NewCardStackState()
	var events []CardStackEvent
	tt := cardStackTester(state, &events)
	tt.Frame()
	r, ok := tt.Find("Lisbon, 1 of 3")
	if !ok {
		t.Fatal("no top card")
	}
	x, y := r.X+r.W/2, r.Y+r.H/4
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(16 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x + r.W, Y: y})
	tt.Advance(16 * time.Millisecond)
	tt.CancelPress()
	settleCardStack(tt)
	if len(state.Decisions.Peek()) != 0 || len(events) != 0 {
		t.Fatalf("canceled drag decided %v, events %v", state.Decisions.Peek(), events)
	}
}

func TestCardStackFollowsApplicationDecisions(t *testing.T) {
	state := NewCardStackState(CardStackDecision{"a", CardLeft})
	var events []CardStackEvent
	tt := cardStackTester(state, &events)
	tt.Frame()
	if _, ok := tt.Find("Porto, 2 of 3"); !ok || tt.HasText("Lisbon") {
		t.Fatal("initial decisions not applied")
	}
	state.Decisions.Set(nil)
	tt.Frame()
	settleCardStack(tt)
	if _, ok := tt.Find("Lisbon, 1 of 3"); !ok || len(events) != 0 {
		t.Fatalf("application undo not followed; events %v", events)
	}
	// A thrown card stays in flight until its fade ends.
	tt.SetPreferences(ui.Preferences{})
	state.Decisions.Set([]CardStackDecision{{"a", CardRight}})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("Lisbon") {
		t.Fatal("thrown card gone before its flight")
	}
	settleCardStack(tt)
	if tt.HasText("Lisbon") {
		t.Fatal("thrown card still built after its flight")
	}
}

// A finger drags the top card, as a phone sends it and as the raw touches of
// Linux and Windows touchscreens do beside the scrolling they make of them.
func TestCardStackFingerDrag(t *testing.T) {
	for _, touch := range []bool{false, true} {
		t.Run(fmt.Sprint("raw=", touch), func(t *testing.T) {
			state := NewCardStackState()
			var events []CardStackEvent
			tt := cardStackTester(state, &events)
			tt.Frame()
			r, ok := tt.Find("Lisbon, 1 of 3")
			if !ok {
				t.Fatal("no top card")
			}
			x, y := r.X+r.W/2, r.Y+r.H/4
			if touch {
				tt.Touch(1, ui.TouchBegan, ui.Point{X: x, Y: y})
				tt.Frame()
			} else {
				tt.FingerDown(ui.Point{X: x, Y: y})
			}
			for i := 1; i <= 3; i++ {
				tt.Advance(16 * time.Millisecond)
				if touch {
					tt.Touch(1, ui.TouchMoved, ui.Point{X: x - 200*float32(i)/3, Y: y})
					tt.Frame()
				} else {
					tt.FingerMove(ui.Point{X: x - 200*float32(i)/3, Y: y})
				}
			}
			tt.Advance(16 * time.Millisecond)
			if touch {
				tt.Touch(1, ui.TouchEnded, ui.Point{X: x - 200, Y: y})
			} else {
				tt.FingerUp(ui.Point{X: x - 200, Y: y})
			}
			settleCardStack(tt)
			if want := []CardStackDecision{{"a", CardLeft}}; !slices.Equal(state.Decisions.Peek(), want) {
				t.Fatalf("decisions %v, want %v", state.Decisions.Peek(), want)
			}
		})
	}
}

// The top card follows the pointer while it is held and is not decided by a
// short drag, with Motion on.
func TestCardStackCardFollowsThePointer(t *testing.T) {
	state := NewCardStackState()
	var events []CardStackEvent
	tt := cardStackTester(state, &events)
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()
	r, ok := tt.Find("Lisbon, 1 of 3")
	if !ok {
		t.Fatal("no top card")
	}
	x, y := r.X+r.W/2, r.Y+r.H/4
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(16 * time.Millisecond)
	tt.MoveTo(ui.Point{X: x + 60, Y: y})
	tt.Advance(16 * time.Millisecond)
	if held, _ := tt.Find("Lisbon, 1 of 3"); held.X < r.X+30 {
		t.Fatalf("card did not follow the pointer: %+v, was %+v", held, r)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Release(ui.Point{X: x + 60, Y: y})
	tt.Advance(2 * time.Second)
	if back, _ := tt.Find("Lisbon, 1 of 3"); math.Abs(float64(back.X-r.X)) > 1 || len(state.Decisions.Peek()) != 0 {
		t.Fatalf("card not back home: %+v, was %+v; decisions %v", back, r, state.Decisions.Peek())
	}
}
