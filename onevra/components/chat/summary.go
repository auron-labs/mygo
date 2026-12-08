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

// SummaryState retains whether the list is expanded. Its zero value is
// compact; the signal is made when the summary is first built.
type SummaryState struct {
	Expanded *ui.Signal[bool]
	scope    *ConversationState
}

// SummaryOptions supplies already-prepared result information. The compact view
// shows three items; expansion shows at most 100. MoreLabel and LessLabel must
// describe the actual visible limits for the application's collection. Action
// remains available for opening the full result in an application-owned view:
// OnAction runs for it, and OnSelect gets the ID of an item chosen.
type SummaryOptions struct {
	Title, Description, ActionLabel, MoreLabel, LessLabel string
	Items                                                 []SummaryItem
	// Metadata replaces Description; builders run only for visible items.
	Metadata View
	OnAction func()
	OnSelect func(id string)
}

// SummaryResult holds the summary's element; it performs no file or network I/O.
type SummaryResult struct {
	Root ui.Element
}

// ResultSummary displays a bounded artifact list outside the execution fold.
func ResultSummary(state *SummaryState, options SummaryOptions) SummaryResult {
	if state.Expanded == nil {
		state.Expanded = ui.NewSignal(false)
	}
	scope := remember(&state.scope)
	var result SummaryResult
	result.Root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Text.Alpha(.035)),
		themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius * 1.5) })).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center),
			themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(3)), s.Padding(t.Space(3))) })).Children(func() {
			iconSize := themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(5)), s.Height(t.Space(5))) })
			components.Icon(lucide.Files).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted), iconSize)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), themedGap(1)).Children(func() {
				components.Text(options.Title).Style(s.FontWeight(s.Bold))
				if options.Metadata != nil {
					ui.Row().Style(themedGap(2)).Children(func() { options.Metadata() })
				} else if options.Description != "" {
					components.Text(options.Description).Style(s.TextColor(s.Palette.TextMuted))
				}
			})
			if options.ActionLabel != "" {
				components.Button(options.ActionLabel, components.ButtonOutline).OnClick(func() {
					if options.OnAction != nil {
						options.OnAction()
					}
				})
			}
		})
		ui.Dynamic(func() {
			limit := 3
			if state.Expanded.Get() {
				limit = 100
			}
			for _, item := range options.Items[:min(len(options.Items), limit)] {
				ui.Column().Key(item.ID).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
					b := components.Button("", components.ButtonGhost).Label(item.Label).Style(s.Width(s.Fill), s.MinWidth(0), s.Radius(0),
						themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(2), t.Space(3)) }))
					b.OnClick(func() {
						if options.OnSelect != nil {
							options.OnSelect(item.ID)
						}
					})
					b.Children(func() {
						components.Text(item.Label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
						if item.Metadata != nil {
							ui.Row().Style(themedGap(2), s.NoShrink(true)).Children(func() { item.Metadata() })
						} else {
							components.Text(item.Detail).Style(s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						}
					})
				})
			}
		})
		if len(options.Items) > 3 {
			label := func() string {
				if state.Expanded.Get() {
					return options.LessLabel
				}
				return options.MoreLabel
			}
			more := components.Button("", components.ButtonGhost).Style(s.Width(s.Fill), s.Radius(0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
			more.Label(label).OnClick(func() {
				state.Expanded.Update(func(v bool) bool { return !v })
				scope.pause()
			})
			more.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
		}
	})
	return result
}

// themedGap is a gap of n theme spacing units.
func themedGap(n float32) s.Attr {
	return themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(n)) })
}
