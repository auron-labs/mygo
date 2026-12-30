package chat

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestGrowingTurnBuildsOnlyWhatChanged(t *testing.T) {
	builds := map[string]int{}
	message := func(id string, version uint64) Step {
		return Step{ID: id, Version: version, Message: func() { builds[id]++; components.Text(id) }}
	}
	group := NewGroupState(false)
	work := func(version uint64, activities ...Activity) Step {
		return Step{ID: "work", Version: version, Title: "Work", Group: group, Activities: activities,
			Heading: func() { builds["heading"]++; components.Text("Reading") }}
	}
	call := func(id string, version uint64) Activity {
		return Activity{ID: id, Version: version, Action: id, Quiet: true, Trailing: func() { builds[id]++ }}
	}
	steps := options([]Step{message("first", 1), work(1, call("a", 1))})
	var state TurnState
	tt := ui.NewTester(func() {
		Turn(&state, TurnOptions{ID: "turn", Status: Running, StepsFunc: steps.Get})
	}, 400, 400)
	expect := func(what string, want map[string]int) {
		t.Helper()
		tt.Frame()
		for id, n := range want {
			if builds[id] != n {
				t.Errorf("%s: built %q %d times, want %d", what, id, builds[id], n)
			}
		}
	}
	if tt.HasExactText("a") {
		t.Fatal("the live group shows its rows before it is opened")
	}
	if err := tt.Click("Work"); err != nil {
		t.Fatal(err)
	}
	expect("at first", map[string]int{"first": 1, "heading": 1, "a": 1})

	steps.Set([]Step{message("first", 1), work(1, call("a", 1))})
	expect("the same steps", map[string]int{"first": 1, "heading": 1, "a": 1})

	steps.Set([]Step{message("first", 1), work(2, call("a", 1), call("b", 1))})
	expect("another activity", map[string]int{"first": 1, "heading": 2, "a": 1, "b": 1})

	steps.Set([]Step{message("first", 1), work(3, call("a", 2), call("b", 1))})
	expect("an activity's result", map[string]int{"first": 1, "heading": 3, "a": 2, "b": 1})

	steps.Set([]Step{message("first", 2), work(3, call("a", 2), call("b", 1)), message("last", 1)})
	expect("a step after it", map[string]int{"first": 2, "a": 2, "last": 1})
	if !tt.HasExactText("b") {
		t.Fatal("the group closed once it was no longer the live one")
	}
}

func TestTurnProgressAndFoldedContent(t *testing.T) {
	var state TurnState
	elapsed := ui.NewSignal("1s")
	builds := 0
	opts := options(TurnOptions{
		ID: "turn", Status: Waiting, Summary: "Worked",
		Steps:    []Step{{ID: "step", Message: func() { builds++; components.Text("Step") }}},
		Progress: func() { ui.Text(elapsed.Get) },
		Folded:   func() { components.Text("Warning") },
	})
	tt := ui.NewTester(turnView(&state, opts), 400, 400)
	elapsed.Set("2s")
	tt.Frame()
	if !tt.HasText("2s") || builds != 1 || tt.HasText("Warning") {
		t.Fatalf("progress did not follow its signal on its own: built the step %d times, texts %v", builds, tt.Texts())
	}
	opts.Update(func(o TurnOptions) TurnOptions {
		o.Status, o.Final = Completed, func() { components.Text("Answer") }
		return o
	})
	tt.Frame()
	if tt.HasText("2s") || tt.HasText("Step") || !tt.HasText("Warning") {
		t.Fatalf("a folded turn shows %v", tt.Texts())
	}
	if err := tt.Click("Worked"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Step") || tt.HasText("Warning") {
		t.Fatalf("an opened turn shows %v", tt.Texts())
	}
}

// inked reports whether anything is painted in r. It reads the pixels wholly
// inside r: one on its edge is shared with a neighbour where the layout lands
// between pixels, as a platform's font metrics may put it.
func inked(img *image.RGBA, r ui.Rect) bool {
	x0, y0 := int(math.Ceil(float64(r.X))), int(math.Ceil(float64(r.Y)))
	x1, y1 := int(math.Floor(float64(r.X+r.W))), int(math.Floor(float64(r.Y+r.H)))
	background := img.RGBAAt(x0, y0)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != background {
				return true
			}
		}
	}
	return false
}

