package command

import (
	"fmt"
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestFilter(t *testing.T) {
	items := []Item{
		{ID: "keyword", Title: "Preferences", Keywords: []string{"settings", "shezhi"}},
		{ID: "substring", Title: "Open Settings"},
		{ID: "prefix", Title: "Settings page"},
		{ID: "exact", Title: "Settings"},
		{ID: "chinese", Title: "设置"},
	}
	for _, tc := range []struct {
		query string
		ids   []string
	}{
		{" SETTINGS ", []string{"exact", "prefix", "substring", "keyword"}},
		{"settings page", []string{"prefix"}},
		{"设", []string{"chinese"}},
		{"shezhi", []string{"keyword"}},
		{"missing", nil},
		{"", []string{"keyword", "substring", "prefix", "exact", "chinese"}},
	} {
		var ids []string
		for _, item := range Filter(items, tc.query) {
			ids = append(ids, item.ID)
		}
		if !slices.Equal(ids, tc.ids) {
			t.Fatalf("%q: %v, want %v", tc.query, ids, tc.ids)
		}
	}
	if items[0].ID != "keyword" {
		t.Fatal("filter mutated input")
	}
}

func TestDialogInteraction(t *testing.T) {
	open := ui.NewSignal(false)
	state := State{}
	items := []Item{{ID: "one", Title: "First", Group: "Actions"}, {ID: "disabled", Title: "Unavailable", Disabled: true}, {ID: "two", Title: "Second", Group: "Pages"}}
	var activations []string
	tt := ui.NewTester(func() {
		components.Button("Open", components.ButtonPrimary).OnClick(func() { open.Set(true) })
		CommandDialog(open, &state, items, Options{OnActivate: func(id string) { activations = append(activations, id) }}, components.DialogOptions{})
	}, 800, 600)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Search commands") || state.ActiveID.Peek() != "one" {
		t.Fatalf("opening focus/selection: %s", state.ActiveID.Peek())
	}
	tt.Key(0, ui.KeyDown)
	if state.ActiveID.Peek() != "two" || !tt.Focused("Search commands") {
		t.Fatalf("navigation: %s", state.ActiveID.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(activations, []string{"two"}) {
		t.Fatalf("activation: %v", activations)
	}
	tt.Type("First")
	if state.Query.Peek() != "First" || state.ActiveID.Peek() != "one" || tt.HasText("Second") {
		t.Fatalf("filter: %q %q", state.Query.Peek(), state.ActiveID.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || !tt.Focused("Open") {
		t.Fatalf("dismissal: open=%v opener=%v search=%v", open.Peek(), tt.Focused("Open"), tt.Focused("Search commands"))
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if state.Query.Peek() != "First" || !tt.Focused("Search commands") {
		t.Fatal("reopening lost query or focus")
	}
	if err := tt.Click("First"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(activations, []string{"two", "one"}) || !tt.Focused("Search commands") {
		t.Fatalf("single click: %v", activations)
	}
}

func TestCompositionAndUnavailableResults(t *testing.T) {
	state := State{}
	open, loading, failure := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal("")
	items := ui.NewSignalFunc([]Item{{ID: "settings", Title: "设置", Keywords: []string{"settings"}}}, nil)
	activated := 0
	tt := ui.NewTester(func() {
		CommandDialog(open, &state, items, Options{Loading: loading, Error: failure, OnActivate: func(string) { activated++ }}, components.DialogOptions{})
	}, 640, 520)
	tt.Compose("she", 3)
	tt.Key(0, ui.KeyDown)
	if activated != 0 || !open.Peek() || state.Query.Peek() != "" {
		t.Fatal("composition navigation escaped input")
	}
	tt.Key(0, ui.KeyEnter)
	if activated != 0 || !open.Peek() {
		t.Fatal("composition confirmation activated command")
	}
	// The headless editor commits marked text on Enter, just as accepting an
	// IME candidate does. Start a new composition to test Escape independently.
	state.Query.Set("")
	tt.Frame()
	tt.Compose("she", 3)
	tt.Key(0, ui.KeyEscape)
	if activated != 0 || !open.Peek() {
		t.Fatal("composition cancellation closed dialog")
	}
	tt.Compose("", 0)
	state.Query.Set("")
	tt.Frame()
	tt.Type("设置")
	tt.Key(0, ui.KeyEnter)
	if activated != 1 {
		t.Fatal("committed Chinese query did not activate")
	}
	for _, mode := range []string{"loading", "error", "empty", "disabled"} {
		loading.Set(mode == "loading")
		failure.Set("")
		if mode == "error" {
			failure.Set("Search failed")
		}
		if mode == "empty" {
			items.Set(nil)
		}
		if mode == "disabled" {
			items.Set([]Item{{ID: "settings", Title: "设置", Disabled: true}})
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if activated != 1 || state.ActiveID.Peek() != "" {
			t.Fatalf("%s allowed activation", mode)
		}
	}
}

func TestExternalResultsAndScrolling(t *testing.T) {
	state := State{Query: ui.NewSignal("host query")}
	all := make([]Item, 200)
	for i := range all {
		all[i] = Item{ID: fmt.Sprint(i), Title: fmt.Sprintf("Command %03d", i)}
	}
	items := ui.NewSignalFunc(all, nil)
	var activated string
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(400), style.Height(250)).Children(func() {
			CommandView(&state, items, Options{PreFiltered: true, OnActivate: func(id string) { activated = id }})
		})
	}, 400, 250)
	if err := tt.Click("Search commands"); err != nil {
		t.Fatal(err)
	}
	for range 30 {
		tt.Key(0, ui.KeyDown)
	}
	if state.ActiveID.Peek() != "30" || !tt.HasText("Command 030") {
		t.Fatal("navigation did not reveal active command")
	}
	items.Set(all[1:])
	tt.Frame()
	if state.ActiveID.Peek() != "1" || !tt.HasText("Command 001") || tt.HasText("Command 030") {
		t.Fatalf("changed results did not return to the top: %s", state.ActiveID.Peek())
	}
	for range 30 {
		tt.Key(0, ui.KeyDown)
	}
	state.Query.Set("another host query")
	tt.Frame()
	if state.ActiveID.Peek() != "1" || !tt.HasText("Command 001") {
		t.Fatalf("query change did not return to the top: %s", state.ActiveID.Peek())
	}
	// A host choice made alongside the change wins over the reset.
	items.Set(all)
	state.ActiveID.Set("40")
	tt.Frame()
	if state.ActiveID.Peek() != "40" || !tt.HasText("Command 040") {
		t.Fatalf("host-chosen command was reset: %s", state.ActiveID.Peek())
	}
	items.Set([]Item{all[30], all[1]})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if activated != "30" {
		t.Fatalf("removed active command was not reconciled: %s", activated)
	}
}

func TestExpandOnSearch(t *testing.T) {
	for _, dialog := range []bool{false, true} {
		t.Run(fmt.Sprintf("dialog=%v", dialog), func(t *testing.T) {
			s := State{ActiveID: ui.NewSignal("settings")}
			open, activations := ui.NewSignal(true), 0
			loading, failure := ui.NewSignal(false), ui.NewSignal("")
			items := ui.NewSignalFunc([]Item{{ID: "settings", Title: "设置", Keywords: []string{"settings"}}}, nil)
			options := Options{ExpandOnSearch: true, PreFiltered: true, Loading: loading, Error: failure, OnActivate: func(string) { activations++ }}
			var viewBounds ui.Rect
			tt := ui.NewTester(func() {
				if dialog {
					CommandDialog(open, &s, items, options, components.DialogOptions{})
					return
				}
				ui.Column().Style(style.Width(500), style.Height(440)).Children(func() {
					CommandView(&s, items, options).DrawOver(func(_ *ui.Painter, r ui.Rect) { viewBounds = r })
				})
			}, 700, 600)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			// The surface is the dialog's panel, or the view in a fixed parent.
			surface := func() ui.Rect {
				if !dialog {
					return viewBounds
				}
				for _, n := range tt.AccessAll() {
					if n.Role == ui.RoleDialog {
						return n.Bounds
					}
				}
				return ui.Rect{}
			}
			if err := tt.Click("Search commands"); err != nil {
				t.Fatal(err)
			}
			bounds := surface()
			compact := bounds.H
			if compact <= 0 || compact > 100 || tt.HasText("设置") || tt.HasText("No matching commands") || s.ActiveID.Peek() != "" {
				t.Fatalf("not collapsed: bounds=%+v active=%q", bounds, s.ActiveID.Peek())
			}
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)
			if activations != 0 {
				t.Fatal("hidden result activated")
			}
			tt.Type("  ")
			if surface().H != compact || tt.HasText("设置") {
				t.Fatal("whitespace expanded results")
			}
			tt.Compose("she", 3)
			if surface().H != compact {
				t.Fatal("uncommitted composition expanded results")
			}
			tt.Type("设置")
			if surface().H <= compact || !tt.HasText("设置") || !tt.Focused("Search commands") {
				t.Fatal("committed query did not expand with retained focus")
			}
			tt.Key(0, ui.KeyEnter)
			if activations != 1 {
				t.Fatal("visible command did not activate")
			}
			tt.Command("selectAll")
			tt.Key(0, ui.KeyBackspace)
			if surface().H != compact || s.ActiveID.Peek() != "" || tt.HasText("设置") {
				t.Fatal("clearing query did not collapse")
			}
			tt.Key(0, ui.KeyEnter)
			if activations != 1 {
				t.Fatal("cleared query activated stale result")
			}
			for _, status := range []string{"loading", "error", "empty"} {
				loading.Set(status == "loading")
				failure.Set("")
				if status == "error" {
					failure.Set("Search failed")
				}
				if status == "empty" {
					items.Set(nil)
				}
				s.Query.Set("")
				tt.Frame()
				if surface().H != compact {
					t.Fatalf("%s expanded without query", status)
				}
				s.Query.Set("query")
				tt.Frame()
				if surface().H <= compact {
					t.Fatalf("%s remained collapsed after query", status)
				}
			}
		})
	}
}

func TestResultsShowWithoutExpandOnSearch(t *testing.T) {
	state := State{}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(500), style.Height(440)).Children(func() { CommandView(&state, []Item(nil), Options{}) })
	}, 700, 600)
	if !tt.HasText("No matching commands") {
		t.Fatal("default mode did not expand immediately")
	}
}

