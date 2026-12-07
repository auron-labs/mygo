package components

import (
	"time"

	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// DialogOptions controls dismissal independently for each layer.
// The zero value allows backdrop clicks and Escape to dismiss the dialog.
type DialogOptions struct {
	DisableBackdropClose bool
	DisableEscapeClose   bool
	// Label is the accessible name. Applications supply localized text.
	Label string
	// Inset is the minimum viewport clearance in DIPs on every edge.
	// Non-positive values use 20. WindowDragHeight can increase this clearance.
	Inset float32
	// WindowDragHeight overrides the host's native window drag strip height
	// in DIPs. Non-positive values inherit WithDialogWindowDrag (zero without
	// a host). MyGo owns native drag and focus behavior.
	WindowDragHeight float32
	// DisableWindowDrag disables the strip, including an explicit height.
	DisableWindowDrag bool
}

// Dialog builds arbitrary content in a modal panel while open is true. The
// build function runs each time it opens and hands over the panel, which it
// may style. Build layers in back-to-front order; nested calls are supported.
// MyGo owns focus trapping and restoration. The panel is horizontally
// centered with spare vertical space biased below it. Its default maximum
// size leaves 20 logical pixels clear on every viewport edge; Inset overrides
// the clearance; WindowDragHeight can increase it. Content may customize the
// panel and should provide scrolling for long pages. Use DisableBackdropClose
// and DisableEscapeClose to keep a layer open.
func Dialog(open *ui.Signal[bool], options DialogOptions, build func(panel ui.Element)) {
	dialog(open, options, nil, build)
}

// dialog is Dialog, running dismissed as a backdrop press or Escape closes it.
func dialog(open *ui.Signal[bool], options DialogOptions, dismissed func(), build func(panel ui.Element)) {
	c := ui.Current()
	size := c.Size()
	dragHeight := options.WindowDragHeight
	if dragHeight <= 0 {
		dragHeight = dialogWindowDrag()
	}
	if options.DisableWindowDrag {
		dragHeight = 0
	}
	baseInset := options.Inset
	if baseInset <= 0 {
		baseInset = 20
	}
	// clearance is the room the panel leaves at every edge: the drag strip
	// is never taller than the window.
	clearance := func() float32 {
		return max(baseInset, min(max(0, dragHeight), max(0, size.Get().Height)))
	}
	// MyGo paints an exiting copy under its overlay siblings, so a nested
	// layer closing above its parent would drop behind it: only outermost
	// layers animate out.
	nested := dialogDepth() > 0
	dismiss := func(allowed bool) {
		if allowed {
			open.Set(false)
			if dismissed != nil {
				dismissed()
			}
		}
	}
	ui.Show(open, func() {
		ui.Overlay(func() {
			// The dim and the panel layer are separate so the panel can scale
			// without revealing the dim's edges.
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGBA(0, 0, 0, .18)), dialogMotion(nested, false))
			back := ui.Column().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Padding(clearance()) }), dialogMotion(nested, true))
			back.Modal()
			back.OnClick(func() { dismiss(!options.DisableBackdropClose) })
			back.OverlayShortcut(0, ui.KeyEscape, func() { dismiss(!options.DisableEscapeClose) })
			back.Children(func() {
				ui.Box().Style(s.Grow(1), s.MinHeight(0))
				panel := ui.Column().Role(ui.RoleDialog).Label(options.Label).Style(
					s.NoShrink(true), s.TextColor(s.Palette.Text), s.BorderWidth(1),
					themed(func(t *ui.Theme) s.Attr {
						return s.Of(s.Width(t.Space(110)), s.Padding(t.Space(5)), s.Gap(t.Space(3)), s.Radius(t.Radius*2),
							s.BorderColor(t.Background.Mix(t.Text, .25)),
							s.Shadow(s.BoxShadow{Y: t.Space(2), Blur: t.Space(6), Color: s.RGBA(0, 0, 0, .12)}))
					}),
					s.Dynamic(func() s.Attr {
						room, in := size.Get(), clearance()
						return s.Of(s.MaxWidth(max(0, room.Width-2*in)), s.MaxHeight(max(0, room.Height-2*in)))
					}),
				).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.96)})
				// A hit target, so blank panel space never dismisses the backdrop.
				panel.OnClick(func() {})
				panel.Children(func() {
					if build != nil {
						inDialog(func() { build(panel) })
					}
				})
				ui.Box().Style(s.Grow(2), s.MinHeight(0))
				if dragHeight > 0 {
					// A dedicated hit target, not a clickable backdrop or a forwarded
					// event: MyGo starts the native drag without dismissing this layer.
					ui.Box().Style(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0),
						s.Dynamic(func() s.Attr { return s.Height(min(dragHeight, max(0, size.Get().Height))) }),
					).DragWindow()
				}
			})
		})
	})
}

// dialogMotion is how a dialog layer enters and exits: the dim fades, the
// panel layer also rises and scales. MyGo keeps only the fades under Reduced
// Motion.
func dialogMotion(nested, pop bool) s.Attr {
	enter, exit := s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0))
	if pop {
		enter, exit = s.Enter(s.Opacity(0), s.Scale(.96), s.Y(8)), s.Exit(s.Opacity(0), s.Scale(.98))
	}
	if nested {
		exit = s.Attr{}
	}
	return s.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond}, Colors: true, Opacity: true, Pose: true}), enter, exit)
}

// DialogResult is emitted only in the frame of a user action. Store it in
// application state if needed later; this UI-thread API never blocks.
type DialogResult uint8

const (
	DialogNone DialogResult = iota
	DialogConfirmed
	DialogCancelled
)

// AlertDialogOptions supplies localized text and optional cancellation.
// ConfirmLabel must be supplied. HideCancel produces a one-button notice;
// backdrop and Escape dismissal still return DialogCancelled unless disabled.
// OnResult receives the user's choice; closing open from the application
// emits no result.
type AlertDialogOptions struct {
	DialogOptions
	Title, Message            string
	ConfirmLabel, CancelLabel string
	HideCancel                bool
	OnResult                  func(DialogResult)
}

// AlertDialog is a preset Dialog reporting confirmation or cancellation to
// options.OnResult.
func AlertDialog(open *ui.Signal[bool], options AlertDialogOptions) {
	report := func(r DialogResult) {
		if options.OnResult != nil {
			options.OnResult(r)
		}
	}
	opts := options.DialogOptions
	opts.Label = options.Title
	dialog(open, opts, func() { report(DialogCancelled) }, func(panel ui.Element) {
		panel.Role(ui.RoleAlertDialog)
		if options.Title != "" {
			Text(options.Title).Style(s.FontWeight(s.Bold))
		}
		if options.Message != "" {
			Text(options.Message).Style(s.TextColor(s.Palette.TextMuted))
		}
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.End), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(2)) })).Children(func() {
			if !options.HideCancel {
				Button(options.CancelLabel, ButtonSecondary).OnClick(func() {
					open.Set(false)
					report(DialogCancelled)
				})
			}
			Button(options.ConfirmLabel, ButtonPrimary).OnClick(func() {
				open.Set(false)
				report(DialogConfirmed)
			})
		})
	})
}
