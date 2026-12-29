package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ButtonVariant selects a button's visual weight.
type ButtonVariant int

const (
	// ButtonPrimary is the accent-filled main action.
	ButtonPrimary ButtonVariant = iota
	// ButtonSecondary is a bordered action with a subtle text-tinted fill.
	ButtonSecondary
	// ButtonOutline is the bordered quiet action.
	ButtonOutline
	// ButtonGhost is the borderless quiet action.
	ButtonGhost
	// ButtonLink is inline text with an underline on hover.
	ButtonLink
	// ButtonToolbar is a raised toolbar control whose capsule and shadow match
	// the chosen segment of a segmented tab list, with a hairline edge that
	// keeps it readable outside a track.
	ButtonToolbar
)

// Button creates a labeled button in the Onevra style with a single standard
// size, at least TouchMin high under a coarse pointer. Handle clicks with OnClick; give it other content with Children and an
// empty label. The label is also the accessible name. ButtonLink uses text
// height without padding or a background and supports RichText composition; its
// children must be text.
func Button(label string, variant ButtonVariant) ui.Element {
	if variant == ButtonLink {
		return dimmed(ui.Link(label, ""))
	}
	b := styleButton(ui.ButtonBase(), variant)
	if label != "" {
		b.Label(label)
		b.Children(func() { Text(label).Style(s.SingleLine(true)) })
	}
	return dimmed(b)
}

// styleButton gives a button base, such as one a MyGo part provides, the face
// of a non-link variant. The face's colors change with the pointer through
// state styles; none is read while building.
func styleButton(b ui.Element, variant ButtonVariant) ui.Element {
	b.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Padding(6, 14), s.Cursor(s.CursorDefault))
	return b.Style(themed(func(t *ui.Theme) s.Attr { return s.Of(buttonFace(t, variant), s.MinHeight(TouchMin())) }))
}

// buttonFace is the look of a variant in a theme: its fill with the hover and
// press fills, text, border, corners and shadow.
func buttonFace(t *ui.Theme, variant ButtonVariant) s.Attr {
	bg, hover, pressed, fg, border := s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed, s.Palette.Text, s.Palette.Border
	radius := t.Radius
	var shadow s.Attr
	switch variant {
	case ButtonPrimary:
		// The border follows the fill, so a primary button is as high as the
		// bordered ones.
		return s.Of(
			s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Radius(radius),
			s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover)),
			s.Pressed(s.Background(s.Palette.AccentPressed), s.BorderColor(s.Palette.AccentPressed)))
	case ButtonSecondary:
		bg = t.Background.Mix(t.Text, .08)
		hover, pressed = t.Background.Mix(t.Text, .12), t.Background.Mix(t.Text, .18)
	case ButtonOutline:
		bg = s.Transparent
	case ButtonGhost:
		// A transparent border reserves the same space as the filled variants.
		bg, border = s.Transparent, s.Transparent
	case ButtonToolbar:
		// The capsule matches the chosen segment of a segmented tab list, with a
		// hairline edge that keeps it readable off a track. It needs less lift
		// than a chosen tab, which separates itself from the track behind it.
		var cast s.Color
		bg, hover, pressed, cast = toolbarFace(t)
		fg, border, radius = s.Palette.Text, s.Palette.Border.Alpha(0.8), t.Space(20)
		shadow = s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: cast.Alpha(0.5)})
	}
	return s.Of(
		s.Background(bg), s.TextColor(fg), s.BorderWidth(1), s.BorderColor(border), s.Radius(radius), shadow,
		s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed)))
}
