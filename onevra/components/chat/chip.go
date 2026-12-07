package chat

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ChipOptions describes a Chip's leading content and role. Leading replaces
// Image, which replaces Icon; each is optional.
type ChipOptions struct {
	Icon  func() *ui.SVG
	Image ui.ImageSource
	// Leading builds non-interactive content at the suggested size, such as
	// a product mark drawn in its own colors.
	Leading func(size float32)
	// Caret marks a chip that opens a choice.
	Caret bool
	// ReadOnly shows a fixed value, such as the current project, as an
	// undimmed, unfocusable label instead of a button.
	ReadOnly bool
}

// Chip is a compact composer or footer control for a setting such as a
// model, reasoning level, project or branch. Its label shortens with an
// ellipsis when the row is tight. Read Clicked or attach a native menu with
// Element.Menu on interactive chips; a ReadOnly chip is not a button.
func Chip(label string, options ChipOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	var b ui.Element
	if options.ReadOnly {
		// Disabled dims the whole subtree in MyGo; a fixed value is text,
		// not an unavailable action.
		b = ui.Row().Style(s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorNotAllowed))
	} else {
		b = ui.ButtonBase()
	}
	// A coarse pointer gets the touch minimum's height; a fine one the
	// compact 26.
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
	b.Label(label).Height(max(float32(26), components.TouchMin())).MinWidth(0).Shrink(1).Padding(0, 7).Radius(6).AlignItems(s.Center).Gap(6).
		Background(s.Color{}).TextColor(secondary(t))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if !options.ReadOnly && (b.Hovered() || b.Focused()) {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(overlay(t))
	}
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	if b.IsDisabled() {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		b.Style(ui.LiveOpacity(.7))
	}
	b.Children(func() {
		switch {
		case options.Leading != nil:
			options.Leading(14)
		case options.Image != nil:
			ui.Image(options.Image).Fit(ui.Contain).Style(s.Width(14), s.Height(14), s.Radius(3), s.NoShrink(true))
		case options.Icon != nil:
			components.Icon(options.Icon).Size(12, 12).Shrink(0).TextColor(tertiary(t))
		}
		components.Text(label).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12.5).TextColor(secondary(t))
		if options.Caret && !options.ReadOnly {
			components.Icon(lucide.ChevronDown).Size(10.5, 10.5).Shrink(0).TextColor(tertiary(t).Alpha(.7))
		}
	})
	return b
}
