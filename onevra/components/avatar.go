package components

import (
	"strings"
	"unicode"

	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// AvatarStatus is the presence an Avatar shows with a corner dot.
type AvatarStatus int

const (
	// AvatarNoStatus shows no presence dot.
	AvatarNoStatus AvatarStatus = iota
	// AvatarOnline shows a success-colored dot.
	AvatarOnline
	// AvatarOffline shows a muted dot.
	AvatarOffline
)

// AvatarOptions customize an Avatar.
type AvatarOptions struct {
	// Image is a decoded photo, cover-cropped to the circle. Nil shows the
	// name's initials instead, so an application shows them while loading
	// and after a failure by passing nil.
	Image ui.ImageSource
	// Status adds a presence dot and appends it to the accessible name.
	Status AvatarStatus
	// Size is the diameter in DIPs; zero uses the standard theme-scaled size.
	// Initials and the presence dot scale with it.
	Size float32
}

// Avatar creates a circular identity marker for a person or account named
// name: a photo, or up to two initials on a muted surface. It draws no
// outline, so it sits on any surface without a seam. Applications own
// loading, decoding and caching photos. Assistive technology sees an image
// named name and its status. Key a parent for identity.
func Avatar(name string, options AvatarOptions) ui.Element {
	return avatar(name, options, 0)
}

// avatar builds an Avatar with a separator of width w in the surface color,
// which the photo leaves uncovered, so overlapping avatars in a group cut
// into the ones beneath them.
func avatar(name string, options AvatarOptions, w float32) ui.Element {
	c := ui.Current()
	d := avatarDiameter(options.Size)
	label := name
	switch options.Status {
	case AvatarOnline:
		label = l10n.In(c.Locale()).Label("avatarOnline", name)
	case AvatarOffline:
		label = l10n.In(c.Locale()).Label("avatarOffline", name)
	}
	// TODO(mygo 1.0): .Size(d) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(d / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Box().Style(s.Width(d), s.Height(d), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(d/2), s.Background(s.Palette.
		SurfaceHover), s.TextColor(s.Palette.
		Text), s.BorderWidth(w), s.BorderColor(s.Palette.
		Surface)).
		Role(ui.RoleImage).Label(label)
	e.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !imageMissing(options.Image) {
			// TODO(mygo 1.0): .Size(d - 2*w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(d/2 - w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Image(options.Image).Fit(ui.Cover).Style(s.Width(d-2*w), s.Height(d-2*w), s.Radius(d/2-w))
		} else {
			// TODO(mygo 1.0): .FontSize(avatarFontSize(d)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(avatarInitials(name)).Style(s.SingleLine(true), s.FontSize(avatarFontSize(d)), s.FontWeight(500)).Unselectable()

		}
		if options.Status != AvatarNoStatus {
			avatarStatusDot(d, options.Status)
		}
	})
	return e
}

func avatarStatusDot(d float32, status AvatarStatus) {
	// 8 DIPs at 28, 10 at 36, 12 at 48, at most 14; large avatars inset it
	// toward the curve.
	size := min(14, max(8, 4+d/6))
	inset := max(0, (d-48)/10)
	ring := float32(2)
	if d < 32 {
		ring = 1.5
	}
	color := s.Palette.Success
	if status == AvatarOffline {
		color = s.Palette.TextMuted
	}
	// TODO(mygo 1.0): .Right(inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Bottom(inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(size / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	ui.Box().Key(status).Style(s.Position(s.Absolute), s.Right(inset), s.Bottom(inset), s.Width(size), s.Height(size), s.Radius(size/2), s.Background(color), s.BorderWidth(ring), s.BorderColor(s.Palette.
		Surface)).
		Transition(ui.ElementTransition{
			Animation: &ui.Snappy,
			Enter:     &ui.Motion{Scale: .6},
			Exit:      &ui.Motion{Scale: .6},
		})
}

// avatarDiameter returns size, or the standard diameter of 36 DIPs at a
// 13-DIP font size, scaled with the text.
func avatarDiameter(size float32) float32 {
	c := ui.Current()
	if size > 0 {
		return size
	}
	return c.Theme().Rem(2.75)
}

// avatarFontSize follows the reference sizes: 10 at 28 DIPs, about 12 at 36,
// 14 at 48 and 20 at 88.
func avatarFontSize(d float32) float32 { return max(8, 6+d*.16) }

// avatarInitials returns the uppercase first letters of the first two words.
func avatarInitials(name string) string {
	var b strings.Builder
	for i, word := range strings.Fields(name) {
		if i == 2 {
			break
		}
		for _, r := range word {
			b.WriteRune(unicode.ToUpper(r))
			break
		}
	}
	return b.String()
}

// imageMissing reports a nil source, including a typed nil bitmap or SVG.
func imageMissing(source ui.ImageSource) bool {
	switch v := source.(type) {
	case nil:
		return true
	case *ui.Bitmap:
		return v == nil
	case *ui.SVG:
		return v == nil
	}
	return false
}
