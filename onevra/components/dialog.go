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

// Dialog builds arbitrary content in a modal panel and returns its frame-local
// handle (absent when closed). Applications own open and call Dialog every frame.
// Build layers in back-to-front order, with stable keyed parents for independent
// dialogs. Nested calls are supported. MyGo owns focus trapping and restoration.
// The panel is horizontally centered with spare vertical space biased below it.
// Its default maximum size leaves 20 logical pixels clear on every viewport edge;
// Inset overrides the clearance; WindowDragHeight can increase it.
// Content may customize the panel and should provide scrolling for long pages.
// The returned panel does not report Dismissed; use DisableBackdropClose and
// DisableEscapeClose to keep a layer open.
func Dialog(open *bool, options DialogOptions, build func(panel ui.Element)) ui.Element {
	c := ui.Current()
	var panel ui.Element
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !*open {
		// Keep the overlay root alive so the next opening animates in and a
		// layer that just closed has a parent for its exit.
		ui.Overlay(func() {})
		return panel
	}
	t := c.Theme()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, h := c.Size()
	// Distribute spare vertical space 1:2 above/below the panel.
	inset := options.Inset
	if inset <= 0 {
		inset = 20
	}
	dragHeight := options.WindowDragHeight
	if dragHeight <= 0 {
		dragHeight = *dialogWindowDrag()
	}
	if options.DisableWindowDrag {
		dragHeight = 0
	}
	dragHeight = min(max(0, dragHeight), max(0, h))
	inset = max(inset, dragHeight)
	// MyGo paints an exiting copy under its overlay siblings, so a nested
	// layer closing above its parent would drop behind it: only outermost
	// layers animate out.
	depth := dialogDepth()
	fade, pop := dialogFade, dialogPop
	if *depth > 0 {
		fade.Exit, pop.Exit = nil, nil
	}
	ui.Overlay(func() {
		// The dim and the panel layer are separate so the panel can scale
		// without revealing the dim's edges.
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.RGBA(0, 0, 0, .18))).Transition(fade)
		// TODO(mygo 1.0): .Padding(inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		back := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Padding(inset)).Modal().Transition(pop)
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		clicked := back.Clicked()
		escape := back.OverlayShortcut(0, ui.KeyEscape)
		if clicked && !options.DisableBackdropClose || escape && !options.DisableEscapeClose {
			*open = false
		}
		back.Children(func() {
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
			// TODO(mygo 1.0): .Width(t.Space(110)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(max(0, w-2*inset)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxHeight(max(0, h-2*inset)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(t.Background.Mix(t.Text, .25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Shadow(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			panel = ui.Column().Role(ui.RoleDialog).Label(options.Label).
				Style(s.Width(t.Space(110)), s.MaxWidth(max(0, w-2*inset)), s.MaxHeight(max(0, h-2*inset)), s.NoShrink(true), s.Padding(t.Space(5)), s.Gap(t.Space(3)), s.Radius(t.Radius*2), s.TextColor(s.Palette.
					Text), s.BorderWidth(1), s.BorderColor(t.Background.Mix(t.Text, .25)), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: s.RGBA(0, 0, 0, .12)})).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.96)})

			// Register a hit target so blank panel space never dismisses the backdrop.
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			panel.Clicked()
			panel.Children(func() {
				if build != nil {
					*depth++
					defer func() { *depth-- }()
					build(panel)
				}
			})
			ui.Box().Style(s.Grow(2), s.MinHeight(0))
			if dragHeight > 0 {
				// A dedicated hit target, not a clickable backdrop or a forwarded
				// event: MyGo starts the native drag without dismissing this layer.
				// TODO(mygo 1.0): .Height(dragHeight) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Height(dragHeight)).DragWindow()
			}
		})
	})
	return panel
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
// Dialog layers enter and exit through MyGo transitions, which keep only
// the fades under Reduced Motion.
var (
	dialogFade = ui.ElementTransition{
		Duration: 180 * time.Millisecond, Colors: true,
		Enter: &ui.Motion{Opacity: 0}, Exit: &ui.Motion{Opacity: 0},
	}
	dialogPop = ui.ElementTransition{
		Duration: 180 * time.Millisecond, Colors: true,
		Enter: &ui.Motion{Opacity: 0, Scale: .96, Y: 8}, Exit: &ui.Motion{Opacity: 0, Scale: .98},
	}
)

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
type AlertDialogOptions struct {
	DialogOptions
	Title, Message            string
	ConfirmLabel, CancelLabel string
	HideCancel                bool
}

// AlertDialog is a preset Dialog returning confirmation or cancellation.
// Programmatically closing open does not emit a result.
func AlertDialog(open *bool, options AlertDialogOptions) DialogResult {
	c := ui.Current()
	result := DialogNone
	wasOpen := *open
	opts := options.DialogOptions
	opts.Label = options.Title
	Dialog(open, opts, func(panel ui.Element) {
		panel.Role(ui.RoleAlertDialog)
		if options.Title != "" {
			Text(options.Title).Bold()
		}
		if options.Message != "" {
			Text(options.Message).TextColor(s.Palette.TextMuted)
		}
		// TODO(mygo 1.0): .Gap(c.Theme().Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.End), s.Gap(c.Theme().Space(2))).Children(func() {
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if !options.HideCancel && Button(options.CancelLabel, ButtonSecondary).Clicked() {
				result = DialogCancelled
				*open = false
			}
			// TODO(mygo 1.0): this handler changes result, *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			Button(options.ConfirmLabel, ButtonPrimary).OnClick(func() {
				result = DialogConfirmed
				*open = false
			})
		})
	})
	if wasOpen && !*open && result == DialogNone {
		result = DialogCancelled
	}
	return result
}
