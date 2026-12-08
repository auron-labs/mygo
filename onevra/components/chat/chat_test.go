package chat

import (
	"fmt"
	"strings"
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// group wraps activities in one step for tests.
func group(title string, activities ...Activity) []Step {
	return []Step{{ID: "group", Title: title, Activities: activities, Group: &GroupState{}}}
}

// options holds what a test changes between frames; the functions it holds
// cannot be compared, so every write wakes what reads it.
func options[T any](v T) *ui.Signal[T] { return ui.NewSignalFunc(v, nil) }

// turnView makes the turn again as its options change, as an application does.
func turnView(state *TurnState, opts *ui.Signal[TurnOptions]) func() {
	return func() { ui.Dynamic(func() { Turn(state, opts.Get()) }) }
}

func TestTurnCompletionAndUserOverride(t *testing.T) {
	var state TurnState
	builds := 0
	opts := options(TurnOptions{
		ID: "turn", Summary: "Worked for 1m", Working: "Working", Status: Running,
		Steps: []Step{{ID: "m", Message: func() { builds++; components.Text("Tool output").Selectable() }}},
	})
	tt := ui.NewTester(turnView(&state, opts), 400, 400)
	if !tt.HasText("Tool output") || !tt.HasText("Working") {
		t.Fatal("running content missing")
	}
	opts.Update(func(o TurnOptions) TurnOptions { o.Status = Completed; return o })
	tt.Frame()
	if !tt.HasText("Tool output") || tt.HasText("Working") {
		t.Fatal("completion without final hid the only answer")
	}
	opts.Update(func(o TurnOptions) TurnOptions { o.Final = func() { components.Text("Final response") }; return o })
	builds = 0
	tt.Frame()
	if builds != 0 || tt.HasText("Tool output") || !tt.HasText("Final response") {
		t.Fatal("completed steps were not lazy")
	}
	if err := tt.Click("Worked for 1m"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Tool output") {
		t.Fatal("cannot reopen completion")
	}
	opts.Update(func(o TurnOptions) TurnOptions { return o })
	tt.Frame()
	if !tt.HasText("Tool output") {
		t.Fatal("stream rebuild reset manual expansion")
	}
	if err := tt.Focus("Worked for 1m"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeySpace)
	builds = 0
	tt.Frame()
	if builds != 0 || tt.HasText("Tool output") {
		t.Fatal("closing still built hidden content")
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Tool output") {
		t.Fatal("keyboard expansion failed")
	}
}

func TestTurnProtectsReadingAndExceptionalStates(t *testing.T) {
	var folded TurnState
	if folded.Expanded(Completed, true, false) || folded.Expanded(Completed, true, true) {
		t.Fatal("scrolling through history reopened a completed turn")
	}
	for _, status := range []Status{Running, Waiting, Failed, Cancelled} {
		var s TurnState
		if !s.Expanded(status, true, false) {
			t.Fatalf("status %v folded", status)
		}
	}
	var state TurnState
	opts := options(TurnOptions{
		ID: "turn", Summary: "Worked", Status: Running,
		Steps: []Step{{ID: "m", Message: func() { components.Text("Review") }}},
		Final: func() { components.Text("Answer") },
	})
	tt := ui.NewTester(turnView(&state, opts), 400, 400)
	opts.Update(func(o TurnOptions) TurnOptions { o.Status = Completed; return o })
	tt.Frame()
	if tt.HasText("Review") {
		t.Fatal("completed turn with an answer stayed open")
	}
	state.SetExpanded(true)
	tt.Frame()
	if !tt.HasText("Review") {
		t.Fatal("explicit expansion ignored")
	}
	state.SetExpanded(false)
	opts.Update(func(o TurnOptions) TurnOptions { o.HoldOpen = true; return o })
	tt.Frame()
	if tt.HasText("Review") {
		t.Fatal("reading policy overrode explicit collapse")
	}
	state.ResetExpansion()
	tt.Frame()
	if !tt.HasText("Review") {
		t.Fatal("hold did not defer auto collapse")
	}
}

func TestActivityIdentityAcrossOutOfOrderResults(t *testing.T) {
	var state TurnState
	draftA, draftB := ui.NewSignal("A"), ui.NewSignal("B")
	sa, sb := NewActivityState(true), NewActivityState(true)
	a := Activity{ID: "call-a", Action: "Run", Detail: "a", Status: Running, State: sa, Content: func() { components.TextBox(draftA, components.TextBoxOptions{}).Label("Input A") }}
	b := Activity{ID: "call-b", Action: "Run", Detail: "b", Status: Running, State: sb, Content: func() { components.TextBox(draftB, components.TextBoxOptions{}).Label("Input B") }}
	opts := options(TurnOptions{ID: "turn", Status: Running, Steps: group("Running 2 commands", a, b)})
	tt := ui.NewTester(turnView(&state, opts), 400, 500)
	b.Status = Completed
	opts.Update(func(o TurnOptions) TurnOptions { o.Steps = group("Running 2 commands", b, a); return o })
	tt.Frame()
	if !sa.Expanded() || !sb.Expanded() || !tt.HasText("Input A") || !tt.HasText("Input B") {
		t.Fatal("reordering lost the tools' expansion")
	}
	if err := tt.Click("Input B"); err != nil {
		t.Fatal(err)
	}
	tt.Type("!")
	if draftA.Peek() != "A" || draftB.Peek() == "B" {
		t.Fatal("update targeted wrong tool")
	}
}

func TestConversationFollowAndJump(t *testing.T) {
	var state ConversationState
	height := ui.NewSignal(float32(800))
	tt := ui.NewTester(func() {
		Conversation(&state, "Latest", func() { ui.Box().Style(style.Height(height), style.NoShrink(true)) })
	}, 300, 300)
	if state.Scroll.MaxY() <= 0 || !state.AtLatest() {
		t.Fatalf("initial position y=%v max=%v", state.Scroll.Y(), state.Scroll.MaxY())
	}
	height.Set(900)
	tt.Frame()
	if !state.AtLatest() {
		t.Fatal("growth lost bottom")
	}
	tt.Frame()
	tt.Scroll(ui.Point{X: 100, Y: 100}, 0, -180)
	before := state.Scroll.Y()
	if state.AtLatest() {
		t.Fatal("wheel did not release follow")
	}
	height.Set(1000)
	tt.Frame()
	if state.Scroll.Y() != before {
		t.Fatalf("reading moved from %v to %v", before, state.Scroll.Y())
	}
	if err := tt.Click("Latest"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !state.AtLatest() {
		t.Fatal("jump did not resume follow")
	}
	height.Set(400)
	tt.Frame()
	if !state.AtLatest() {
		t.Fatal("fold lost bottom")
	}
}

func TestConversationExpansionKeepsHeaderAndComposer(t *testing.T) {
	for _, floating := range []bool{false, true} {
		t.Run(fmt.Sprintf("floating=%v", floating), func(t *testing.T) {
			var scroll ConversationState
			var layout FloatingConversationState
			var state TurnState
			draft := ui.NewSignal("")
			tt := ui.NewTester(func() {
				content := func() {
					Turn(&state, TurnOptions{
						ID: "turn", Summary: "Details", Status: Completed,
						Steps: []Step{{ID: "large", Message: func() { ui.Box().Style(style.Height(1500), style.NoShrink(true)) }}},
						Final: func() { components.Text("Answer") },
					})
				}
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					if floating {
						FloatingConversation(&layout, &scroll, "Latest", content, func() {
							GlassComposer(&layout, draft, ComposerOptions{Label: "Draft", SendLabel: "Send"})
						})
					} else {
						Conversation(&scroll, "Latest", content)
						Composer(draft, ComposerOptions{Label: "Draft", SendLabel: "Send"})
					}
				})
			}, 360, 500)
			before, _ := tt.Find("Details")
			if err := tt.Click("Details"); err != nil {
				t.Fatal(err)
			}
			after, _ := tt.Find("Details")
			if before.Y != after.Y {
				t.Fatalf("disclosure moved from %v to %v; texts=%v", before.Y, after.Y, tt.Texts())
			}
			send, ok := tt.Find("Send")
			if !ok || send.Y+send.H > 500 {
				t.Fatalf("composer pushed out of viewport: %+v", send)
			}
			if scroll.Scroll.MaxY() <= 0 || scroll.AtLatest() {
				t.Fatal("expansion did not pause follow")
			}
		})
	}
}

