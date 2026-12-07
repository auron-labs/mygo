package components

import (
	"fmt"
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

// badgeText is what a badge's text takes: a string, or a function, signal or
// memo giving one, which the badge follows.
type badgeText interface {
	~string | func() string | *ui.Signal[string] | *ui.Memo[string]
}

// badgeSwap is how a changed label replaces the previous one.
const badgeSwap = 220 * time.Millisecond

// Badge creates a compact, non-interactive status label. Applications own its
// text and may override the inherited foreground and background colors.
//
// Give it a signal or a function as its text and change that to morph it: the
// new label rises in while the old one lifts away and the pill's width springs
// to fit. Reduced Motion fades the swap in place and resizes at once. A badge
// appearing with its parent shows without animation. The icon is fixed.
func Badge[V badgeText](text V, options ...BadgeOptions) ui.Element {
	if len(options) > 1 {
		panic("components.Badge: at most one options value")
	}
	var o BadgeOptions
	if len(options) == 1 {
		o = options[0]
	}
	size := func(t *ui.Theme) float32 { return t.Rem(.85) }
	// The label's travel is read once: a theme change mid-swap would not show.
	rise := ui.Untrack(func() float32 { return size(ui.Current().Theme()) * .7 })
	label := badgeLabel(text)
	b := ui.Row().Style(
		s.Align(s.Center), s.AlignSelf(s.Start), s.NoShrink(true), s.Overflow(s.Clip), s.FontWeight(500), s.BorderWidth(1),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(
				s.Gap(t.Space(1)), s.FontSize(size(t)), s.Padding(t.Space(.5), t.Space(2)), s.Radius(t.Space(3)),
				badgeColors(t, o.Tone))
		}),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true, Colors: true}))
	b.Children(func() {
		if o.Icon != nil {
			Icon(o.Icon).Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(size(t)), s.Height(size(t))) }))
		}
		// The label keeps its natural width while the pill springs around it.
		ui.DynamicOn(label, func(text string) {
			Text(text).Style(
				s.SingleLine(true), s.NoShrink(true),
				s.Enter(s.Opacity(0), s.Y(rise)), s.Exit(s.Opacity(0), s.Y(-rise)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: badgeSwap}, Opacity: true, Pose: true, Position: true})).Unselectable()
		})
	})
	return b
}

// badgeLabel returns what a badge's text says, as a function to follow.
func badgeLabel[V badgeText](text V) func() string {
	switch x := any(text).(type) {
	case func() string:
		return x
	case *ui.Signal[string]:
		return x.Get
	case *ui.Memo[string]:
		return x.Get
	}
	return func() string { return fmt.Sprint(text) }
}

// badgeColors returns the fill, text and border colors of a tone. Tinted tones
// darken or lighten the text toward the theme text for contrast.
func badgeColors(t *ui.Theme, tone BadgeTone) s.Attr {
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
		return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Border))
	}
	return s.Of(s.Background(t.Background.Mix(tint, .12)), s.TextColor(tint.Mix(t.Text, .3)), s.BorderColor(t.Background.Mix(tint, .3)))
}
