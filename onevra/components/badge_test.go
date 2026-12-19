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

func TestBadgeDotKeepsItsText(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		Badge("Running", BadgeOptions{Tone: BadgeSuccess, Dot: true})
	}, 200, 60)
	if !tt.HasText("Running") {
		t.Fatalf("badge shows %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestStatusDotNamesItself(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		StatusDot(BadgeSuccess, StatusDotOptions{Label: "Online", Pulse: true})
		StatusDot(BadgeDanger)
	}, 200, 60)
	if _, ok := tt.Find("Online"); !ok {
		t.Fatal("labelled dot not exposed")
	}
	tt.Advance(time.Second)
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestCountBadgeHidesAtZeroAndCaps(t *testing.T) {
	n := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		CountBadge(n)
	}, 200, 60)
	if len(tt.Texts()) != 0 {
		t.Fatalf("zero shows %q", tt.Texts())
	}
	n.Set(7)
	tt.Advance(time.Second)
	if !tt.HasText("7") {
		t.Fatalf("shows %q", tt.Texts())
	}
	n.Set(150)
	tt.Advance(time.Second)
	if !tt.HasText("99+") {
		t.Fatalf("shows %q", tt.Texts())
	}
	n.Set(0)
	tt.Advance(time.Second)
	if len(tt.Texts()) != 0 {
		t.Fatalf("zero again shows %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestCountBadgeShowZeroAndMax(t *testing.T) {
	tt := ui.NewTester(func() { CountBadge(0, CountBadgeOptions{ShowZero: true}) }, 200, 60)
	if !tt.HasText("0") {
		t.Fatalf("shows %q", tt.Texts())
	}
	tt = ui.NewTester(func() { CountBadge(12, CountBadgeOptions{Max: 9}) }, 200, 60)
	if !tt.HasText("9+") {
		t.Fatalf("shows %q", tt.Texts())
	}
}
