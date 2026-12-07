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

func TestApplyFollowsAppearance(t *testing.T) {
	var got *ui.Theme
	tt := ui.NewTester(func() {
		c := ui.Current()
		Apply()
		got = c.Theme()
	}, 200, 100)
	if got.Background != LightPalette().Background {
		t.Fatalf("initial background = %v, want light %v", got.Background, LightPalette().Background)
	}
	tt.SetDark(true)
	if got.Background != DarkPalette().Background {
		t.Fatalf("after dark, background = %v, want dark %v", got.Background, DarkPalette().Background)
	}
	tt.SetDark(false)
	if got.Background != LightPalette().Background {
		t.Fatalf("after light, background = %v, want light %v", got.Background, LightPalette().Background)
	}
}

func TestOnevraFollowsPreferences(t *testing.T) {
	var got *ui.Theme
	tt := ui.NewTester(func() { got = Onevra() }, 200, 100)
	base := LightPalette()
	if *got != *base {
		t.Fatalf("usual preferences changed the palette: %+v", got)
	}
	accent := s.Hex("#2563eb")
	tt.SetPreferences(ui.Preferences{Accent: accent, HighContrast: true, TextScale: 1.5})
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