func TestTurnRevealsActions(t *testing.T) {
	action := func(label string) View {
		return func() { components.Button(label, components.ButtonGhost) }
	}
	build := func() {
		ui.Column().Style(style.Padding(40, 0, 0, 0)).Children(func() {
			Turn(&TurnState{}, TurnOptions{
				ID: "turn", Status: Completed, Prompt: func() { components.Text("Question") }, PromptActions: action("Copy question"),
				Final: func() { components.Text("Answer") }, Actions: action("Copy answer"), RevealActions: true,
			})
		})
	}
	tt := ui.NewTester(build, 400, 400)
	shown := func(label string) bool {
		t.Helper()
		tt.Advance(time.Second)
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%q takes no room", label)
		}
		return inked(tt.Image(), r)
	}
	if shown("Copy question") || shown("Copy answer") {
		t.Fatal("actions show before they are asked for")
	}
	if err := tt.Hover("Question"); err != nil {
		t.Fatal(err)
	}
	if !shown("Copy question") {
		t.Error("pointing at the prompt does not show its actions")
	}
	if err := tt.Hover("Answer"); err != nil {
		t.Fatal(err)
	}
	if shown("Copy question") || !shown("Copy answer") {
		t.Error("pointing at the answer does not show its actions alone")
	}
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	if err := tt.Focus("Copy question"); err != nil {
		t.Fatal(err)
	}
	if !shown("Copy question") {
		t.Error("focusing a prompt's action does not show it")
	}

	tt = ui.NewTester(build, 400, 400)
	tt.SetPreferences(coarse())
	if !shown("Copy question") || !shown("Copy answer") {
		t.Error("actions stay hidden where nothing can hover")
	}
}

func TestConversationFollowsAfterDisclosureThatFits(t *testing.T) {
	var conversation ConversationState
	var opened ActivityState
	more := ui.NewSignal(float32(0))
	hidden := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ConversationWith(&conversation, ConversationOptions{JumpLabel: "Latest", JumpHidden: hidden.Get, Compact: true}, func() {
			ActivityRow(Activity{ID: "a", Action: "Read", Detail: "a.go", Quiet: true, State: &opened, Content: func() { components.Text("Output") }})
			ui.Box().Style(style.Height(more), style.NoShrink(true))
		})
	}, 300, 300)
	if err := tt.Click("Read a.go"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Output") {
		t.Fatal("the row did not open")
	}
	if _, ok := tt.Find("Latest"); ok {
		t.Fatal("offers to jump although the end is in view")
	}
	more.Set(900)
	tt.Frame()
	tt.Frame()
	if !conversation.AtLatest() {
		t.Fatal("stopped following")
	}
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, -200)
	if _, ok := tt.Find("Latest"); !ok {
		t.Fatal("no way back to the end")
	}
	hidden.Set(true)
	tt.Frame()
	if _, ok := tt.Find("Latest"); ok {
		t.Fatal("the button shows beside the host's own")
	}
}

func TestConversationBuildReachesLaterContent(t *testing.T) {
	var conversation ConversationState
	var state TurnState
	shown := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Conversation(&conversation, "Latest", func() {
			ui.Show(shown, func() {
				conversation.Build(func() {
					Turn(&state, TurnOptions{
						ID: "turn", Status: Completed, Summary: "Worked", Final: func() { components.Text("Answer") },
						Steps: []Step{{ID: "tall", Message: func() { ui.Box().Style(style.Height(900), style.NoShrink(true)) }}},
					})
				})
			})
		})
	}, 300, 300)
	shown.Set(true)
	tt.Frame()
	before, _ := tt.Find("Worked")
	if err := tt.Click("Worked"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if after, _ := tt.Find("Worked"); after.Y != before.Y {
		t.Fatalf("opening the turn moved its summary from %v to %v", before.Y, after.Y)
	}
}

func TestActivitiesStayWithinTheirTurn(t *testing.T) {
	state := NewActivityState(false)
	tt := ui.NewTester(func() {
		Turn(new(TurnState), TurnOptions{ID: "turn", Status: Running, Steps: []Step{{ID: "work", Title: "Work", Group: NewGroupState(true), Activities: []Activity{
			{ID: "a", Action: "Read", Quiet: true, State: state, Content: func() {}},
		}}}})
	}, 400, 400)
	row, ok := tt.Find("Read")
	if !ok || row.X+row.W > 400 {
		t.Fatalf("the activity at %v reaches past its turn, 400 wide", row)
	}
}

