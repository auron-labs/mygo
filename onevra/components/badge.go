package components

import (
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// BadgeTone selects a badge's status color.
type BadgeTone int

const (
	// BadgeNeutral is the bordered surface face.
	BadgeNeutral BadgeTone = iota
	// BadgeAccent tints the badge with the theme accent.
	BadgeAccent
	// BadgeSuccess tints the badge with the theme success color.
	BadgeSuccess
	// BadgeWarning tints the badge with the theme warning color.
	BadgeWarning
	// BadgeDanger tints the badge with the theme danger color.
	BadgeDanger
)

// BadgeOptions selects a badge's tone and optional leading icon.
type BadgeOptions struct {
	Tone BadgeTone
	// Icon is decorative; the text must state the status on its own.
	Icon *ui.SVG
}

// badgeLabelKey and badgeIconKey identify the label and icon by their content,
// so a change replaces the element and plays its exit and entry.
type (
	badgeLabelKey struct{ text string }
	badgeIconKey  struct{ icon *ui.SVG }
)

// badgeSwap is how a changed label or icon replaces the previous one.
const badgeSwap = 220 * time.Millisecond

// Badge creates a compact, non-interactive status label. Applications own its
// text and may override the inherited foreground and background colors.
//
// Keep a badge built in the same place and change its text or icon to morph
// it: the new label rises in while the old one lifts away, icons crossfade and
// the pill's width springs to fit. Reduced Motion fades the swap in place and
// resizes at once. A badge appearing with its parent shows without animation.
func Badge(text string, options ...BadgeOptions) ui.Element {
	c := ui.Current()
	if len(options) > 1 {
		panic("components.Badge: at most one options value")
	}
	var o BadgeOptions
	if len(options) == 1 {
		o = options[0]
	}
	t := c.Theme()
	size := t.Rem(.85)
	bg, fg, border := badgeColors(t, o.Tone)
	rise := size * .7
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	swap := ui.ElementTransition{Duration: badgeSwap, Position: true}
	label, icon := swap, swap
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	label.Enter, label.Exit = &ui.Motion{Y: rise}, &ui.Motion{Y: -rise}
	icon.Enter, icon.Exit = &ui.Motion{Scale: .6}, &ui.Motion{Scale: .6}
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(fg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1)), s.AlignSelf(s.Start), s.NoShrink(true), s.Overflow(s.Clip), s.FontSize(size), s.FontWeight(500), s.Padding(t.Space(.5), t.Space(2)), s.Radius(t.Space(3)), s.Background(bg), s.TextColor(fg), s.BorderWidth(1), s.BorderColor(border), ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true, Colors: true}))
	b.Children(func() {
		if o.Icon != nil {
			// TODO(mygo 1.0): Icon no longer takes a context: give the key to the element it makes with .Key
			// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			Icon(o.Icon).Style(s.Width(size), s.Height(size), s.NoShrink(true)).Transition(icon)
		}
		// The label keeps its natural width while the pill springs around it.
		// TODO(mygo 1.0): Text no longer takes a context: give the key to the element it makes with .Key
		Text(text).SingleLine().Unselectable().Shrink(0).Transition(label)
	})
	return b
}

// badgeColors returns the background, text and border colors of a tone.
// Tinted tones darken or lighten the text toward the theme text for contrast.
func badgeColors(t *ui.Theme, tone BadgeTone) (bg, fg, border s.Color) {
	var tint s.Color
	switch tone {
	case BadgeAccent:
		tint = t.Accent
	case BadgeSuccess:
		tint = t.Success
	case BadgeWarning:
		tint = t.Warning
	case BadgeDanger:
		tint = t.Danger
	default:
		return t.Surface, t.Text, t.Border
	}
	return t.Background.Mix(tint, .12), tint.Mix(t.Text, .3), t.Background.Mix(tint, .3)
}
