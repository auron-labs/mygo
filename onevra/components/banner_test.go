package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestBannerShowsTitleDetailAndActions(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		Banner("Drives are offline", BannerOptions{
			Tone:   BadgeWarning,
			Detail: "Install the helper to mount drives.",
			Actions: func() {
				Button("Install", ButtonPrimary).OnClick(func() { clicked = true })
			},
		})
	}, 480, 120)
	for _, text := range []string{"Drives are offline", "Install the helper to mount drives.", "Install"} {
		if !tt.HasText(text) {
			t.Fatalf("banner shows %q, missing %q", tt.Texts(), text)
		}
	}
	if tt.HasText("Dismiss") {
		t.Fatal("a banner without Open has a close button")
	}
	if err := tt.Click("Install"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Fatal("the action did not receive the click")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestBannerDismissHidesIt(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		Banner("Update available", BannerOptions{Tone: BadgeAccent, Open: open, DismissLabel: "Close notice"})
	}, 480, 120)
	if !tt.HasText("Update available") {
		t.Fatalf("banner shows %q", tt.Texts())
	}
	if err := tt.Click("Close notice"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if open.Get() {
		t.Fatal("dismissing left Open true")
	}
	if tt.HasText("Update available") {
		t.Fatalf("banner still shows %q", tt.Texts())
	}
	open.Set(true)
	tt.Advance(time.Second)
	if !tt.HasText("Update available") {
		t.Fatalf("banner did not return, shows %q", tt.Texts())
	}
}

func TestBannerStartsHiddenWhenClosed(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() { Banner("Hidden", BannerOptions{Open: open}) }, 480, 120)
	if tt.HasText("Hidden") {
		t.Fatalf("closed banner shows %q", tt.Texts())
	}
}

func TestBannerWrapsLongDetail(t *testing.T) {
	long := "This detail is long enough that it has to wrap onto several lines inside a narrow banner without clipping."
	tt := ui.NewTester(func() { Banner("Heads up", BannerOptions{Tone: BadgeDanger, Detail: long}) }, 260, 200)
	detail, ok := tt.Find(long)
	if !ok || detail.W+detail.X > 260 || detail.H < 40 {
		t.Fatalf("detail did not wrap inside the banner: %v", detail)
	}
}
