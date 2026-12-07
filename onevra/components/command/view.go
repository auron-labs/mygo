package command

import (
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CommandView builds search and grouped virtual results in a bounded parent,
// independently of any dialog. Expanded results fill that parent; collapsed search uses only
// the input's height. The host supplies the available size. Up/Down keep
// focus in the search field and skip disabled commands, stopping at either end.
// MyGo owns text editing and IME handling. Tab follows normal focus navigation.
// Stable keyed parents distinguish independently built views. The view paints
// no background, so the host's surface or window material shows through.
func CommandView(s *State, items []Item, options Options) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(0))
	root.Children(func() {
		input := components.TextBox(&s.Query, components.TextBoxOptions{}).
			Label(fallback(options.SearchLabel, l10n.In(c.Locale()).Text("searchCommands"))).Placeholder(fallback(options.Placeholder, l10n.In(c.Locale()).Text("searchCommandsPlaceholder"))).
			FillWidth().Shrink(0).FontSize(t.Rem(1.15)).
			Padding(t.Space(4.5), t.Space(4.5), t.Space(4.5), t.Space(12)).
			Background(style.Transparent).Border(0, style.Transparent).Radius(0).FocusRing(false)
		input.DrawOver(func(p *ui.Painter, r ui.Rect) {
			size := t.Space(5)
			p.Icon(lucide.Search(), ui.Rect{X: r.X + t.Space(4.5), Y: r.Y + (r.H-size)/2, W: size, H: size}, style.Palette.TextMuted)
		})
		// Resolve bound input before deriving results for this frame.
		input.Changed()
		s.composing = input.Composing()
		if s.refocus {
			input.Focus()
			s.refocus = false
		}
		if !s.inputSource.attempted && options.InputSource != "" {
			if !s.inputSource.waited {
				// Modal focus and the native input context are committed after
				// this build. Select on a subsequent frame, not during creation.
				s.inputSource.waited = true
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(time.Millisecond)
			} else if input.Focused() && !s.composing {
				s.InputSourceError = s.inputSource.begin(options.InputSource, options.KeepInputSource, selectInputSource)
			}
		}
		if !resultsExpanded(s, options) {
			s.sync(nil)
			return
		}
		// TODO(mygo 1.0): .FillHeight is an attribute now: put s.Height(s.Fill) in the element's Style, given a signal or a function of the state
		root.FillHeight()
		results := items
		if !options.PreFiltered {
			filter := options.Filter
			if filter == nil {
				filter = Filter
			}
			results = filter(items, s.Query)
		}
		results = grouped(results)
		if options.Loading || options.Error != "" {
			results = nil
		}
		s.sync(results)
		activate := func(id string) {
			for _, item := range results {
				if item.ID == id && id != "" && !item.Disabled {
					s.ActiveID = id
					if options.OnActivate != nil {
						options.OnActivate(id)
					}
					return
				}
			}
		}
		input.OnShortcut(0, ui.KeyDown, func() { s.move(results, 1) })
		input.OnShortcut(0, ui.KeyUp, func() { s.move(results, -1) })
		input.OnSubmit(func() { activate(s.ActiveID) })
		if len(results) == 0 {
			message := fallback(options.EmptyText, l10n.In(c.Locale()).Text("noMatchingCommands"))
			if options.Loading {
				message = fallback(options.LoadingText, l10n.In(c.Locale()).Text("loading"))
			}
			if options.Error != "" {
				message = options.Error
			}
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0), style.Padding(t.Space(4)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				components.Text(message).Role(ui.RoleStatus).TextColor(style.Palette.TextMuted).Wrap()
			})
		} else {
			s.scroll.Key = func(i int) any { return results[i].ID }
			components.List(&s.scroll, len(results), func(i int) {
				item := results[i]
				if item.Group != "" && (i == 0 || results[i-1].Group != item.Group) {
					components.Text(item.Group).TextColor(style.Palette.TextMuted).FontSize(t.Rem(.8)).Padding(t.Space(2), t.Space(2.5)).SingleLine()
				}
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(t.Space(2.5)), style.Padding(t.Space(2.5), t.Space(2.5)), style.Radius(t.Radius*1.5), style.TextColor(style.Palette.
					Text)).Role(ui.RoleButton).
					Label(item.Title).Description(item.Description).Disabled(item.Disabled || item.ID == "").Selected(item.ID == s.ActiveID)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if item.ID == s.ActiveID {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Background(style.Palette.Text.Alpha(.1))
					input.ActiveDescendant(row)
				} else if row.Hovered() && !item.Disabled {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Background(style.Palette.Text.Alpha(.04))
				}
				row.OnClick(func() { s.refocus = true; activate(item.ID) })
				row.Children(func() {
					if item.Leading != nil {
						item.Leading(t.Space(5))
					} else if item.Icon != nil {
						components.Icon(item.Icon).Size(t.Space(5), t.Space(5)).Shrink(0)
					}
					ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						color := style.Palette.Text
						if item.Disabled {
							color = style.Palette.TextMuted
						}
						components.Text(item.Title).TextColor(color).SingleLine()
						if item.Description != "" {
							components.Text(item.Description).TextColor(style.Palette.TextMuted).FontSize(t.Rem(.85)).SingleLine()
						}
					})
					if item.Trailing != nil {
						item.Trailing()
					}
					if item.Shortcut != "" {
						components.Text(item.Shortcut).TextColor(style.Palette.TextMuted).FontSize(t.Rem(.8)).Shrink(0).SingleLine()
					}
				})
			}).Label(fallback(options.ResultsLabel, l10n.In(c.Locale()).Text("commands"))).Fill().MinHeight(0).Padding(0, t.Space(2), t.Space(3), t.Space(2))
		}
	})
	return root
}
