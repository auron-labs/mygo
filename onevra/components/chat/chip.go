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
	Image ui.Reader[ui.ImageSource]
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
// ellipsis when the row is tight; it follows a label that is a function,
// signal or memo. Attach OnClick or a native menu to
// interactive chips; a ReadOnly chip is not a button.
func Chip[V ui.StringValue](label V, options ChipOptions) ui.Element {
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
	b.Label(label).Style(s.MinWidth(0), s.Shrink(1), s.Padding(0, 7), s.Radius(6), s.Align(s.Center), s.Gap(6), s.Background(s.Transparent),
		s.Disabled(s.Opacity(.7)), colored(secondary),
		themed(func(t *ui.Theme) s.Attr {
			face := s.Height(max(float32(26), components.TouchMin()))
			if options.ReadOnly {
				return face
			}
			return s.Of(face, s.Hover(s.Background(overlay(t))), s.Focused(s.Background(overlay(t))))
		}))
	b.Children(func() {
		switch {
		case options.Leading != nil:
			options.Leading(14)
		case options.Image != nil:
			imageOf(options.Image).Fit(ui.Contain).Style(s.Width(14), s.Height(14), s.Radius(3), s.NoShrink(true))
		case options.Icon != nil:
			glyphOf(options.Icon, 12, tertiary)
		}
		ui.Text(label).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(12.5), colored(secondary))
		if options.Caret && !options.ReadOnly {
			glyphOf(lucide.ChevronDown, 10.5, func(t *ui.Theme) s.Color { return tertiary(t).Alpha(.7) })
		}
	})
	return b
}
