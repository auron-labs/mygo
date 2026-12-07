package components

import (
	"math"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ArrowPosition places a Collapsible's arrow immediately beside its label.
type ArrowPosition uint8

const (
	ArrowRight ArrowPosition = iota
	ArrowLeft
)

// CollapsibleOptions configures the disclosure arrow, whose default is right,
// optional leading content, such as an icon, built inside the trigger before
// its label, and optional trailing content, such as a count, built at the
// header's end outside the trigger and vertically centered on it.
type CollapsibleOptions struct {
	ArrowPosition ArrowPosition
	Leading       func()
	Trailing      func()
}

// DisclosureParts exposes the container and disclosure button for this frame.
// Changed reports activation of the trigger, not application-owned state edits.
type DisclosureParts struct {
	Root    ui.Element
	Trigger ui.Element
}

func (p DisclosureParts) Changed() bool {
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	return p.Trigger.Changed()
}

// Collapsible shows an animated disclosure with MyGo's spacing and appearance,
// without hover styling. The caller owns open; Enter and Space toggle it.
func Collapsible(label string, open *bool, options CollapsibleOptions, fn func()) DisclosureParts {
	c := ui.Current()
	t := c.Theme()
	result := DisclosureParts{Root: ui.Column().Style(s.NoShrink(true))}
	result.Root.Children(func() {
		var p ui.CollapsibleParts
		trigger := func() {
			p = ui.CollapsibleBase(open)
			// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
			result.Trigger = p.Trigger.AlignSelf(s.Start).AlignItems(s.Center).Gap(t.Space(1)).
				Padding(t.Space(1), t.Space(2), t.Space(1), t.Space(0.5)).Radius(t.Radius)
			result.Trigger.Children(func() {
				if options.ArrowPosition == ArrowLeft {
					disclosureArrow(90 * p.Progress())
				}
				if options.Leading != nil {
					options.Leading()
				}
				Text(label).SingleLine()
				if options.ArrowPosition != ArrowLeft {
					disclosureArrow(90 * p.Progress())
				}
			})
		}
		if options.Trailing == nil {
			trigger()
		} else {
			// The trailing content sits beside the trigger, so it never toggles.
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
				trigger()
				// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
				result.Trigger.AlignSelf(s.Center).MinWidth(0)
				ui.Spacer()
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(options.Trailing)
			})
		}
		indent := t.Space(0.5)
		if options.ArrowPosition == ArrowLeft {
			indent = t.Space(5.5)
		}
		p.Panel(fn).Padding(t.Space(1), 0, t.Space(1), indent).Gap(t.Space(2))
	})
	return result
}

func disclosureArrow(degrees float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4)), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)
		at := func(x, y float32) (float32, float32) {
			return r.X + r.W/2 + x*float32(cos) - y*float32(sin), r.Y + r.H/2 + x*float32(sin) + y*float32(cos)
		}
		d := r.W / 8
		var path ui.Path
		path.MoveTo(at(-d, -2*d)).LineTo(at(d, 0)).LineTo(at(-d, 2*d))
		p.StrokePath(&path, 1.5, s.Palette.TextMuted)
	})
}
