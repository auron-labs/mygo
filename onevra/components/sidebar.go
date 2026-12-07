package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// Sidebar creates a transparent column of SidebarSections. Place it inside a
	// ui.Scroll when scrolling is needed. Applications own its width, titlebar
	// inset and selection; it can be used independently of Shell.
)

func Sidebar() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, t.Space(3), t.Space(3), t.Space(3)), s.Gap(t.Space(3)))
}

// SidebarSection builds a muted heading followed by application-owned items.
// Sections are always expanded; fn may be nil for a heading alone.
func SidebarSection(label string, fn func()) ui.Element {
	return SidebarSectionWithActions(label, nil, fn)
}

// SidebarSectionWithActions is a SidebarSection whose heading ends in
// application-built controls, such as an add button. IconButtonCompact fits
// the heading without raising it. A nil actions builder leaves the heading
// as SidebarSection's. Like the items, actions run on the UI thread and must
// not start I/O or background work.
func SidebarSectionWithActions(label string, actions func(), fn func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	section := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1)))
	section.Children(func() {
		heading := func() ui.Element {
			return Text(label).FontSize(t.Rem(.8)).Bold().TextColor(s.Palette.TextMuted).
				Padding(t.Space(1), t.Space(2), t.Space(1), t.Space(2))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if actions == nil {
			heading()
		} else {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
				heading().Grow(1).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…")
				actions()
			})
		}
		if fn != nil {
			fn()
		}
	})
	return section
}

// SidebarItem creates a navigation button with a neutral selected face and an
// optional accent-colored icon. Hover does not change its face. The caller
// supplies selection and handles Clicked; MyGo provides Tab focus and activation
// with Enter or Space, not tree-style arrow navigation. Key can distinguish
// items with identical labels. A nil icon leaves no icon space.
func SidebarItem(label string, icon *ui.SVG, selected bool) ui.Element {
	return SidebarItemWithLeading(label, selected, func(size float32) {
		if icon != nil {
			Icon(icon).Style(s.Width(size), s.Height(size), s.TextColor(s.Palette.Accent))
		}
	})
}

// SidebarImageItem is a SidebarItem led by an image, such as an application's
// project logo, in place of the icon. The image keeps its own colors, fits
// within the icon's square without cropping and has slightly rounded corners.
// A nil image leaves no icon space.
func SidebarImageItem(label string, image ui.ImageSource, selected bool) ui.Element {
	return SidebarItemWithLeading(label, selected, func(size float32) {
		if image != nil {
			ui.Image(image).Fit(ui.Contain).Style(s.Width(size), s.Height(size), s.Radius(size*.2), s.NoShrink(true))
		}
	})
}

// SidebarItemWithLeading is a SidebarItem with an application-built leading
// slot, for example an image, monogram or status mark. A nil builder leaves no
// leading space. The builder receives the theme-scaled standard icon size as a
// suggestion and owns its content's size and appearance. Keep it non-interactive
// so the navigation button remains the only focus and activation target.
// It runs synchronously on the UI thread and must not start I/O or background work.
func SidebarItemWithLeading(label string, selected bool, leading func(size float32)) ui.Element {
	return SidebarItemWithSlots(label, selected, leading, nil)
}

// SidebarItemWithSlots is a SidebarItemWithLeading with an application-built
// trailing slot after the label, for example counts or a status mark. The
// label then takes the remaining room and ends in an ellipsis when it does
// not fit. Nil builders leave no space. Both builders receive the standard
// icon size and follow the leading slot's rules: keep them non-interactive
// and free of I/O or background work.
func SidebarItemWithSlots(label string, selected bool, leading, trailing func(size float32)) ui.Element {
	return SidebarItemWithContent(label, selected, leading, nil, trailing)
}

// SidebarItemWithContent is a SidebarItemWithSlots whose visible label is
// application-built, for example animated or styled text; label still keys
// the item and names it for accessibility. A nil content builder shows label
// as plain text. With a trailing slot, the returned element takes the
// remaining room and may shrink below its natural width. Content follows the
// leading slot's rules.
func SidebarItemWithContent(label string, selected bool, leading func(size float32), content func() ui.Element, trailing func(size float32)) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Key(label).Label(label).Style(s.Width(s.Fill), s.Justify(s.Start), s.Padding(t.Space(1.75), t.Space(2)), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Transparent), s.TextColor(s.Palette.
		Text)).Selected(selected)
	// An item takes the coarse pointer's minimum square; under a fine one
	// its height is the content's.
	if h := TouchMin(); h > 0 {
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		b.MinHeight(h)
	}
	if selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(s.Palette.Text.Alpha(.1))
	}
	b.Children(func() {
		if leading != nil {
			leading(t.Space(4.5))
		}
		var text ui.Element
		if content != nil {
			text = content()
		} else {
			text = Text(label).SingleLine()
		}
		if trailing != nil {
			// TODO(mygo 1.0): .Ellipsis is an attribute now: put s.Ellipsis(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			text.Grow(1).Shrink(1).MinWidth(0).Ellipsis("…")
			trailing(t.Space(4.5))
		}
	})
	return dimmed(b)
}