func TestGrowingActivitiesFollowTheirOwnVersion(t *testing.T) {
	builds := map[string]int{}
	call := func(id string, version uint64, detail string) Activity {
		return Activity{ID: id, Version: version, Action: id, Detail: detail, Quiet: true, Trailing: func() { builds[id]++ }}
	}
	step := func(activities ...Activity) []Step {
		return []Step{{ID: "work", Version: 1, Title: "Work", Group: NewGroupState(true), Activities: activities}}
	}
	steps := options(step(call("a", 1, "one"), call("b", 1, "same")))
	tt := ui.NewTester(func() {
		Turn(new(TurnState), TurnOptions{ID: "turn", Status: Running, StepsFunc: steps.Get})
	}, 400, 400)

	steps.Set(step(call("a", 1, "one"), call("b", 1, "same"), call("c", 1, "new")))
	tt.Frame()
	if !tt.HasText("new") {
		t.Fatalf("an activity that came does not show: %v", tt.Texts())
	}
	steps.Set(step(call("a", 2, "two"), call("b", 1, "same"), call("c", 1, "new")))
	tt.Frame()
	if !tt.HasText("two") || tt.HasText("one") {
		t.Fatalf("an activity that changed shows %v", tt.Texts())
	}
	steps.Set(step(call("a", 2, "two"), call("b", 1, "same")))
	tt.Frame()
	if tt.HasText("new") {
		t.Fatal("an activity that went still shows")
	}
	if builds["a"] != 2 || builds["b"] != 1 || builds["c"] != 1 {
		t.Fatalf("built the activities %v times", builds)
	}
}

func TestGrowingStepWithMessageAndActivitiesKeepsItsMessage(t *testing.T) {
	builds := 0
	both := func(detail string, version uint64) Step {
		return Step{ID: "both", Version: 1, Title: "Work", Group: NewGroupState(true),
			Message:    func() { builds++; components.Button("Focusable", components.ButtonGhost) },
			Activities: []Activity{{ID: "a", Version: version, Action: "Read", Detail: detail}}}
	}
	steps := options([]Step{both("before", 1)})
	tt := ui.NewTester(func() {
		Turn(new(TurnState), TurnOptions{ID: "turn", Status: Running, StepsFunc: steps.Get})
	}, 400, 400)
	if err := tt.Focus("Focusable"); err != nil {
		t.Fatal(err)
	}
	steps.Set([]Step{both("after", 2), {ID: "next", Message: func() { components.Text("Next") }}})
	tt.Frame()
	if !tt.HasText("Next") || !tt.HasText("after") {
		t.Fatalf("the turn did not grow: %v", tt.Texts())
	}
	if builds != 1 || !tt.Focused("Focusable") {
		t.Fatalf("built the message %d times, focused %v", builds, tt.Focused("Focusable"))
	}
}

func TestGrowingTurnWithoutStepsLeavesNoTraceOfThem(t *testing.T) {
	at := func(options TurnOptions, label string) ui.Rect {
		t.Helper()
		options.ID, options.Summary = "turn", "Worked"
		options.Prompt = func() { components.Text("Question") }
		tt := ui.NewTester(func() { Turn(new(TurnState), options) }, 400, 400)
		if tt.HasText("Worked") {
			t.Error("a turn without steps offers to unfold them")
		}
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("no %q in %v", label, tt.Texts())
		}
		return r
	}
	none := func() []Step { return nil }
	answer := func() { components.Text("Answer") }
	if got, want := at(TurnOptions{Status: Completed, Final: answer, StepsFunc: none}, "Answer"), at(TurnOptions{Status: Completed, Final: answer}, "Answer"); got != want {
		t.Errorf("the answer is at %v, want %v", got, want)
	}
	if got, want := at(TurnOptions{Status: Running, Working: "Working", StepsFunc: none}, "Working"), at(TurnOptions{Status: Running, Working: "Working"}, "Working"); got != want {
		t.Errorf("the working row is at %v, want %v", got, want)
	}
}

func TestActivitiesListedByAHostFollowTheirFields(t *testing.T) {
	activities := options([]Activity{{ID: "a", Action: "Run", Status: Running}})
	tt := ui.NewTester(func() {
		ui.For(activities, func(a Activity) string { return a.ID }, func(a Activity) { ActivityRow(a) })
	}, 400, 400)
	activities.Set([]Activity{{ID: "a", Action: "Ran", Status: Completed}})
	tt.Frame()
	if !tt.HasText("Ran") {
		t.Fatalf("the row shows %v", tt.Texts())
	}
}