func BenchmarkCompletedTurn(b *testing.B) {
	for _, count := range []int{10, 10000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			var state TurnState
			steps := make([]Step, count)
			for i := range steps {
				steps[i] = Step{ID: fmt.Sprint(i), Message: func() { b.Fatal("hidden content built") }}
			}
			tt := ui.NewTester(func() {
				Turn(&state, TurnOptions{
					ID: "turn", Summary: "Completed", Status: Completed, Steps: steps,
					Final: func() { components.Text("Answer") },
				})
			}, 400, 300)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

// A theme that leaves Inverse zero, as Onevra's palettes do, must still
// paint Send rather than leave an invisible gap.
func TestComposerSendVisibleWithoutInverse(t *testing.T) {
	for _, running := range []bool{false, true} {
		draft := ui.NewSignal("next")
		tt := ui.NewTester(func() {
			Composer(draft, ComposerOptions{Label: "Message", SendLabel: "Send", StopLabel: "Stop", Running: func() bool { return running }})
		}, 400, 160)
		tt.Frame()
		r, ok := tt.Find("Send")
		if !ok {
			t.Fatalf("running=%v: Send missing", running)
		}
		// The light theme's Text fill is dark against the light card.
		if px := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2)); px.R > 128 {
			t.Fatalf("running=%v: Send fill %v is not painted", running, px)
		}
	}
}

