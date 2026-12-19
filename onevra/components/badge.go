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

// BadgeOptions selects a badge's tone and optional leading icon or dot.
type BadgeOptions struct {
	Tone BadgeTone
	// Icon is decorative; the text must state the status on its own.
	Icon *ui.SVG
	// Dot leads the text with a small solid dot in the tone's color, as a
	// status pill. An Icon takes its place: with both, only the icon shows.
	Dot bool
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
		} else if o.Dot {
			ui.Box().Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr {
				d := size(t) * .55
				return s.Of(s.Width(d), s.Height(d), s.Radius(d/2), s.Background(badgeTint(t, o.Tone)))
			}))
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

// badgeTint returns the solid color of a tone: the theme's status color, or
// muted text for neutral.
func badgeTint(t *ui.Theme, tone BadgeTone) s.Color {
	switch tone {
	case BadgeAccent:
		return t.Accent
	case BadgeSuccess:
		return t.Success
	case BadgeWarning:
		return t.Warning
	case BadgeDanger:
		return t.Danger
	}
	return t.TextMuted
}

// badgeColors returns the fill, text and border colors of a tone. Tinted tones
// darken or lighten the text toward the theme text for contrast.
func badgeColors(t *ui.Theme, tone BadgeTone) s.Attr {
	if tone == BadgeNeutral {
		return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Border))
	}
	tint := badgeTint(t, tone)
	return s.Of(s.Background(t.Background.Mix(tint, .12)), s.TextColor(tint.Mix(t.Text, .3)), s.BorderColor(t.Background.Mix(tint, .3)))
}

// StatusDotOptions configures a StatusDot.
type StatusDotOptions struct {
	// Size is the dot's diameter in DIPs; zero means 8.
	Size float32
	// Slot is the side in DIPs of the square the dot is centered in, so dots of
	// different sizes align in a list; zero means 16.
	Slot float32
	// Label names the status for assistive technology. Empty leaves the dot
	// decorative, for when text beside it states the status.
	Label string
	// Pulse dims the dot to half and back, for a live or running state.
	// Reduced Motion keeps it still.
	Pulse bool
}

// StatusDot creates a bare dot in a tone's color, centered in a fixed square
// slot. The tone is fixed: make it anew to change it.
func StatusDot(tone BadgeTone, options ...StatusDotOptions) ui.Element {
	if len(options) > 1 {
		panic("components.StatusDot: at most one options value")
	}
	var o StatusDotOptions
	if len(options) == 1 {
		o = options[0]
	}
	size, slot := o.Size, o.Slot
	if size == 0 {
		size = 8
	}
	if slot == 0 {
		slot = 16
	}
	e := ui.Box().Style(s.NoShrink(true), s.Width(slot), s.Height(slot)).Draw(func(p *ui.Painter, r ui.Rect) {
		opacity := float32(1)
		if o.Pulse && !p.ReduceMotion() {
			p.AnimationFrame()
			opacity = skeletonOpacity(p.Now(), 0)
		}
		d := min(size, r.W, r.H)
		p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, badgeTint(p.Theme(), tone).Alpha(opacity), d/2)
	})
	if o.Label == "" {
		return e.AccessHidden(true)
	}
	return e.Role(ui.RoleImage).Label(o.Label)
}

// countValue is what a count takes: an int, or a function, signal or memo
// giving one, which the badge follows.
type countValue interface {
	int | func() int | *ui.Signal[int] | *ui.Memo[int]
}

// CountBadgeOptions configures a CountBadge.
type CountBadgeOptions struct {
	// Tone colors the pill; the neutral zero value draws accent, the usual
	// color of unread counts.
	Tone BadgeTone
	// Max is the largest count shown; above it the pill reads "Max+". Zero
	// means 99.
	Max int
	// ShowZero keeps the pill when the count is zero or less; by default it
	// is hidden then.
	ShowZero bool
}

// CountBadge creates a compact numeric pill, for unread or pending counts. It
// follows its count when given a signal, memo or function, morphing as Badge
// does, and appears only while the count is above zero unless ShowZero is set.
func CountBadge[V countValue](count V, options ...CountBadgeOptions) ui.Element {
	if len(options) > 1 {
		panic("components.CountBadge: at most one options value")
	}
	var o CountBadgeOptions
	if len(options) == 1 {
		o = options[0]
	}
	if o.Max == 0 {
		o.Max = 99
	}
	if o.Tone == BadgeNeutral {
		o.Tone = BadgeAccent
	}
	read := func() int {
		switch x := any(count).(type) {
		case func() int:
			return x()
		case *ui.Signal[int]:
			return x.Get()
		case *ui.Memo[int]:
			return x.Get()
		}
		return any(count).(int)
	}
	text := func() string {
		n := read()
		if n > o.Max {
			return fmt.Sprintf("%d+", o.Max)
		}
		return fmt.Sprint(max(n, 0))
	}
	e := ui.Row().Style(s.AlignSelf(s.Start), s.NoShrink(true))
	e.Children(func() {
		ui.Show(func() bool { return o.ShowZero || read() > 0 }, func() {
			Badge(text, BadgeOptions{Tone: o.Tone})
		})
	})
	return e
}
