// Package gesture turns scroll and touchpad input into pan and zoom for
// canvases such as graphs, maps and image viewers: a mouse wheel and a
// touchpad pinch zoom, and two fingers dragged on a touchpad pan.
//
// MyGo reports pinches as Pinch, but scrolling without the device
// behind it. On macOS a narrow AppKit adapter reads the scroll phase of the
// event being handled, which only touch surfaces report; elsewhere precise
// scrolling counts as a touchpad.
package gesture

import (
	"math"

	"github.com/auron-labs/mygo/ui"
)

// Device is what produced a scroll.
type Device uint8

const (
	// Wheel is a mouse wheel, including smoothed ones that scroll by
	// pixels.
	Wheel Device = iota
	// Touchpad is a touch surface: a touchpad, or a Magic Mouse on macOS.
	Touchpad
)

// DeviceOf reports which device produced a scroll. Call it while handling
// the event, before returning from the OnScroll function.
func DeviceOf(ev ui.ScrollEvent) Device {
	if touch, ok := nativeScrollTouch(); ok {
		if touch {
			return Touchpad
		}
		return Wheel
	}
	if ev.Precise {
		return Touchpad
	}
	return Wheel
}

// Kind is the kind of a navigation Event.
type Kind uint8

const (
	// Pan moves the content by DX, DY DIPs: positive DX moves it right.
	Pan Kind = iota + 1
	// Zoom scales the content by Scale around X, Y.
	Zoom
)

// Event is a pan or zoom at X, Y, relative to the element's box.
type Event struct {
	Kind         Kind
	X, Y, DX, DY float32
	Scale        float64
	Device       Device
	// Pinch marks a zoom by a touchpad pinch, or Control-scroll on a
	// touchpad.
	Pinch bool
}

const (
	// wheelZoomDistance and pinchZoomDistance are the scroll distances in
	// DIPs that zoom by ×1.5.
	wheelZoomDistance = 120
	pinchZoomDistance = 48
)

// Classify maps a scroll to navigation: a touchpad pans unless Control or
// Command is held, which zooms as a pinch does; a wheel zooms, except a
// sideways wheel, or Shift with a vertical one on macOS, which pans across.
// Call it while handling the event.
func Classify(ev ui.ScrollEvent) Event {
	device := DeviceOf(ev)
	out := Event{X: ev.X, Y: ev.Y, Device: device}
	modified := ev.Mods&(ui.Ctrl|ui.Super) != 0
	switch {
	case device == Touchpad && !modified:
		out.Kind, out.DX, out.DY = Pan, -ev.DX, -ev.DY
	case device == Wheel && !modified && ev.DY == 0:
		out.Kind, out.DX = Pan, -ev.DX
	default:
		distance := float64(wheelZoomDistance)
		if device == Touchpad {
			distance, out.Pinch = pinchZoomDistance, true
		}
		out.Kind, out.Scale = Zoom, math.Exp(-float64(ev.DY)*math.Log(1.5)/distance)
	}
	return out
}

// ClassifyPinch maps a touchpad or touch pinch to a zoom; ok is false for
// one that does not scale.
func ClassifyPinch(p ui.Pinch) (Event, bool) {
	if p.Scale <= 0 {
		return Event{}, false
	}
	return Event{Kind: Zoom, X: p.X, Y: p.Y, Scale: float64(p.Scale), Device: Touchpad, Pinch: true}, true
}

// Navigation delivers an element's pan and zoom gestures. Keep one per
// element; its zero value is ready to use.
type Navigation struct {
	fn func(Event)
}

// Handle has el send its scrolling and pinches to navigate, which takes
// them. Other input handlers go on the returned element as usual. Call it on
// each build.
func (n *Navigation) Handle(el ui.Element, navigate func(Event)) ui.Element {
	n.fn = navigate
	return el.OnScroll(func(ev ui.ScrollEvent) bool {
		if n.fn == nil {
			return false
		}
		n.fn(Classify(ev))
		return true
	}).OnPinch(func(p ui.Pinch) {
		if g, ok := ClassifyPinch(p); ok && n.fn != nil {
			n.fn(g)
		}
	})
}
