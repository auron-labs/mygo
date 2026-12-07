package chat

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// QuotaRow is one account limit, such as Label "5-hour limit", Detail
// "Resets in 2h" and Value "63% left". Fraction is the remaining share, 0..1;
// a negative Fraction omits the bar, as for a balance.
type QuotaRow struct {
	Label, Detail, Value string
	Fraction             float64
}

// QuotaOptions describes one account's limits. ID is stable within a
// QuotaSummary. Leading precedes Title, such as a provider mark. The header's
// trailing edge shows Countdown, such as the time to the next automatic read
// ("04:59") or "Refreshing…", then a refresh action when RefreshLabel is set
// and an open action, such as the provider's usage page, when OpenLabel is
// set; Refreshing disables refreshing. Trailing adds further controls. Note
// explains missing or stale rows, and Loading shows placeholders while no
// rows have been read.
type QuotaOptions struct {
	ID, Title, Note         string
	Countdown               string
	RefreshLabel, OpenLabel string
	Refreshing              bool
	Leading                 func(size float32)
	Trailing                View
	Rows                    []QuotaRow
	Loading                 bool
}

// QuotaResult reports frame-local requests; the application reads usage and
// opens pages itself.
type QuotaResult struct {
	Root          ui.Element
	Refresh, Open bool
}

// Quota lists an account's limits with accent bars of what remains, warning
// from 20% left and alerting from 5%. The application reads and refreshes usage.
func Quota(options QuotaOptions) QuotaResult {
	c := ui.Current()
	var result QuotaResult
	t := c.Theme()
	result.Root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7)).Children(func() {
		// The 20-DIP header holds a fine pointer's compact actions; a coarse
		// one's TouchMin-sized actions raise it.
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(max(float32(20), components.TouchMin())), s.Align(s.Center), s.Gap(6)).Children(func() {
			if options.Leading != nil {
				options.Leading(13)
			}
			components.Text(options.Title).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12.5).TextColor(tertiary(t))
			if options.Countdown != "" {
				components.Text(options.Countdown).Shrink(0).SingleLine().FontSize(11.5).TextColor(tertiary(t))
			}
			if options.RefreshLabel != "" {
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				result.Refresh = quotaAction(options.RefreshLabel, lucide.RefreshCw).Disabled(options.Refreshing).Clicked() && !options.Refreshing
			}
			if options.OpenLabel != "" {
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				result.Open = quotaAction(options.OpenLabel, lucide.ExternalLink).Clicked()
			}
			if options.Trailing != nil {
				options.Trailing()
			}
		})
		for i, row := range options.Rows {
			ui.Column().Key(i).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
						components.Text(row.Label).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12.5)
						if row.Detail != "" {
							components.Text(row.Detail).Shrink(0).FontSize(11.5).TextColor(tertiary(t))
						}
					})
					components.Text(row.Value).Shrink(0).FontSize(12.5).TextColor(secondary(t))
				})
				if row.Fraction >= 0 {
					bar(row.Fraction, quotaColor(t, row.Fraction)).Style(s.Width(s.Fill), s.Height(6))
				}
			})
		}
		if options.Loading && len(options.Rows) == 0 {
			for range 2 {
				ui.Box().Style(s.Width(s.Fill), s.Height(6), s.Radius(3), s.Background(overlay(t)))
			}
		}
		if options.Note != "" {
			components.Text(options.Note).FillWidth().MinWidth(0).Wrap().FontSize(12).TextColor(tertiary(t))
		}
	})
	return result
}

// quotaAction is an icon button with a tooltip in a Quota header, the coarse
// pointer's minimum square when one points.
func quotaAction(label string, icon func() *ui.SVG) ui.Element {
	hit := max(float32(20), components.TouchMin())
	b := components.Button("", components.ButtonGhost).Label(label).Size(hit, hit).Padding(0).Shrink(0).Center()
	b.Children(func() { components.Icon(icon).Size(13, 13).Shrink(0) })
	components.Tooltip(b, label)
	return b
}

func quotaColor(t *ui.Theme, remaining float64) s.Color {
	switch {
	case remaining <= .05:
		return t.Danger
	case remaining <= .2:
		return t.Warning
	}
	return t.Accent
}

// QuotaSummaryOptions describes the limit to glance at, usually the one that
// applies to the chosen model, and the accounts the panel lists. Label is the
// accessible name and Tooltip the hover text.
type QuotaSummaryOptions struct {
	Label, Tooltip string
	Row            QuotaRow
	Quotas         []QuotaOptions
}

// QuotaSummaryResult reports the ID of a Quota whose refresh or open action
// was chosen this frame.
type QuotaSummaryResult struct {
	Root          ui.Element
	Refresh, Open string
}

// QuotaSummary is a compact footer control that shows Row's Detail, such as
// the time to reset, and a small accent bar of what remains, or Value for a
// balance.
// Clicking opens a panel with every Quota. The application chooses the row.
func QuotaSummary(state *MeterState, options QuotaSummaryOptions) QuotaSummaryResult {
	c := ui.Current()
	var result QuotaSummaryResult
	t := c.Theme()
	row := options.Row
	b := ui.ButtonBase().Label(options.Label).Style(s.Height(20), s.Padding(0, 5), s.Radius(5), s.NoShrink(true), s.Align(s.Center), s.Gap(6), s.Background(s.Transparent))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if state.Open {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(overlayStrong(t))
	} else if b.Hovered() || b.Focused() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(overlay(t))
	}
	b.Children(func() {
		if row.Fraction < 0 {
			components.Text(row.Value).Shrink(0).SingleLine().FontSize(11.5).TextColor(tertiary(t))
			return
		}
		if row.Detail != "" {
			components.Text(row.Detail).Shrink(0).SingleLine().FontSize(11.5).TextColor(tertiary(t))
		}
		bar(row.Fraction, s.Palette.Accent).Style(s.Width(48), s.Height(4))
	})
	if options.Tooltip != "" && !state.Open {
		components.Tooltip(b, options.Tooltip)
	}
	// TODO(mygo 1.0): this handler changes state.Open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		state.Open = !state.Open
	})
	components.Popover(b, &state.Open, func(panel ui.Element) {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		panel.Label(options.Label).Width(320).Padding(14).Gap(14).Children(func() {
			for i, q := range options.Quotas {
				ui.Column().Key(i).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
					r := Quota(q)
					if r.Refresh {
						result.Refresh = q.ID
					}
					if r.Open {
						result.Open = q.ID
					}
				})
			}
		})
	})
	result.Root = b
	return result
}
