package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Sidebar creates a transparent column of SidebarSections. Place it inside a
// ui.Scroll when scrolling is needed. Applications own its width, titlebar
// inset and selection; it can be used independently of Shell.
func Sidebar() ui.Element {
	return ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 12, 12, 12), s.Gap(12))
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
	section := ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), s.Gap(4))
	section.Children(func() {
		heading := func() ui.Element {
			return Text(label).Style(themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.8)) }),
				s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Padding(4, 8))
		}
		if actions == nil {
			heading()
		} else {
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
				heading().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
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
func SidebarItem[V ui.BoolValue](label string, icon *ui.SVG, selected V) ui.Element {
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
func SidebarImageItem[V ui.BoolValue](label string, image ui.ImageSource, selected V) ui.Element {
	return SidebarItemWithLeading(label, selected, func(size float32) {
		if image != nil {
			ui.Image(func() ui.ImageSource { return image }).Fit(ui.Contain).Style(s.Width(size), s.Height(size), s.Radius(size*.2), s.NoShrink(true))
		}
	})
}

// SidebarItemWithLeading is a SidebarItem with an application-built leading
// slot, for example an image, monogram or status mark. A nil builder leaves no
// leading space. The builder receives the theme-scaled standard icon size as a
// suggestion and owns its content's size and appearance. Keep it non-interactive
// so the navigation button remains the only focus and activation target.
// It runs synchronously on the UI thread and must not start I/O or background work.
func SidebarItemWithLeading[V ui.BoolValue](label string, selected V, leading func(size float32)) ui.Element {
	return SidebarItemWithSlots(label, selected, leading, nil)
}

// SidebarItemWithSlots is a SidebarItemWithLeading with an application-built
// trailing slot after the label, for example counts or a status mark. The
// label then takes the remaining room and ends in an ellipsis when it does
// not fit. Nil builders leave no space. Both builders receive the standard
// icon size and follow the leading slot's rules: keep them non-interactive
// and free of I/O or background work.
func SidebarItemWithSlots[V ui.BoolValue](label string, selected V, leading, trailing func(size float32)) ui.Element {
	return SidebarItemWithContent(label, selected, leading, nil, trailing)
}

// SidebarItemWithContent is a SidebarItemWithSlots whose visible label is
// application-built, for example animated or styled text; label still keys
// the item and names it for accessibility. A nil content builder shows label
// as plain text. With a trailing slot, the returned element takes the
// remaining room and may shrink below its natural width. Content follows the
// leading slot's rules.
func SidebarItemWithContent[V ui.BoolValue](label string, selected V, leading func(size float32), content func() ui.Element, trailing func(size float32)) ui.Element {
	const iconSize = 18
	b := ui.ButtonBase().Key(label).Label(label).Checked(selected)
	b.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true), s.Cursor(s.CursorDefault))
	b.Style(s.Width(s.Fill), s.Justify(s.Start), s.Padding(7, 8), s.Gap(8), s.Background(s.Transparent), s.TextColor(s.Palette.Text),
		themed(func(t *ui.Theme) s.Attr {
			// An item takes the coarse pointer's minimum square; under a fine
			// one its height is the content's.
			return s.Of(s.Radius(t.Radius), s.MinHeight(TouchMin()))
		}),
		s.Checked(s.Background(s.Palette.Text.Alpha(.1))))
	b.Children(func() {
		if leading != nil {
			leading(iconSize)
		}
		var text ui.Element
		if content != nil {
			text = content()
		} else {
			text = Text(label).Style(s.SingleLine(true))
		}
		if trailing != nil {
			text.Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Ellipsis("…"))
			trailing(iconSize)
		}
	})
	return dimmed(b)
}
