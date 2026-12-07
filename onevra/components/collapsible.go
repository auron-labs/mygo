package components

import (
	"math"
	"time"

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

// DisclosureParts exposes the container and disclosure button. Use
// Trigger.OnChange to follow the user's activation of the trigger; edits the
// application makes to its open signal do not call it.
type DisclosureParts struct {
	Root    ui.Element
	Trigger ui.Element
}

// panelMotion opens and closes a panel as ui's collapsibles do.
var panelMotion = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}

// disclosurePanel gives a panel its padding and gap and the collapsing motion
// it enters and exits with.
func disclosurePanel(padding, gap s.Attr) func(panel ui.Element) {
	return func(panel ui.Element) {
		panel.Style(padding, gap, ui.Animate(panelMotion), s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)))
	}
}

// Collapsible shows an animated disclosure with MyGo's spacing and appearance,
// without hover styling. The caller owns open; Enter and Space toggle it.
func Collapsible(label string, open *ui.Signal[bool], options CollapsibleOptions, fn func()) DisclosureParts {
	result := DisclosureParts{Root: ui.Column().Style(s.NoShrink(true))}
	result.Root.Children(func() {
		var p *ui.CollapsibleParts
		trigger := func() {
			p = ui.CollapsibleBase(open)
			result.Trigger = p.Trigger
			p.Trigger.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.NoShrink(true), s.NoWrap(true),
				s.Gap(4), s.Padding(4, 8, 4, 2))
			p.Trigger.Style(themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }))
			p.Trigger.Children(func() {
				if options.ArrowPosition == ArrowLeft {
					disclosureArrow(open, 0, 90)
				}
				if options.Leading != nil {
					options.Leading()
				}
				Text(label).Style(s.SingleLine(true))
				if options.ArrowPosition != ArrowLeft {
					disclosureArrow(open, 0, 90)
				}
			})
		}
		if options.Trailing == nil {
			trigger()
		} else {
			// The trailing content sits beside the trigger, so it never toggles.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				trigger()
				result.Trigger.Style(s.AlignSelf(s.Center), s.MinWidth(0))
				ui.Spacer()
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(options.Trailing)
			})
		}
		indent := float32(2)
		if options.ArrowPosition == ArrowLeft {
			indent = 22
		}
		p.Panel(func(panel ui.Element) {
			disclosurePanel(s.Padding(4, 0, 4, indent), s.Gap(8))(panel)
			fn()
		})
	})
	return result
}

// disclosureArrow draws a chevron that turns from closed to opened degrees,
// clockwise from pointing right, as open changes.
func disclosureArrow(open *ui.Signal[bool], closed, opened float32) ui.Element {
	turn := ui.AnimateTo(func() float32 {
		if open.Get() {
			return opened
		}
		return closed
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})
	arrow := ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true))
	arrow.Draw(func(p *ui.Painter, r ui.Rect) {
		sin, cos := math.Sincos(float64(turn.Peek()) * math.Pi / 180)
		at := func(x, y float32) (float32, float32) {
			return r.X + r.W/2 + x*float32(cos) - y*float32(sin), r.Y + r.H/2 + x*float32(sin) + y*float32(cos)
		}
		d := r.W / 8
		var path ui.Path
		path.MoveTo(at(-d, -2*d)).LineTo(at(d, 0)).LineTo(at(-d, 2*d))
		p.StrokePath(&path, 1.5, s.Palette.TextMuted)
	})
	ui.Effect(func() {
		turn.Get()
		arrow.Repaint()
	})
	return arrow
}
