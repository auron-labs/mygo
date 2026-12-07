package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// AccordionGroup builds the items of one Accordion. It is valid only inside
// the Accordion callback; nested accordions have independent groups.
type AccordionGroup struct {
	parts *ui.AccordionParts
	items int
}

// Accordion builds independently expandable sections in MyGo's bordered box,
// without hover styling. Use group.Item inside fn. Up, Down, Home and End
// move focus between headers; Tab still visits controls inside open panels.
func Accordion(fn func(group *AccordionGroup)) ui.Element {
	group := &AccordionGroup{parts: ui.AccordionBase()}
	group.parts.Root.Style(themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip))
	group.parts.Root.Children(func() { fn(group) })
	return group.parts.Root
}

// Item builds a section, with application-owned expansion state and content.
// Its Trigger's OnChange reports activation by the user. To allow just one
// open item, use that handler to close other application-owned expansion
// values.
func (group *AccordionGroup) Item(title string, open *ui.Signal[bool], fn func()) DisclosureParts {
	result := DisclosureParts{Root: ui.Column().Style(s.NoShrink(true))}
	if group.items > 0 {
		result.Root.Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	}
	group.items++
	result.Root.Children(func() {
		p := group.parts.Item(open)
		result.Trigger = p.Trigger
		p.Trigger.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(10, 12), s.NoShrink(true))
		p.Trigger.Style(themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })).FocusRingOffset(-4)
		p.Trigger.Children(func() {
			Text(title).Style(s.Grow(1), s.FontWeight(s.Medium))
			disclosureArrow(open, 90, 270)
		})
		p.Panel(func(panel ui.Element) {
			disclosurePanel(s.Padding(0, 12, 12), s.Gap(8))(panel)
			fn()
		})
	})
	return result
}
