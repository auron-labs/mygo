package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// ButtonVariant selects a button's visual weight.
)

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
// size. Ask Clicked whether it was clicked; give it other content with Children
// and an empty label. The label is also the accessible name. ButtonLink uses
// text height without padding or a background and supports RichText composition;
// its children must be text. For stable identity, call c.Key before
// constructing the button, or key a parent container: interaction styling is
// resolved during construction, so Key chained on the result is too late.
func Button(label string, variant ButtonVariant) ui.Element {
	if variant == ButtonLink {
		return dimmed(ui.Link(label, ""))
	}
	b := styleButton(ui.ButtonBase(), variant)
	if label != "" {
		b.Label(label)
		b.Children(func() { Text(label).SingleLine() })
	}
	return dimmed(b)
}

// styleButton gives a button base, such as one a MyGo part provides, the face
// of a non-link variant.
func styleButton(b ui.Element, variant ButtonVariant) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	b.Padding(t.Space(1.5), t.Space(3.5))
	bg, hover, pressed, fg, border := s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed, s.Palette.Text, s.Palette.Border
	radius := t.Radius
	var shadow s.Color
	switch variant {
	case ButtonPrimary:
		bg, hover, pressed, fg, border = s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed, s.Palette.AccentText, s.Color{}
	case ButtonSecondary:
		bg, fg = t.Background.Mix(t.Text, .08), s.Palette.Text
		hover, pressed = t.Background.Mix(t.Text, .12), t.Background.Mix(t.Text, .18)
	case ButtonOutline:
		bg, border = s.Color{}, s.Palette.Border
	case ButtonGhost:
		bg, border = s.Color{}, s.Color{}
	case ButtonToolbar:
		// The capsule matches the chosen segment of a segmented tab list, with a
		// hairline edge that keeps it readable off a track.
		bg, hover, pressed, shadow = toolbarFace(t)
		fg, border, radius = s.Palette.Text, s.Palette.Border.Alpha(0.8), t.Space(20)
	}
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	if !b.IsDisabled() {
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case b.Pressed():
			bg = pressed
		case b.Hovered():
			bg = hover
		}
	}
	if variant == ButtonPrimary {
		border = bg
	}
	// A transparent Ghost border reserves the same space as the filled variants.
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	b.Radius(radius).Background(bg).TextColor(fg).Border(1, border)
	if variant == ButtonToolbar {
		// A toolbar button needs less lift than a chosen tab, which separates
		// itself from the track behind it.
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		b.Shadow(0, 1, 2, 0, shadow.Alpha(0.5))
	}
	return b
}