func TestTurnMadeLaterStaysPutAsItOpens(t *testing.T) {
	var conversation ConversationState
	tall := func() { ui.Box().Style(style.Height(900), style.NoShrink(true)) }
	states := map[string]*TurnState{"one": {}, "two": {}}
	turns := options([]string{"one"})
	tt := ui.NewTester(func() {
		Conversation(&conversation, "Latest", func() {
			ui.For(turns, func(id string) string { return id }, func(id string) {
				call := Activity{ID: "call", Action: "Ran", Detail: id, State: NewActivityState(false), Content: tall}
				conversation.Build(func() {
					Turn(states[id], TurnOptions{
						ID: id, Status: Completed, Summary: "Worked on " + id, Final: func() { components.Text("Answer") },
						Steps: []Step{{ID: "work", Title: "Work of " + id, Group: NewGroupState(false), Activities: []Activity{
							{ID: "read", Action: "Read", Detail: id, State: NewActivityState(false), Content: tall},
						}}, {ID: "call", Message: func() { ActivityRow(call) }}},
					})
				})
			})
		})
	}, 300, 300)
	turns.Set([]string{"one", "two"})
	tt.Frame()
	// Each is made only once the one before it opened.
	for _, label := range []string{"Worked on two", "Work of two", "Read two", "Ran two"} {
		conversation.JumpToLatest()
		tt.Frame()
		before, _ := tt.Find(label)
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if after, _ := tt.Find(label); after.Y != before.Y {
			t.Fatalf("opening %q moved it from %v to %v", label, before.Y, after.Y)
		}
	}
}

func TestConversationFollowsAfterReadingAtTheEndOfARunningTurn(t *testing.T) {
	var conversation ConversationState
	opened := NewActivityState(false)
	rows := ui.NewSignal(float32(26))
	tt := ui.NewTester(func() {
		ConversationWith(&conversation, ConversationOptions{JumpLabel: "Latest", Compact: true}, func() {
			ui.Box().Style(style.Height(900), style.NoShrink(true))
			ui.Column().Children(func() {
				ActivityRow(Activity{ID: "a", Action: "Read", Quiet: true, State: opened, Content: func() {
					ui.Box().Style(style.Height(200), style.NoShrink(true))
				}})
				ui.Box().Style(style.Height(rows), style.NoShrink(true))
			})
		})
	}, 300, 300)
	tt.Frame() // scrolls to the end
	click := func() {
		t.Helper()
		if err := tt.Click("Read"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
	}
	following := func() bool {
		_, jump := tt.Find("Latest")
		return conversation.AtLatest() && !jump
	}
	click()
	if following() {
		t.Fatal("follows past the detail that opened")
	}
	rows.Set(52)
	tt.Frame()
	click()
	if !following() {
		t.Fatalf("does not follow once the detail closed: at %v of %v", conversation.Scroll.Y(), conversation.Scroll.MaxY())
	}
	rows.Set(300)
	tt.Frame()
	tt.Frame()
	if !following() {
		t.Fatal("does not follow what comes after")
	}

	// Closing something while reading further up does not take the reader away.
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, -250)
	at := conversation.Scroll.Y()
	click()
	click()
	if conversation.Scroll.Y() != at {
		t.Fatalf("closing a detail moved the reader from %v to %v", at, conversation.Scroll.Y())
	}
}

func TestJumpButtonStaysAwayAtTheEnd(t *testing.T) {
	var conversation ConversationState
	tt := ui.NewTester(func() {
		Conversation(&conversation, "Latest", func() {
			ActivityRow(Activity{ID: "a", Action: "Read", State: new(ActivityState), Content: func() { components.Text("Output") }})
		})
	}, 300, 300)
	row, _ := tt.Find("Read")
	at := ui.Point{X: row.X + 5, Y: row.Y + 5}
	tt.Press(at, 0)
	tt.Release(at)
	if _, ok := tt.Find("Latest"); ok || !tt.HasText("Output") {
		t.Fatalf("the frame that shows the detail has %v, jump button %v", tt.Texts(), ok)
	}
}

func TestShimmerDrawsPaletteColors(t *testing.T) {
	theme := *ui.DarkTheme()
	theme.TextMuted = style.RGB(200, 40, 40)
	tt := ui.NewTester(func() {
		ui.Themed(&theme).Children(func() { Shimmer("Reading", 40, style.Palette.TextMuted, style.Palette.TextMuted) })
	}, 300, 100)
	img, drawn := tt.Image(), false
	for y := range 100 {
		for x := range 300 {
			c := img.RGBAAt(x, y)
			drawn = drawn || c.R > 190 && c.G < 60 && c.B < 60
		}
	}
	if !drawn {
		t.Fatal("the text is not in the theme's color")
	}
}
