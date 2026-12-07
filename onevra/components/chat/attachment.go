package chat

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// AttachmentPreviewOptions describes an application-prepared thumbnail.
// Label names the image for accessibility and its tooltip. An empty
// RemoveLabel makes it read-only. Loading and decoding belong to the host.
type AttachmentPreviewOptions struct {
	Label, RemoveLabel string
	Image              ui.ImageSource
}

// AttachmentPreviewResult reports a frame-local removal request.
type AttachmentPreviewResult struct {
	Root   ui.Element
	Remove bool
}

// AttachmentPreview shows a 64-point image tile with an optional remove
// action. A nil image shows a placeholder, without reading any file. Use it
// for rows of images only; Attachment keeps mixed rows at one height.
func AttachmentPreview(options AttachmentPreviewOptions) AttachmentPreviewResult {
	c := ui.Current()
	var result AttachmentPreviewResult
	t := c.Theme()
	result.Root = ui.Box().Style(s.Width(64), s.Height(64), s.NoShrink(true), s.Radius(8), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(strongBorder(t)), s.Background(s.Palette.
		Surface)).Children(func() {
		if options.Image != nil {
			ui.Image(options.Image).Fit(ui.Cover).Label(options.Label).Style(s.Width(62), s.Height(62), s.NoShrink(true))
		} else {
			ui.Box().Label(options.Label).Style(s.Width(62), s.Height(62), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				components.Icon(lucide.Image).Size(20, 20).TextColor(s.Palette.TextMuted)
			})
		}
		if options.RemoveLabel != "" {
			// Under a coarse pointer the hit square grows past the 18-point
			// badge it holds, which stays put in the tile's corner.
			hit := max(float32(18), components.TouchMin())
			b := ui.ButtonBase().Label(options.RemoveLabel).Style(s.Position(s.Absolute), s.Top(3), s.Right(3), s.Width(hit), s.Height(hit), s.Radius(5), s.Justify(s.End), s.Align(s.Start), s.Background(s.Transparent), s.TextColor(s.Palette.
				Text))
			b.Children(func() {
				// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				badge := ui.Box().Style(s.Width(18), s.Height(18), s.Radius(5), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Background.Alpha(.9)))
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if b.Hovered() || b.Focused() {
					// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					badge.Background(s.Palette.Surface).Border(1, s.Palette.Accent)
				}
				badge.Children(func() { components.Icon(lucide.X).Size(11, 11) })
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			result.Remove = b.Clicked()
		}
	})
	components.Tooltip(result.Root, options.Label)
	return result
}

// AttachmentOptions describes a file the host has already prepared. Detail
// is short trailing text, such as a size. Image is an optional decoded
// thumbnail; without one, Icon replaces the default file icon, such as
// lucide.Image for an image still being prepared. An empty RemoveLabel
// makes the chip read-only, as in a sent prompt.
type AttachmentOptions struct {
	Label, Detail, RemoveLabel string
	Image                      ui.ImageSource
	Icon                       func() *ui.SVG
}

// AttachmentResult reports a frame-local removal request.
type AttachmentResult struct {
	Root   ui.Element
	Remove bool
}

// Attachment shows a compact file chip with an optional remove action, for
// the composer's Attachments slot or a prompt. It performs no file I/O.
func Attachment(options AttachmentOptions) AttachmentResult {
	c := ui.Current()
	var result AttachmentResult
	t := c.Theme()
	// A coarse pointer gets the touch minimum's height and remove square; a
	// fine one the compact 30 and 18.
	// TODO(mygo 1.0): .Background(t.Background.Mix(t.Text, .035)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	result.Root = ui.Row().Style(s.MinWidth(0), s.MaxWidth(220), s.Height(max(float32(30), components.TouchMin())), s.Align(s.Center), s.Gap(6), s.Padding(0, 4), s.Radius(7), s.BorderWidth(1), s.BorderColor(strongBorder(t)), s.Background(t.Background.Mix(t.Text, .035))).Children(func() {
		if options.Image != nil {
			ui.Image(options.Image).Fit(ui.Cover).Style(s.Width(22), s.Height(22), s.Radius(4), s.NoShrink(true))
		} else {
			icon := options.Icon
			if icon == nil {
				icon = lucide.FileText
			}
			ui.Row().Style(s.Width(22), s.Height(22), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				components.Icon(icon).Size(13, 13).TextColor(tertiary(t))
			})
		}
		components.Text(options.Label).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12.5).TextColor(secondary(t))
		if options.Detail != "" {
			components.Text(options.Detail).Shrink(0).FontSize(11.5).TextColor(tertiary(t))
		}
		if options.RemoveLabel == "" {
			ui.Box().Style(s.Width(2))
			return
		}
		hit := max(float32(18), components.TouchMin())
		b := ui.ButtonBase().Label(options.RemoveLabel).Style(s.Width(hit), s.Height(hit), s.NoShrink(true), s.Radius(4), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Transparent), s.TextColor(tertiary(t)))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if b.Hovered() || b.Focused() {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Background(overlayStrong(t)).TextColor(s.Palette.Text)
		}
		b.Children(func() { components.Icon(lucide.X).Size(11, 11) })
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		result.Remove = b.Clicked()
	})
	return result
}
