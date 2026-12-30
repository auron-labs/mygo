package main

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestDeleteUndoAndTour(t *testing.T) {
	now := time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)
	sc := newScreen(func() time.Time { return now })
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		sc.view()
		components.Toasts(components.ToastOptions{Countdown: true})
	}, 960, 640)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatalf("%v in %q", err, tt.Texts())
		}
		tt.Advance(time.Second)
	}
	click("Studio lease")
	click("Imported 8 documents")
	click("Delete")
	if len(sc.documents.Peek()) != 7 || !tt.HasText("Deleted 1 document") || tt.HasText("1 selected") {
		t.Fatalf("after deleting: %q", tt.Texts())
	}
	click("Undo")
	if len(sc.documents.Peek()) != 8 || !tt.HasText("Restored 1 document") {
		t.Fatalf("after undoing: %q", tt.Texts())
	}
	click("Take the tour")
	click("Next")
	click("Next")
	click("Done")
	if sc.touring.Peek() {
		t.Fatal("the tour goes on")
	}
}