// OnPaste is optional: pasting text without a hook inserts it normally.
func TestComposerPasteWithoutHook(t *testing.T) {
	draft := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Composer(draft, ComposerOptions{Label: "Message", SendLabel: "Send", StopLabel: "Stop"})
	}, 400, 160)
	_ = tt.Click("Message")
	tt.SetClipboard("pasted")
	tt.Command("paste")
	tt.Frame()
	if draft.Peek() != "pasted" {
		t.Fatalf("draft = %q", draft.Peek())
	}
}

// AcceptFiles reports the paths dropped on the card; a composer without it
// takes no files.
func TestComposerAcceptsDroppedFiles(t *testing.T) {
	for _, accept := range []bool{false, true} {
		draft := ui.NewSignal("")
		var dropped []string
		tt := ui.NewTester(func() {
			Composer(draft, ComposerOptions{
				Label: "Message", SendLabel: "Send", StopLabel: "Stop", AcceptFiles: accept,
				OnFiles: func(paths []string) { dropped = paths },
			})
		}, 400, 160)
		r, ok := tt.Find("Message")
		if !ok {
			t.Fatal("composer missing")
		}
		taken := tt.DropFiles(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, "/tmp/a.png", "/tmp/b.txt")
		if taken != accept || accept != (len(dropped) == 2 && dropped[0] == "/tmp/a.png" && dropped[1] == "/tmp/b.txt") {
			t.Fatalf("accept=%v: taken %v, dropped %q", accept, taken, dropped)
		}
		if draft.Peek() != "" {
			t.Fatalf("accept=%v: drop changed the draft to %q", accept, draft.Peek())
		}
	}
}

