package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// themed gives style attributes that depend on the theme's concrete colors,
// which Palette tokens cannot express (Mix and Over blend a token as black),
// or on its metrics. It makes one binding that runs again when the window's
// theme or preferences change. It keeps the window it was made in, as the
// binding also runs when a signal its attributes read is set from outside the
// window, where ui.Current panics.
func themed(attrs func(t *ui.Theme) s.Attr) s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr { return attrs(c.Theme()) })
}

// toolbarFace returns the raised face of a chosen segment or toolbar control,
// with its hover and pressed shades and its cast shadow: a lighter surface in
// either appearance.
func toolbarFace(t *ui.Theme) (face, hover, pressed, shadow s.Color) {
	if t.Dark {
		return t.SurfaceHover, t.SurfaceHover.Mix(t.Text, 0.08), t.SurfacePressed, s.RGBA(0, 0, 0, 0.4)
	}
	return t.Surface, t.SurfaceHover, t.SurfacePressed, s.RGBA(0, 0, 0, 0.14)
}

// toolbarTrack returns the recessed track behind a segmented tab list: the
// foreground color at low opacity, so it recesses whatever surface it sits on.
func toolbarTrack(t *ui.Theme) s.Color { return t.Text.Alpha(0.06) }

// dimmed applies the design style's disabled treatment: 0.45 opacity, set as a
// Disabled style so that the engine's own dimming (0.5) does not stack on it.
func dimmed(e ui.Element) ui.Element {
	return e.Style(s.Disabled(s.Opacity(0.45)))
}

// TouchMin is the smallest square hit target Onevra's interactive controls
// take under a coarse pointer: 44 DIPs, the minimum iOS asks and MyGo's
// ui/mobile rows and bars use (Android asks 48 dp; one minimum serves both,
// and MyGo's finger slop covers near-misses). Under a fine pointer it is 0,
// where controls keep the compact sizes their desktop layouts are built
// around. Interactive parts that cannot take the minimum without breaking
// the rows they sit in are compact use, documented in the README.
func TouchMin() float32 {
	c := ui.Current()
	if c.Preferences().Pointer == ui.PointerCoarse {
		return 44
	}
	return 0
}

// fontDIPs returns n DIPs of type following the desktop's text scale the way
// the theme's FontSize does: n at the usual scale, so a text-scale-1 layout
// keeps its sizes, and n times the scale otherwise, as phones report iOS
// Dynamic Type and Android's font scale.
func fontDIPs(n float32) float32 {
	c := ui.Current()
	if scale := c.Preferences().TextScale; scale > 0 && scale != 1 {
		return n * scale
	}
	return n
}

// fingerSlop is how far a finger moves, in DIPs, before it is known to drag a
// control rather than pan what holds it, as MyGo's touch slop.
const fingerSlop = 8

// fingerAxis is the axis a control follows a finger along.
type fingerAxis uint8

const (
	fingerHorizontal fingerAxis = iota + 1
	fingerVertical
	fingerBoth
)

// fingerTrack follows a finger on a control across a touchscreen. Linux and
// Windows report a finger as raw touches beside the scrolling they make of
// it, where phones raise pointer drags; a touchpad reports no touches, so its
// scrolling never drags a control.
type fingerTrack struct {
	id       uint64
	axis     fingerAxis
	decided  bool
	dragging bool
	x, y     float32
}

// attach makes e follow the fingers on it, calling moved with how far the
// finger that drags the control moved since the last event. A finger that
// moves mostly across a single axis is left to pan what scrolls. enabled is
// asked as scrolling arrives.
func (f *fingerTrack) attach(e ui.Element, axis fingerAxis, enabled func() bool, moved func(dx, dy float32)) {
	f.axis = axis
	// Phones raise pointer drags only along the axes claimed where something
	// around the control scrolls.
	switch axis {
	case fingerHorizontal:
		e.DragAxis(s.Horizontal)
	case fingerVertical:
		e.DragAxis(s.Vertical)
	default:
		e.DragAxis(s.Horizontal, s.Vertical)
	}
	e.OnTouch(func(t ui.Touch) { f.touch(t, moved) })
	e.OnScroll(func(ev ui.ScrollEvent) bool { return enabled() && f.takesScroll(ev) })
}

func (f *fingerTrack) touch(t ui.Touch, moved func(dx, dy float32)) {
	switch t.Phase {
	case ui.TouchBegan:
		if f.id == 0 {
			*f = fingerTrack{id: t.ID, axis: f.axis, x: t.X, y: t.Y}
		}
	case ui.TouchMoved:
		if t.ID != f.id {
			return
		}
		if !f.decided {
			dx, dy := t.X-t.StartX, t.Y-t.StartY
			if abs32(dx) < fingerSlop && abs32(dy) < fingerSlop {
				return
			}
			f.decided = true
			switch f.axis {
			case fingerHorizontal:
				f.dragging = abs32(dx) > abs32(dy)
			case fingerVertical:
				f.dragging = abs32(dy) > abs32(dx)
			default:
				f.dragging = true
			}
		}
		if !f.dragging {
			return
		}
		stepX, stepY := t.X-f.x, t.Y-f.y
		f.x, f.y = t.X, t.Y
		if stepX != 0 || stepY != 0 {
			moved(stepX, stepY)
		}
	case ui.TouchEnded, ui.TouchCanceled:
		if t.ID == f.id {
			*f = fingerTrack{axis: f.axis}
		}
	}
}

// takesScroll reports whether ev is the scrolling a raw finger makes while it
// drags the control, which the control takes rather than letting the page pan.
// The first scroll while the finger is down decides: across a single axis it
// leaves the gesture to the page. A touchpad reports no touches, so its
// scrolling is left alone.
func (f *fingerTrack) takesScroll(ev ui.ScrollEvent) bool {
	if f.id == 0 {
		return false
	}
	if f.dragging {
		return true
	}
	if f.decided {
		return false
	}
	along := true
	switch f.axis {
	case fingerHorizontal:
		along = abs32(ev.DX) > abs32(ev.DY)
	case fingerVertical:
		along = abs32(ev.DY) > abs32(ev.DX)
	}
	f.decided, f.dragging = true, along
	return along
}
