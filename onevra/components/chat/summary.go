package chat

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SummaryItem describes an artifact or result; metadata and activation are
// application-owned. IDs must be nonempty and unique within the summary.
type SummaryItem struct {
	ID, Label, Detail string
	// Metadata replaces Detail with application-built badges or metrics.
	Metadata View
}

type SummaryState struct{ Expanded bool }

// SummaryOptions supplies already-prepared result information. The compact view
// shows three items; expansion shows at most 100. MoreLabel and LessLabel must
// describe the actual visible limits for the application's collection. Action
// remains available for opening the full result in an application-owned view.
type SummaryOptions struct {
	Title, Description, ActionLabel, MoreLabel, LessLabel string
	Items                                                 []SummaryItem
	// Metadata replaces Description; builders run only for visible items.
	Metadata View
}

// SummaryResult reports frame-local actions; it performs no file or network I/O.
type SummaryResult struct {
	Root       ui.Element
	Action     bool
	SelectedID string
}

// ResultSummary displays a bounded artifact list outside the execution fold.
func ResultSummary(state *SummaryState, options SummaryOptions) SummaryResult {
	c := ui.Current()
	var result SummaryResult
	t := c.Theme()
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(.035)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	result.Root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Radius(t.Radius*1.5), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Text.Alpha(.035))).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			components.Icon(lucide.Files).Size(t.Space(5), t.Space(5)).Shrink(0).TextColor(s.Palette.TextMuted)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				components.Text(options.Title).Bold()
				if options.Metadata != nil {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(2))).Children(func() { options.Metadata() })
				} else if options.Description != "" {
					components.Text(options.Description).TextColor(s.Palette.TextMuted)
				}
			})
			if options.ActionLabel != "" {
				result.Action = components.Button(options.ActionLabel, components.ButtonOutline).Clicked()
			}
		})
		limit := 3
		if state.Expanded {
			limit = 100
		}
		for _, item := range options.Items[:min(len(options.Items), limit)] {
			ui.Column().Key(item.ID).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
				b := components.Button("", components.ButtonGhost).FillWidth().MinWidth(0).Radius(0).Label(item.Label).Padding(t.Space(2), t.Space(3))
				b.Children(func() {
					components.Text(item.Label).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					if item.Metadata != nil {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(2)), s.NoShrink(true)).Children(func() { item.Metadata() })
					} else {
						components.Text(item.Detail).TextColor(s.Palette.TextMuted).Shrink(0)
					}
				})
				if b.Clicked() {
					result.SelectedID = item.ID
				}
			})
		}
		if len(options.Items) > 3 {
			label := options.MoreLabel
			if state.Expanded {
				label = options.LessLabel
			}
			if components.Button(label, components.ButtonGhost).FillWidth().Radius(0).BorderWidth(1, 0, 0, 0).BorderColor(s.Palette.Border).Clicked() {
				state.Expanded = !state.Expanded
				pauseConversation()
			}
		}
	})
	return result
}
