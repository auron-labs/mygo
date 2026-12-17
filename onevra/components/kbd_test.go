package components

import (
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestShortcutLabel(t *testing.T) {
	for _, c := range []struct {
		accel, goos string
		want        []string
	}{
		{"CmdOrCtrl+Shift+L", "darwin", []string{"⇧", "⌘", "L"}},
		{"CmdOrCtrl+Shift+L", "linux", []string{"Ctrl", "Shift", "L"}},
		{"Ctrl+Alt+Delete", "windows", []string{"Ctrl", "Alt", "Delete"}},
		{"Option+Enter", "darwin", []string{"⌥", "↩"}},
		{"Alt+Enter", "linux", []string{"Alt", "Enter"}},
		{"Super+Esc", "windows", []string{"Win", "Esc"}},
		{"Meta+Left", "linux", []string{"Super", "←"}},
		{"Cmd+Space", "darwin", []string{"⌘", "Space"}},
		{"ctrl+k", "linux", []string{"Ctrl", "K"}},
		{"Ctrl++", "linux", []string{"Ctrl", "+"}},
		{"F5", "linux", []string{"F5"}},
		{"Hyper+X", "linux", []string{"Hyper", "X"}},
	} {
		if got := ShortcutLabel(c.accel, c.goos); !slices.Equal(got, c.want) {
			t.Errorf("ShortcutLabel(%q, %q) = %q, want %q", c.accel, c.goos, got, c.want)
		}
	}
}

func TestShortcutCaps(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		Shortcut("CmdOrCtrl+Shift+L", ShortcutOptions{GOOS: "linux"})
		Shortcut("CmdOrCtrl+K", ShortcutOptions{GOOS: "darwin", Combined: true})
		Shortcut("Ctrl+P", ShortcutOptions{GOOS: "linux", Combined: true})
		Kbd("a", "b")
	}, 300, 200)
	for _, want := range []string{"Ctrl", "Shift", "L", "⌘K", "Ctrl+P", "a", "b"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
