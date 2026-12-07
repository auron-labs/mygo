package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// AccordionGroup builds the items of one Accordion. It is valid only inside
	// the Accordion callback; nested accordions have independent groups.
)

type AccordionGroup struct {
	c       *ui.Context
	headers []ui.Element
}

// Accordion builds independently expandable sections in MyGo's bordered box,
// without hover styling. Use group.Item inside fn. Up, Down, Home and End
// move focus between headers; Tab still visits controls inside open panels.
func Accordion(fn func(group *AccordionGroup)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Column().Style(s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	group := &AccordionGroup{c: c}
	root.Children(func() { fn(group) })
	for i, header := range group.headers {
		to := -1
		switch {
		case header.Shortcut(0, ui.KeyDown):
			to = min(i+1, len(group.headers)-1)
		case header.Shortcut(0, ui.KeyUp):
			to = max(i-1, 0)
		case header.Shortcut(0, ui.KeyHome):
			to = 0
		case header.Shortcut(0, ui.KeyEnd):
			to = len(group.headers) - 1
		}
		if to >= 0 {
			group.headers[to].Focus()
			break
		}
	}
	return root
}

// Item builds a section, with application-owned expansion state and content.
// Its Changed method reports trigger activation. To allow just one open item,
// use that signal to close other application-owned expansion values.
func (group *AccordionGroup) Item(title string, open *bool, fn func()) DisclosureParts {
	c := group.c
	t := c.Theme()
	result := DisclosureParts{Root: ui.Column(c).Style(s.NoShrink(true))}
	if len(group.headers) > 0 {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		result.Root.BorderWidth(1, 0, 0, 0).BorderColor(t.Border)
	}
	result.Root.Children(func() {
		p := ui.CollapsibleBase(c, open)
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
		tr := p.Trigger.AlignItems(s.Center).Gap(t.Space(2)).Padding(t.Space(2.5), t.Space(3)).FocusRing(false)
		result.Trigger = tr
		group.headers = append(group.headers, tr)
		focus := tr.FocusVisible()
		tr.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if focus {
				// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
				p.FocusRing(ui.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W - 8, H: r.H - 8}, [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
			}
		})
		tr.Children(func() {
			// TODO(mygo 1.0): Text reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
			Text(title).Grow(1).FontWeight(500)
			// TODO(mygo 1.0): disclosureArrow reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
			// TODO(mygo 1.0): .Progress is not in 1.0: see docs/ui/migration.md
			disclosureArrow(90 + 180*p.Progress())
		})
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		p.Panel(fn).Padding(0, t.Space(3), t.Space(3)).Gap(t.Space(2))
	})
	return result
}
