package theme

import (
	"testing"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestPalettes(t *testing.T) {
	light, dark := LightPalette(), DarkPalette()
	if light.Dark {
		t.Error("LightPalette must not set Dark")
	}
	if !dark.Dark {
		t.Error("DarkPalette must set Dark")
	}
	if light.Background == dark.Background {
		t.Error("light and dark backgrounds must differ")
	}
}

func TestFollow(t *testing.T) {
	base := LightPalette()
	if got := Follow(LightPalette(), ui.Preferences{}); *got != *base {
		t.Errorf("zero preferences changed the theme: %+v", got)
	}
	got := Follow(LightPalette(), ui.Preferences{TextScale: 1.5, HighContrast: true})
	if got.FontSize != base.FontSize*1.5 {
		t.Errorf("font size = %v, want %v", got.FontSize, base.FontSize*1.5)
	}
	if got.Border == base.Border || got.Border != base.Border.Mix(base.Text, 0.45) {
		t.Errorf("border = %v, want %v", got.Border, base.Border.Mix(base.Text, 0.45))
	}
	if got.TextMuted == base.TextMuted || got.TextMuted != base.TextMuted.Mix(base.Text, 0.4) {
		t.Errorf("muted text = %v, want %v", got.TextMuted, base.TextMuted.Mix(base.Text, 0.4))
	}
	if got.Focus.A != 255 {
		t.Errorf("focus alpha = %v, want 255", got.Focus.A)
	}
	if got.Scrollbar != base.Scrollbar.Alpha(1.6) {
		t.Errorf("scrollbar = %v, want %v", got.Scrollbar, base.Scrollbar.Alpha(1.6))
	}
}

func TestApplyFollowsAppearance(t *testing.T) {
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		Apply()
	}, 200, 100)
	if got := c.Theme().Background; got != LightPalette().Background {
		t.Fatalf("initial background = %v, want light %v", got, LightPalette().Background)
	}
	tt.SetDark(true)
	if got := c.Theme().Background; got != DarkPalette().Background {
		t.Fatalf("after dark, background = %v, want dark %v", got, DarkPalette().Background)
	}
	tt.SetDark(false)
	if got := c.Theme().Background; got != LightPalette().Background {
		t.Fatalf("after light, background = %v, want light %v", got, LightPalette().Background)
	}
}

func TestApplyFollowsPreferences(t *testing.T) {
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		Apply()
	}, 200, 100)
	base := LightPalette()
	if *c.Theme() != *base {
		t.Fatalf("usual preferences changed the palette: %+v", c.Theme())
	}
	accent := s.Hex("#2563eb")
	tt.SetPreferences(ui.Preferences{Accent: accent, HighContrast: true, TextScale: 1.5})
	got := c.Theme()
	if got.FontSize != base.FontSize*1.5 {
		t.Errorf("font size = %v, want %v", got.FontSize, base.FontSize*1.5)
	}
	if got.Border == base.Border || got.TextMuted == base.TextMuted || got.Focus.A != 255 {
		t.Errorf("higher contrast not applied: border %v, muted %v, focus %v", got.Border, got.TextMuted, got.Focus)
	}
	if got.Accent != base.Accent {
		t.Errorf("accent = %v, want Onevra's %v", got.Accent, base.Accent)
	}
}
