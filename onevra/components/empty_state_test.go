package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestEmptyStateShowsItsParts(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		EmptyState("No results", EmptyStateOptions{
			Icon:        lucide.Inbox(),
			Description: "Try a different filter.",
			Actions: func() {
				Button("Clear filter", ButtonPrimary).OnClick(func() { clicked = true })
			},
		})
	}, 400, 300)
	for _, text := range []string{"No results", "Try a different filter.", "Clear filter"} {
		if !tt.HasText(text) {
			t.Fatalf("missing %q in %q", text, tt.Texts())
		}
	}
	if err := tt.Click("Clear filter"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Fatal("action was not clicked")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestEmptyStateTitleAloneOmitsTheRest(t *testing.T) {
	tt := ui.NewTester(func() { EmptyState("Nothing here", EmptyStateOptions{Compact: true}) }, 300, 200)
	if got := tt.Texts(); len(got) != 1 || got[0] != "Nothing here" {
		t.Fatalf("texts = %q", got)
	}
}

func TestEmptyStateDetailsStartCollapsed(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		EmptyState("Couldn't load", EmptyStateOptions{Tone: BadgeDanger, Icon: lucide.TriangleAlert(), Details: "dial tcp: timeout"})
	}, 400, 300)
	if !tt.HasText("Details") {
		t.Fatalf("no disclosure in %q", tt.Texts())
	}
	if tt.HasText("dial tcp: timeout") {
		t.Fatal("details shown before opening")
	}
	if err := tt.Click("Details"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("dial tcp: timeout") {
		t.Fatalf("details not shown after opening: %q", tt.Texts())
	}
}

func TestEmptyStateDetailsLabel(t *testing.T) {
	tt := ui.NewTester(func() { EmptyState("Failed", EmptyStateOptions{Details: "x", DetailsLabel: "Error text"}) }, 300, 200)
	if !tt.HasText("Error text") || tt.HasText("Details") {
		t.Fatalf("texts = %q", tt.Texts())
	}
}