func TestComposerSendDuringComposition(t *testing.T) {
	for _, glass := range []bool{false, true} {
		for _, running := range []bool{false, true} {
			for _, disabled := range []bool{false, true} {
				t.Run(fmt.Sprintf("glass=%v/running=%v/disabled=%v", glass, running, disabled), func(t *testing.T) {
					draft := ui.NewSignal("ready")
					sends := 0
					var result ComposerResult
					tt := ui.NewTester(func() {
						options := ComposerOptions{
							Label: "Message", SendLabel: "Send", StopLabel: "Stop",
							Running: func() bool { return running }, SendDisabled: func() bool { return disabled },
							OnSend: func() { sends++ },
						}
						if glass {
							result = GlassComposer(nil, draft, options)
						} else {
							result = Composer(draft, options)
						}
					}, 400, 240)
					if err := tt.Click("Message"); err != nil {
						t.Fatal(err)
					}
					tt.Compose("ni", 2)
					if !result.Input.Composing() {
						t.Fatal("input is not composing")
					}
					tt.Key(0, ui.KeyEnter)
					if sends != 0 {
						t.Fatal("candidate-selection Enter sent the draft")
					}
					if _, ok := tt.Find("Stop"); ok {
						t.Fatal("stop shown beside send")
					}
					if err := tt.Click("Send"); err != nil {
						t.Fatal(err)
					}
					want := 1
					if disabled {
						want = 0
					}
					if sends != want {
						t.Fatalf("sends = %d, want %d", sends, want)
					}
				})
			}
		}
	}
}

func TestComposerSubmitOnEnterAndSteering(t *testing.T) {
	for _, glass := range []bool{false, true} {
		t.Run(fmt.Sprintf("glass=%v", glass), func(t *testing.T) {
			composer := Composer
			if glass {
				composer = func(draft *ui.Signal[string], options ComposerOptions) ComposerResult {
					return GlassComposer(nil, draft, options)
				}
			}
			draft := ui.NewSignal("")
			sends, stops := 0, 0
			running, stopDisabled := ui.NewSignal(false), ui.NewSignal(false)
			tt := ui.NewTester(func() {
				composer(draft, ComposerOptions{
					Label: "Message", SendLabel: "Send", StopLabel: "Stop",
					Running: running.Get, StopDisabled: stopDisabled.Get,
					OnSend: func() { sends++ }, OnStop: func() { stops++ },
				})
			}, 400, 240)
			_ = tt.Click("Message")
			tt.Key(0, ui.KeyEnter)
			if sends != 0 {
				t.Fatal("empty draft sent")
			}
			tt.Compose("ni", 2)
			tt.Key(0, ui.KeyEnter)
			if sends != 0 {
				t.Fatal("composition sent")
			}
			tt.Type("你")
			lines := strings.Count(draft.Peek(), "\n")
			tt.Key(ui.Shift, ui.KeyEnter)
			tt.Type("b")
			if sends != 0 || strings.Count(draft.Peek(), "\n") != lines+1 {
				t.Fatalf("shift+enter: sends=%d draft=%q", sends, draft.Peek())
			}
			before := draft.Peek()
			tt.Key(0, ui.KeyEnter)
			if sends != 1 || draft.Peek() != before {
				t.Fatalf("enter: sends=%d draft=%q", sends, draft.Peek())
			}
			running.Set(true)
			tt.Frame()
			if _, ok := tt.Find("Stop"); ok {
				t.Fatal("stop shown beside send for a nonempty draft")
			}
			if err := tt.Click("Send"); err != nil || sends != 2 {
				t.Fatalf("steer send unavailable: %v %d", err, sends)
			}
			draft.Set(" \n\t")
			tt.Frame()
			if _, ok := tt.Find("Send"); ok {
				t.Fatal("send shown for an empty draft while running")
			}
			if err := tt.Click("Stop"); err != nil || stops != 1 {
				t.Fatal("stop failed")
			}
			stopDisabled.Set(true)
			tt.Frame()
			if err := tt.Click("Stop"); err != nil || stops != 1 {
				t.Fatalf("disabled stop: %v %d", err, stops)
			}
		})
	}
}
