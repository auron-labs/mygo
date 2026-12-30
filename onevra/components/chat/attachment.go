package chat

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// AttachmentPreviewOptions describes an application-prepared thumbnail.
// Label names the image for accessibility and its tooltip. An empty
// RemoveLabel makes it read-only, and OnRemove runs when it is used. Loading
// and decoding belong to the host.
type AttachmentPreviewOptions struct {
	Label, RemoveLabel string
	Image              ui.Reader[ui.ImageSource]
	OnRemove           func()
}

// AttachmentPreviewResult holds the tile's element.
type AttachmentPreviewResult struct {
	Root ui.Element
}

// AttachmentPreview shows a 64-point image tile with an optional remove
// action. A nil image shows a placeholder, without reading any file. Use it
// for rows of images only; Attachment keeps mixed rows at one height.
func AttachmentPreview(options AttachmentPreviewOptions) AttachmentPreviewResult {
	var result AttachmentPreviewResult
	result.Root = ui.Box().Style(s.Width(64), s.Height(64), s.NoShrink(true), s.Radius(8), s.Overflow(s.Clip), s.BorderWidth(1), s.Background(s.Palette.Surface), ruled(strongBorder)).Children(func() {
		if options.Image != nil {
			imageOf(options.Image).Fit(ui.Cover).Label(options.Label).Style(s.Width(62), s.Height(62), s.NoShrink(true))
		} else {
			ui.Box().Label(options.Label).Style(s.Width(62), s.Height(62), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				glyphOf(lucide.Image, 20, nil).Style(s.TextColor(s.Palette.TextMuted))
			})
		}
		if options.RemoveLabel != "" {
			// Under a coarse pointer the hit square grows past the 18-point
			// badge it holds, which stays put in the tile's corner.
			b := ui.ButtonBase().Label(options.RemoveLabel).Group().Style(s.Position(s.Absolute), s.Top(3), s.Right(3), s.Radius(5), s.Justify(s.End), s.Align(s.Start), s.Background(s.Transparent), s.TextColor(s.Palette.Text),
				themed(func(t *ui.Theme) s.Attr {
					hit := max(float32(18), components.TouchMin())
					return s.Of(s.Width(hit), s.Height(hit))
				}))
			b.OnClick(func() {
				if options.OnRemove != nil {
					options.OnRemove()
				}
			})
			b.Children(func() {
				ui.Box().Style(s.Width(18), s.Height(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Background.Alpha(.9)),
					s.GroupHover(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Accent)),
					s.GroupFocusWithin(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Accent))).Children(func() {
					glyphOf(lucide.X, 11, nil)
				})
			})
		}
	})
	components.Tooltip(result.Root, options.Label)
	return result
}

// AttachmentOptions describes a file attached to a message, either the next
// one or one already sent. Detail is short trailing text, such as a size.
// Image is an optional decoded thumbnail; without one, Icon replaces the
// default file icon, such as lucide.Image for an image without a thumbnail.
// RemoveLabel names the remove action, which OnRemove handles; an empty one
// makes the chip read-only, as in a sent prompt.
type AttachmentOptions struct {
	Label, Detail, RemoveLabel string
	Image                      ui.Reader[ui.ImageSource]
	Icon                       func() *ui.SVG
	OnRemove                   func()
	// Preparing shows an activity indicator in place of the thumbnail or
	// icon, while the host still reads or converts the file.
	Preparing bool
}

// AttachmentResult holds the chip's element.
type AttachmentResult struct {
	Root ui.Element
}

// Attachment shows a compact file chip with an optional remove action, for
// the composer's Attachments slot or a prompt. It performs no file I/O.
func Attachment(options AttachmentOptions) AttachmentResult {
	var result AttachmentResult
	// A coarse pointer gets the touch minimum's height and remove square; a
	// fine one the compact 30 and 18.
	result.Root = ui.Row().Style(s.MinWidth(0), s.MaxWidth(220), s.Align(s.Center), s.Gap(6), s.Padding(0, 4), s.Radius(7), s.BorderWidth(1),
		ruled(strongBorder), filled(func(t *ui.Theme) s.Color { return t.Background.Mix(t.Text, .035) }),
		themed(func(t *ui.Theme) s.Attr { return s.Height(max(float32(30), components.TouchMin())) })).Children(func() {
		switch {
		case options.Preparing:
			ui.Row().Style(s.Width(22), s.Height(22), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				components.Spinner(components.SpinnerRing).Label(l10n.In(ui.Current().Locale()).Label("chatPreparing", options.Label)).Style(s.Width(12), s.Height(12))
			})
		case options.Image != nil:
			imageOf(options.Image).Fit(ui.Cover).Style(s.Width(22), s.Height(22), s.Radius(4), s.NoShrink(true))
		default:
			icon := options.Icon
			if icon == nil {
				icon = lucide.FileText
			}
			ui.Row().Style(s.Width(22), s.Height(22), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				glyphOf(icon, 13, tertiary)
			})
		}
		components.Text(options.Label).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(12.5), colored(secondary))
		if options.Detail != "" {
			components.Text(options.Detail).Style(s.Shrink(0), s.FontSize(11.5), colored(tertiary))
		}
		if options.RemoveLabel == "" {
			ui.Box().Style(s.Width(2))
			return
		}
		b := ui.ButtonBase().Label(options.RemoveLabel).Style(s.NoShrink(true), s.Radius(4), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Transparent),
			themed(func(t *ui.Theme) s.Attr {
				hit := max(float32(18), components.TouchMin())
				return s.Of(s.Width(hit), s.Height(hit), s.TextColor(tertiary(t)),
					s.Hover(s.Background(overlayStrong(t)), s.TextColor(s.Palette.Text)),
					s.Focused(s.Background(overlayStrong(t)), s.TextColor(s.Palette.Text)))
			}))
		b.OnClick(func() {
			if options.OnRemove != nil {
				options.OnRemove()
			}
		})
		b.Children(func() { glyphOf(lucide.X, 11, nil) })
	})
	return result
}
