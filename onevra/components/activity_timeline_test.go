package components

import (
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

var timelineNow = time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)

func TestActivityTimelineGroupsByDayNewestFirst(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2026, 3, day, hour, 5, 0, 0, time.UTC) }
	now := ui.NewSignal(timelineNow)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		ActivityTimeline([]TimelineEvent{
			{ID: "old", At: time.Date(2025, 12, 31, 9, 0, 0, 0, time.UTC), Title: "Created"},
			{ID: "a", At: at(9, 9), Title: "Renamed"},
			{ID: "b", At: at(10, 9), Title: "Shared", Description: "By Ana"},
			{ID: "c", At: at(10, 14), Title: "Deployed"},
			{ID: "d", At: at(5, 8), Title: "Reviewed"},
		}, ActivityTimelineOptions{Now: now.Get})
	}, 500, 700)
	order := func(want ...string) {
		t.Helper()
		texts, from := tt.Texts(), 0
		for _, w := range want {
			i := slices.Index(texts[from:], w)
			if i < 0 {
				t.Fatalf("%q missing or out of order in %q", w, texts)
			}
			from += i + 1
		}
	}
	order("Today", "Deployed", "Shared", "By Ana", "Yesterday", "Renamed", "Thursday, March 5", "Reviewed", "Wednesday, December 31, 2025", "Created")
	now.Set(timelineNow.AddDate(0, 0, 1))
	tt.Frame()
	order("Yesterday", "Deployed", "Monday, March 9", "Renamed")
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestActivityTimelineOpensDetail(t *testing.T) {
	for _, multiple := range []bool{false, true} {
		detail := func(text string) func() { return func() { ui.Text(text) } }
		events := ui.NewSignalFunc([]TimelineEvent{
			{ID: "a", At: timelineNow, Title: "Deploy", Detail: detail("Build 41")},
			{ID: "b", At: timelineNow.Add(-time.Hour), Title: "Test", Detail: detail("212 passed")},
			{ID: "c", At: timelineNow.Add(-2 * time.Hour), Title: "Plain"},
		}, nil)
		tt := ui.NewTester(func() {
			ActivityTimeline(events, ActivityTimelineOptions{Multiple: multiple, Now: func() time.Time { return timelineNow }})
		}, 500, 500)
		click := func(name string) {
			t.Helper()
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
		}
		click("Deploy")
		if !tt.HasText("Build 41") {
			t.Fatalf("detail not shown: %q", tt.Texts())
		}
		click("Test")
		if !tt.HasText("212 passed") || tt.HasText("Build 41") != multiple {
			t.Fatalf("multiple %v: %q", multiple, tt.Texts())
		}
		// An event coming in keeps what is open.
		events.Set(append([]TimelineEvent{{ID: "new", At: timelineNow.Add(time.Minute), Title: "Rollback"}}, events.Peek()...))
		tt.Advance(time.Second)
		if !tt.HasText("Rollback") || !tt.HasText("212 passed") {
			t.Fatalf("after a new event: %q", tt.Texts())
		}
	}
}
