package chat

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/ui"
)

func text(s string) View { return func() { components.Text(s) } }

func TestSidebarRetainsTurnFoldingPerConversation(t *testing.T) {
	var state SidebarState
	opts := options(SidebarOptions{Conversation: "one", Turns: []TurnOptions{{
		ID: "turn", Status: Completed, Summary: "Worked", Final: text("Answer"),
		Steps: []Step{{ID: "step", Title: "Ran 1 command", Activities: []Activity{{ID: "call", Action: "Run", Detail: "ls", Content: text("output")}}}},
	}}})
	tt := ui.NewTester(func() { Sidebar(&state, opts.Get) }, 360, 640)
	if !tt.HasText("Answer") || tt.HasText("Ran 1 command") {
		t.Fatal("completed turn did not fold its steps")
	}
	for _, label := range []string{"Worked", "Ran 1 command", "Run ls"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	tt.Frame()
	if !tt.HasText("output") {
		t.Fatal("the step group or activity did not keep its expansion")
	}
	if turns := opts.Peek().Turns; turns[0].Steps[0].Group != nil || turns[0].Steps[0].Activities[0].State != nil {
		t.Fatal("retained state was written into the application's turns")
	}
	opts.Update(func(o SidebarOptions) SidebarOptions { o.Conversation = "two"; return o })
	tt.Frame()
	if tt.HasText("Ran 1 command") {
		t.Fatal("another conversation inherited the turn's expansion")
	}
}

func TestSidebarSuggestionsHistoryAndNew(t *testing.T) {
	var state SidebarState
	var sent, created bool
	var opened, deleted string
	opts := options(SidebarOptions{
		Conversation: "one", Title: "First chat", EmptyTitle: "Ask about this project",
		Suggestions:   []Suggestion{{Label: "Summarize", Prompt: "Summarize this file"}},
		Conversations: []Option{{ID: "one", Label: "First chat", Detail: "2h"}, {ID: "two", Label: "Second chat"}},
		Deletable:     true,
		OnNew:         func() { created = true },
		OnOpen:        func(id string) { opened = id },
		OnDelete:      func(id string) { deleted = id },
		Composer:      ComposerOptions{OnSend: func() { sent = true }},
	})
	tt := ui.NewTester(func() { Sidebar(&state, opts.Get) }, 360, 640)
	if err := tt.Click("Summarize"); err != nil {
		t.Fatal(err)
	}
	if state.Draft.Peek() != "Summarize this file" || !tt.Focused("Message") {
		t.Fatalf("suggestion did not fill and focus the composer: %q", state.Draft.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if !sent {
		t.Fatal("Enter did not send the suggested draft")
	}
	if err := tt.Click("Conversation history"); err != nil {
		t.Fatal(err)
	}
	if info, _ := tt.AccessNamed("Conversation history"); !state.History.Peek() || !info.Checked || !tt.HasText("Second chat") {
		t.Fatal("history did not open in place of the transcript")
	}
	if err := tt.Click("Delete Second chat"); err != nil || deleted != "two" {
		t.Fatalf("delete: %v %q", err, deleted)
	}
	if err := tt.Click("Second chat"); err != nil || opened != "two" || state.History.Peek() {
		t.Fatalf("open: %v %q history=%v", err, opened, state.History.Peek())
	}
	if err := tt.Click("New conversation"); err != nil || !created {
		t.Fatalf("new: %v", err)
	}
	opts.Update(func(o SidebarOptions) SidebarOptions { o.Conversations = nil; return o })
	tt.Frame()
	if _, ok := tt.AccessNamed("Conversation history"); ok {
		t.Fatal("History shown without conversations to list")
	}
}

func TestSidebarPermissionsWhileRunning(t *testing.T) {
	var state SidebarState
	var answer PermissionAnswer
	stopped := false
	answers := []Option{{ID: "allow", Label: "Allow once"}, {ID: "deny", Label: "Deny"}}
	opts := options(SidebarOptions{
		Conversation: "one", Title: "Tests", Running: true, Conversations: []Option{},
		Agents: []Option{{ID: "a", Label: "Claude Code"}}, Agent: "a",
		Turns: []TurnOptions{{ID: "turn", Status: Running, Prompt: text("Run the tests")}},
		Permissions: []Permission{
			{ID: "p1", Title: "Run npm test", Detail: "npm test", Options: answers},
			{ID: "p2", Title: "Edit package.json", Options: answers},
		},
		OnAnswer: func(a PermissionAnswer) { answer = a },
		Composer: ComposerOptions{OnStop: func() { stopped = true }},
	})
	tt := ui.NewTester(func() { Sidebar(&state, opts.Get) }, 360, 640)
	if !tt.HasText("Run npm test") || tt.HasText("Edit package.json") || !tt.HasText("1 more request waiting") {
		t.Fatal("the first permission and the waiting count are not shown")
	}
	if err := tt.Click("Deny"); err != nil || answer != (PermissionAnswer{Permission: "p1", Option: "deny"}) {
		t.Fatalf("answer: %v %+v", err, answer)
	}
	for _, name := range []string{"New conversation", "Conversation history", "Claude Code"} {
		if info, ok := tt.AccessNamed(name); !ok || !info.Disabled {
			t.Fatalf("%s is not disabled while running", name)
		}
	}
	if err := tt.Click("Stop"); err != nil || !stopped {
		t.Fatalf("stop: %v", err)
	}
}

func TestSidebarPickersKeepApplicationControls(t *testing.T) {
	var state SidebarState
	var model, agent string
	attached, refreshed := false, false
	opts := options(SidebarOptions{
		Conversation: "one",
		Agents:       []Option{{ID: "claude", Label: "Claude Code"}, {ID: "codex", Label: "Codex"}}, Agent: "claude",
		Models: []Option{{ID: "opus", Label: "Opus"}, {ID: "sonnet", Label: "Sonnet"}}, Model: "opus",
		RefreshAgents:   true,
		OnModel:         func(id string) { model = id },
		OnAgent:         func(id string) { agent = id },
		OnRefreshAgents: func() { refreshed = true },
		Composer: ComposerOptions{
			Accessory: func() { IconAction("Attach files", lucide.Paperclip).OnClick(func() { attached = true }) },
			Footer:    text("Branch main"),
		},
	})
	tt := ui.NewTester(func() { Sidebar(&state, opts.Get) }, 360, 640)
	if !tt.HasText("Branch main") {
		t.Fatal("the application's footer was replaced")
	}
	if err := tt.Click("Attach files"); err != nil || !attached {
		t.Fatalf("the application's accessory was replaced: %v", err)
	}
	for _, step := range [][2]string{{"Opus", "Sonnet"}, {"Claude Code", "Codex"}} {
		if err := tt.Click(step[0]); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click(step[1]); err != nil {
			t.Fatal(err)
		}
	}
	if model != "sonnet" || agent != "codex" {
		t.Fatalf("choices: model=%q agent=%q", model, agent)
	}
	if err := tt.Click("Refresh agents"); err != nil || !refreshed {
		t.Fatalf("refresh: %v", err)
	}
}

func TestSidebarRetainsStatesOfGrowingTurns(t *testing.T) {
	var state SidebarState
	steps := func(detail string, version uint64) []Step {
		return []Step{{ID: "work", Title: "Work", Activities: []Activity{{ID: "call", Version: version, Action: "Run", Detail: detail, Content: text("output")}}}}
	}
	grown := options(steps("ls", 1))
	tt := ui.NewTester(func() {
		state.Turn(TurnOptions{ID: "turn", Status: Waiting, StepsFunc: grown.Get})
	}, 360, 640)
	for _, label := range []string{"Work", "Run ls"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	if !tt.HasText("output") {
		t.Fatalf("the group and the activity do not open: %v", tt.Texts())
	}
	grown.Set(steps("ls -l", 2))
	tt.Frame()
	if !tt.HasText("ls -l") || !tt.HasText("output") {
		t.Fatalf("the activity did not keep its expansion as it changed: %v", tt.Texts())
	}
}
