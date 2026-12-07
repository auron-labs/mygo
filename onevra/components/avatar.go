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
	// Image is a decoded photo, cover-cropped to the circle: a signal, memo or
	// the result of imagecache's Watch, so a photo that arrives later replaces
	// the initials. Nil, or a source that is nil, shows the name's initials
	// instead, so an application shows them while loading and after a
	// failure.
	Image ui.Reader[ui.ImageSource]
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
// named name and its status. Its name and status are fixed: make it anew,
// inside ui.Dynamic, to change them.
func Avatar(name string, options AvatarOptions) ui.Element {
	return avatar(name, options, 0)
}

// avatar builds an Avatar with a separator of width w in the surface color,
// which the photo leaves uncovered, so overlapping avatars in a group cut
// into the ones beneath them.
func avatar(name string, options AvatarOptions, w float32) ui.Element {
	c := ui.Current()
	label := name
	switch options.Status {
	case AvatarOnline:
		label = l10n.In(c.Locale()).Label("avatarOnline", name)
	case AvatarOffline:
		label = l10n.In(c.Locale()).Label("avatarOffline", name)
	}
	photo := options.Image
	e := ui.Box().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.SurfaceHover),
		s.TextColor(s.Palette.Text), s.BorderWidth(w), s.BorderColor(s.Palette.Surface),
		themed(func(t *ui.Theme) s.Attr {
			d := avatarDiameter(t, options.Size)
			return s.Of(s.Width(d), s.Height(d), s.Radius(d/2))
		})).
		Role(ui.RoleImage).Label(label)
	e.Children(func() {
		shown := func() bool { return photo != nil && !imageMissing(photo.Get()) }
		ui.Show(shown, func() {
			ui.Image(func() ui.ImageSource { return photo.Get() }).Fit(ui.Cover).Style(themed(func(t *ui.Theme) s.Attr {
				d := avatarDiameter(t, options.Size)
				return s.Of(s.Width(d-2*w), s.Height(d-2*w), s.Radius(d/2-w))
			}))
		}, func() {
			ui.Text(avatarInitials(name)).Style(s.SingleLine(true), s.FontWeight(500),
				themed(func(t *ui.Theme) s.Attr { return s.FontSize(avatarFontSize(avatarDiameter(t, options.Size))) })).Unselectable()
		})
		if options.Status != AvatarNoStatus {
			avatarStatusDot(options.Size, options.Status)
		}
	})
	return e
}

func avatarStatusDot(diameter float32, status AvatarStatus) {
	color := s.Palette.Success
	if status == AvatarOffline {
		color = s.Palette.TextMuted
	}
	ui.Box().Style(s.Position(s.Absolute), s.Background(color), s.BorderColor(s.Palette.Surface),
		themed(func(t *ui.Theme) s.Attr {
			d := avatarDiameter(t, diameter)
			// 8 DIPs at 28, 10 at 36, 12 at 48, at most 14; large avatars inset it
			// toward the curve.
			size := min(14, max(8, 4+d/6))
			inset := max(0, (d-48)/10)
			ring := float32(2)
			if d < 32 {
				ring = 1.5
			}
			return s.Of(s.Right(inset), s.Bottom(inset), s.Width(size), s.Height(size), s.Radius(size/2), s.BorderWidth(ring))
		}),
		s.Enter(s.Scale(.6)), s.Exit(s.Scale(.6)), ui.Animate(&ui.Transition{Animation: ui.Snappy}))
}

// avatarDiameter returns size, or the standard diameter of 36 DIPs at a
// 13-DIP font size, scaled with the text.
func avatarDiameter(t *ui.Theme, size float32) float32 {
	if size > 0 {
		return size
	}
	return t.Rem(2.75)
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
