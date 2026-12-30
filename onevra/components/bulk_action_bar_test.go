package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestBulkActionBarFollowsTheSelection(t *testing.T) {
	selection := ui.NewSet[int]()
	var ran, moved string
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		BulkActionBar(selection.Len, BulkActionBarOptions{
			OnClear:     func() { selection.Clear() },
			OnSelectAll: func() { selection.Replace(1, 2, 3) },
			Total:       func() int { return 3 },
			Actions: []BulkAction{
				{Label: "Archive", Run: func() { ran = "Archive" }},
				{Label: "Locked", Disabled: func() bool { return true }, Run: func() { ran = "Locked" }},
				{Label: "Move", Menu: func(m *Menu) { m.Item("Inbox").OnClick(func() { moved = "Inbox" }) }},
			},
		})
	}, 700, 300)
	if tt.HasText("Archive") {
		t.Fatal("the bar shows without a selection")
	}
	selection.Add(1)
	tt.Advance(time.Second)
	if !tt.HasText("1 selected") || !tt.HasText("Select all") {
		t.Fatalf("one selected: %q", tt.Texts())
	}
	for _, label := range []string{"Archive", "Select all"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if ran != "Archive" || selection.PeekLen() != 3 {
		t.Fatalf("ran %q with %d selected", ran, selection.PeekLen())
	}
	tt.Advance(time.Second)
	if !tt.HasText("3 selected") || tt.HasText("Select all") {
		t.Fatalf("all selected: %q", tt.Texts())
	}
	_ = tt.Click("Locked")
	if ran == "Locked" {
		t.Fatal("a disabled action ran")
	}
	if err := tt.Click("Move"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Inbox"); err != nil {
		t.Fatal(err)
	}
	if moved != "Inbox" {
		t.Fatal("the menu's choice did not run")
	}
	if err := tt.Focus("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if selection.PeekLen() != 0 || tt.HasText("Archive") {
		t.Fatalf("Escape left %d selected: %q", selection.PeekLen(), tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

// A floating bar centers over the bottom of its parent, and leaves the clicks
// beside it to what is under it.
func TestBulkActionBarFloating(t *testing.T) {
	under := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Position(s.Relative), s.Width(600), s.Height(400)).Children(func() {
			ui.ButtonBase().Style(s.Width(s.Fill), s.Grow(1)).OnClick(func() { under++ })
			BulkActionBar(2, BulkActionBarOptions{Floating: true, Actions: []BulkAction{{Label: "Archive"}}})
		})
	}, 600, 400)
	tt.Advance(time.Second)
	bar, ok := tt.Find("Selection actions")
	if !ok {
		t.Fatalf("no bar: %q", tt.Texts())
	}
	if center := bar.X + bar.W/2; center < 299 || center > 301 || bar.Y+bar.H > 400 || bar.Y < 300 {
		t.Fatalf("bar at %+v", bar)
	}
	tt.ClickAt(ui.Point{X: 20, Y: bar.Y + bar.H/2})
	if under != 1 {
		t.Fatal("the floating bar takes clicks beside it")
	}
}

func TestBulkActionBarOverflowsWhenNarrow(t *testing.T) {
	deleted := false
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Position(s.Relative), s.Width(260), s.Height(300)).Children(func() {
			BulkActionBar(2, BulkActionBarOptions{Floating: true, OnClear: func() {}, Actions: []BulkAction{
				{Label: "Archive"}, {Label: "Move to folder"}, {Label: "Delete", Run: func() { deleted = true }},
			}})
		})
	}, 260, 300)
	tt.Advance(time.Second)
	if bar, _ := tt.Find("Selection actions"); bar.X < 0 || bar.X+bar.W > 260 {
		t.Fatalf("bar leaves its parent: %+v", bar)
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Delete"); err != nil {
		t.Fatal(err)
	}
	if !deleted {
		t.Fatal("an overflowed action did not run")
	}
}
