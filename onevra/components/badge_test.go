package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestBadgeFollowsItsText(t *testing.T) {
	text := ui.NewSignal("Draft")
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		Badge(text, BadgeOptions{Tone: BadgeSuccess})
	}, 200, 60)
	if !tt.HasText("Draft") {
		t.Fatalf("badge shows %q", tt.Texts())
	}
	text.Set("Published")
	tt.Advance(time.Second)
	if !tt.HasText("Published") || tt.HasText("Draft") {
		t.Fatalf("badge shows %q after its text changed", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestBadgeTakesPlainText(t *testing.T) {
	tt := ui.NewTester(func() { Badge("New") }, 200, 60)
	if !tt.HasText("New") {
		t.Fatalf("badge shows %q", tt.Texts())
	}
}
