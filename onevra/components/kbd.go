package components

import (
	"runtime"
	"strings"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ShortcutOptions configures Shortcut.
type ShortcutOptions struct {
	// Combined shows the whole combination on one cap, "⌘⇧L" on macOS and
	// "Ctrl+Shift+L" elsewhere, instead of a cap per key.
	Combined bool
	// GOOS selects the platform's labels. Empty means runtime.GOOS.
	GOOS string
}

// Kbd shows keys as a row of small raised key caps, one per label, as given.
func Kbd(keys ...string) ui.Element {
	row := ui.Row().Style(s.Align(s.Center), s.AlignSelf(s.Start), s.NoShrink(true),
		themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(1))) }))
	row.Children(func() {
		for _, k := range keys {
			keyCap(k)
		}
	})
	return row
}

// keyCap draws one key's cap.
func keyCap(label string) ui.Element {
	return ui.Box().Style(
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.BorderWidth(1),
		s.Background(s.Palette.Surface), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.TextMuted),
		s.FontWeight(500),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.FontSize(t.Rem(.75)), s.MinWidth(t.Rem(1.4)), s.Padding(t.Space(.5), t.Space(1.5)), s.Radius(t.Radius*.5))
		}),
	).Children(func() {
		Text(label).Style(s.SingleLine(true)).Unselectable()
	})
}

// Shortcut shows an accelerator such as "CmdOrCtrl+Shift+L", in the syntax
// of MyGo's menus, as key caps with the platform's labels. Names it does not
// know show as written.
func Shortcut(accelerator string, options ...ShortcutOptions) ui.Element {
	if len(options) > 1 {
		panic("components.Shortcut: at most one options value")
	}
	var o ShortcutOptions
	if len(options) == 1 {
		o = options[0]
	}
	goos := o.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	keys := parseAccelerator(accelerator, goos)
	sep := "+"
	if goos == "darwin" {
		sep = ""
	}
	caps := keys
	if o.Combined {
		caps = []string{strings.Join(keys, sep)}
	}
	// Screen readers speak the glyphs and names the caps show, in the
	// reader's own language.
	return Kbd(caps...).Role(ui.RoleGroup).Label(strings.Join(keys, " "))
}

// ShortcutOf is Shortcut for a recorded key shortcut.
func ShortcutOf(sc ui.KeyShortcut, options ...ShortcutOptions) ui.Element {
	return Shortcut(sc.Accelerator(), options...)
}

// ShortcutLabel returns the labels of an accelerator's keys on a platform
// (a GOOS value), modifiers first: {"⌘", "⇧", "L"} on "darwin" and
// {"Ctrl", "Shift", "L"} elsewhere for "CmdOrCtrl+Shift+L".
func ShortcutLabel(accelerator, goos string) []string {
	return parseAccelerator(accelerator, goos)
}

// parseAccelerator returns the labels of an accelerator's keys, modifiers in
// the platform's order (on macOS that of its menus: Control, Option, Shift,
// Command) and then the key.
func parseAccelerator(accelerator, goos string) []string {
	mac := goos == "darwin"
	parts := strings.Split(strings.TrimSpace(accelerator), "+")
	key := ""
	if n := len(parts); n > 1 && parts[n-1] == "" {
		// "Ctrl++" is the plus key.
		key, parts = "+", parts[:n-2]
	} else if n > 0 {
		key, parts = strings.TrimSpace(parts[n-1]), parts[:n-1]
	}
	var ctrl, alt, shift, super bool
	var unknown []string
	for _, p := range parts {
		switch strings.ToLower(strings.TrimSpace(p)) {
		case "cmdorctrl", "commandorcontrol":
			ctrl, super = ctrl || !mac, super || mac
		case "ctrl", "control":
			ctrl = true
		case "alt", "option", "opt":
			alt = true
		case "shift":
			shift = true
		case "cmd", "command", "super", "meta", "win", "windows":
			super = true
		default:
			unknown = append(unknown, p)
		}
	}
	var labels []string
	add := func(on bool, k string) {
		if on {
			labels = append(labels, k)
		}
	}
	if mac {
		add(ctrl, "⌃")
		add(alt, "⌥")
		add(shift, "⇧")
		add(super, "⌘")
	} else {
		superLabel := "Super"
		if goos == "windows" {
			superLabel = "Win"
		}
		add(super, superLabel)
		add(ctrl, "Ctrl")
		add(alt, "Alt")
		add(shift, "Shift")
	}
	for _, u := range unknown {
		labels = append(labels, u)
	}
	if key != "" {
		labels = append(labels, namedKey(key, mac))
	}
	return labels
}

// namedKey labels a key: macOS's glyphs for the editing keys there, names
// elsewhere. Single letters are capitals; unknown names pass through.
func namedKey(k string, mac bool) string {
	pick := func(glyph, name string) string {
		if mac {
			return glyph
		}
		return name
	}
	switch strings.ToLower(k) {
	case "enter", "return":
		return pick("↩", "Enter")
	case "tab":
		return pick("⇥", "Tab")
	case "esc", "escape":
		return pick("⎋", "Esc")
	case "backspace":
		return pick("⌫", "Backspace")
	case "delete", "del":
		return pick("⌦", "Delete")
	case "space":
		return "Space"
	case "left":
		return "←"
	case "right":
		return "→"
	case "up":
		return "↑"
	case "down":
		return "↓"
	case "pageup":
		return "PgUp"
	case "pagedown":
		return "PgDn"
	}
	if r := []rune(k); len(r) == 1 {
		k = strings.ToUpper(k)
	}
	return k
}
