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
// set; Refreshing disables refreshing. OnRefresh and OnOpen run when they are
// used; the application reads usage and opens pages itself. Trailing adds
// further controls. Note explains missing or stale rows, and Loading shows
// placeholders while no rows have been read.
type QuotaOptions struct {
	ID, Title, Note         string
	Countdown               string
	RefreshLabel, OpenLabel string
	Refreshing              bool
	OnRefresh, OnOpen       func()
	Leading                 func(size float32)
	Trailing                View
	Rows                    []QuotaRow
	Loading                 bool
}

// QuotaResult holds the quota's element.
type QuotaResult struct {
	Root ui.Element
}

// Quota lists an account's limits with accent bars of what remains, warning
// from 20% left and alerting from 5%. The application reads and refreshes usage.
func Quota(options QuotaOptions) QuotaResult {
	var result QuotaResult
	result.Root = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7)).Children(func() {
		// The 20-DIP header holds a fine pointer's compact actions; a coarse
		// one's TouchMin-sized actions raise it.
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6),
			themed(func(t *ui.Theme) s.Attr { return s.Height(max(float32(20), components.TouchMin())) })).Children(func() {
			if options.Leading != nil {
				options.Leading(13)
			}
			components.Text(options.Title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(12.5), colored(tertiary))
			if options.Countdown != "" {
				components.Text(options.Countdown).Style(s.Shrink(0), s.SingleLine(true), s.FontSize(11.5), colored(tertiary))
			}
			if options.RefreshLabel != "" {
				quotaAction(options.RefreshLabel, lucide.RefreshCw, options.OnRefresh).Disabled(options.Refreshing)
			}
			if options.OpenLabel != "" {
				quotaAction(options.OpenLabel, lucide.ExternalLink, options.OnOpen)
			}
			if options.Trailing != nil {
				options.Trailing()
			}
		})
		for i, row := range options.Rows {
			ui.Column().Key(i).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(7)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
						components.Text(row.Label).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(12.5))
						if row.Detail != "" {
							components.Text(row.Detail).Style(s.Shrink(0), s.FontSize(11.5), colored(tertiary))
						}
					})
					components.Text(row.Value).Style(s.Shrink(0), s.FontSize(12.5), colored(secondary))
				})
				if row.Fraction >= 0 {
					bar(row.Fraction, func(t *ui.Theme) s.Color { return quotaColor(t, row.Fraction) }).Style(s.Width(s.Fill), s.Height(6))
				}
			})
		}
		if options.Loading && len(options.Rows) == 0 {
			for range 2 {
				ui.Box().Style(s.Width(s.Fill), s.Height(6), s.Radius(3), filled(overlay))
			}
		}
		if options.Note != "" {
			components.Text(options.Note).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(12), colored(tertiary))
		}
	})
	return result
}

// quotaAction is an icon button with a tooltip in a Quota header, the coarse
// pointer's minimum square when one points.
func quotaAction(label string, icon func() *ui.SVG, onClick func()) ui.Element {
	b := components.Button("", components.ButtonGhost).Label(label).Style(s.Padding(0), s.Shrink(0), s.Justify(s.Center),
		themed(func(t *ui.Theme) s.Attr {
			hit := max(float32(20), components.TouchMin())
			return s.Of(s.Width(hit), s.Height(hit))
		}))
	b.OnClick(func() {
		if onClick != nil {
			onClick()
		}
	})
	b.Children(func() { glyphOf(icon, 13, nil) })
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
// accessible name and Tooltip the hover text. OnRefresh and OnOpen get the ID
// of the Quota whose refresh or open action was used, in place of the
// Quotas' own handlers.
type QuotaSummaryOptions struct {
	Label, Tooltip    string
	Row               QuotaRow
	Quotas            []QuotaOptions
	OnRefresh, OnOpen func(id string)
}

// QuotaSummaryResult holds the summary's element.
type QuotaSummaryResult struct {
	Root ui.Element
}

// QuotaSummary is a compact footer control that shows Row's Detail, such as
// the time to reset, and a small accent bar of what remains, or Value for a
// balance.
// Clicking opens a panel with every Quota. The application chooses the row.
func QuotaSummary(state *MeterState, options QuotaSummaryOptions) QuotaSummaryResult {
	state.init()
	var result QuotaSummaryResult
	row := options.Row
	b := ui.ButtonBase().Label(options.Label).Style(s.Height(20), s.Padding(0, 5), s.Radius(5), s.NoShrink(true), s.Align(s.Center), s.Gap(6),
		s.Background(s.Transparent), s.Hover(s.Background(overlayTone)), s.Focused(s.Background(overlayTone)), openFace(state.Open.Get))
	b.Children(func() {
		if row.Fraction < 0 {
			components.Text(row.Value).Style(s.Shrink(0), s.SingleLine(true), s.FontSize(11.5), colored(tertiary))
			return
		}
		if row.Detail != "" {
			components.Text(row.Detail).Style(s.Shrink(0), s.SingleLine(true), s.FontSize(11.5), colored(tertiary))
		}
		bar(row.Fraction, func(t *ui.Theme) s.Color { return t.Accent }).Style(s.Width(48), s.Height(4))
	})
	if options.Tooltip != "" {
		components.Tooltip(b, func() string {
			if state.Open.Get() {
				return ""
			}
			return options.Tooltip
		})
	}
	b.OnClick(func() { state.Open.Update(func(open bool) bool { return !open }) })
	components.Popover(b, state.Open, func(panel ui.Element) {
		panel.Label(options.Label).Style(s.Width(320), s.Padding(14), s.Gap(14)).Children(func() {
			for i, q := range options.Quotas {
				ui.Column().Key(i).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
					q.OnRefresh = func() {
						if options.OnRefresh != nil {
							options.OnRefresh(q.ID)
						}
					}
					q.OnOpen = func() {
						if options.OnOpen != nil {
							options.OnOpen(q.ID)
						}
					}
					Quota(q)
				})
			}
		})
	})
	result.Root = b
	return result
}