func TestItemSlots(t *testing.T) {
	state := State{}
	var leadingSize float32
	items := []Item{{
		ID: "task", Title: "Task", Shortcut: "⌘T",
		Leading: func(size float32) {
			leadingSize = size
			components.Text("Leading content")
		},
		Trailing: func() { components.Text("Trailing content") },
	}}
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(400), style.Height(250)).Children(func() { CommandView(&state, items, Options{}) })
	}, 400, 250)
	if !tt.HasText("Leading content") || !tt.HasText("Trailing content") || !tt.HasText("⌘T") || leadingSize <= 0 {
		t.Fatalf("slots were not built: leading size %v", leadingSize)
	}
	state.Query.Set("content")
	tt.Frame()
	if tt.HasText("Task") {
		t.Fatal("slot content took part in filtering")
	}
}

func TestViewFilterAndFocus(t *testing.T) {
	state := State{}
	items := []Item{{ID: "first", Title: "First"}, {ID: "second", Title: "Second"}}
	var queries []string
	filter := func(items []Item, query string) []Item {
		queries = append(queries, query)
		if query == "" {
			return items
		}
		return items[len(items)-1:] // any query keeps only the last item
	}
	var activated string
	tt := ui.NewTester(func() {
		components.Button("Elsewhere", components.ButtonPrimary)
		ui.Column().Style(style.Width(400), style.Height(250)).Children(func() {
			CommandView(&state, items, Options{Filter: filter, OnActivate: func(id string) { activated = id }})
		})
	}, 400, 300)
	if err := tt.Click("Elsewhere"); err != nil {
		t.Fatal(err)
	}
	state.Focus()
	tt.Frame()
	if !tt.Focused("Search commands") {
		t.Fatal("Focus did not move focus to search")
	}
	tt.Type("x")
	if queries[len(queries)-1] != "x" || tt.HasText("First") || state.ActiveID.Peek() != "second" {
		t.Fatalf("custom filter: queries %q active %q", queries, state.ActiveID.Peek())
	}
	// The filter sees the committed query in the same frame, so Enter
	// immediately after typing activates the filtered result.
	tt.Key(0, ui.KeyEnter)
	if activated != "second" {
		t.Fatalf("activation: %q", activated)
	}
}
