package command

import (
	"strings"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CommandView builds search and grouped virtual results in a bounded parent,
// independently of any dialog. Expanded results fill that parent; collapsed search uses only
// the input's height. The host supplies the available size. items may be a
// slice, or a function, signal or memo of one, which the view follows. Up/Down
// keep focus in the search field and skip disabled commands, stopping at
// either end.
// MyGo owns text editing and IME handling. Tab follows normal focus navigation.
// Stable keyed parents distinguish independently built views. The view paints
// no background, so the host's surface or window material shows through.
func CommandView[V ui.ListValue[Item]](s *State, items V, options Options) ui.Element {
	s.ensure()
	c := ui.Current()
	m := l10n.In(c.Locale())
	query, active := s.Query, s.ActiveID
	read := itemsOf(items)
	loading := func() bool { return options.Loading != nil && options.Loading.Get() }
	failure := func() string {
		if options.Error == nil {
			return ""
		}
		return options.Error.Get()
	}
	expanded := ui.NewMemo(func() bool {
		return !options.ExpandOnSearch || strings.TrimSpace(query.Get()) != ""
	})
	results := ui.NewMemoFunc(func() []Item {
		if !expanded.Get() {
			return nil
		}
		found := read()
		if !options.PreFiltered {
			filter := options.Filter
			if filter == nil {
				filter = Filter
			}
			found = filter(found, query.Get())
		}
		if loading() || failure() != "" {
			return nil
		}
		return grouped(found)
	}, nil)
	empty := ui.NewMemo(func() bool { return len(results.Get()) == 0 })
	// sync follows the query and the active command too, so a host's choice
	// is reconciled against the results it was made among.
	ui.WatchFunc(func() []Item {
		query.Get()
		active.Get()
		return results.Get()
	}, func(found, _ []Item) { s.sync(found) }, nil)

	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(0),
		style.Dynamic(func() style.Attr {
			if expanded.Get() {
				return style.Height(style.Fill)
			}
			return style.Of()
		}))
	root.Children(func() {
		input := ui.TextInputBase(query)
		input.Label(fallback(options.SearchLabel, m.Text("searchCommands")))
		input.Placeholder(fallback(options.Placeholder, m.Text("searchCommandsPlaceholder")))
		input.FocusRing(false)
		input.Style(style.Width(style.Fill), style.NoShrink(true), style.Background(style.Transparent),
			style.BorderWidth(0), style.Radius(0), style.TextColor(style.Palette.Text),
			themed(func(t *ui.Theme) style.Attr {
				return style.Of(style.FontSize(t.Rem(1.15)), style.Padding(t.Space(4.5), t.Space(4.5), t.Space(4.5), t.Space(12)))
			}))
		input.DrawOver(func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			size := t.Space(5)
			p.Icon(lucide.Search(), ui.Rect{X: r.X + t.Space(4.5), Y: r.Y + (r.H-size)/2, W: size, H: size}, style.Palette.TextMuted)
		})
		s.focus = func() { input.Focus() }
		if s.refocus {
			input.AutoFocus()
			s.refocus = false
		}
		if options.InputSource != "" {
			// Selected once the field has the focus, and not mid-composition.
			ui.Watch(func() bool { return input.Focused() && !input.Composing() }, func(ready, _ bool) {
				if ready && !s.inputSource.attempted {
					s.InputSourceError = s.inputSource.begin(options.InputSource, options.KeepInputSource, selectInputSource)
				}
			})
		}
		activate := func(id string) {
			for _, item := range results.Peek() {
				if item.ID == id && id != "" && !item.Disabled {
					active.Set(id)
					if options.OnActivate != nil {
						options.OnActivate(id)
					}
					return
				}
			}
		}
		input.OnShortcut(0, ui.KeyDown, func() { s.move(results.Peek(), 1) })
		input.OnShortcut(0, ui.KeyUp, func() { s.move(results.Peek(), -1) })
		input.OnSubmit(func() { activate(active.Peek()) })

		ui.Show(expanded, func() {
			ui.Show(empty, func() { emptyMessage(m, options, loading, failure) }, func() { resultList(s, c, results, options, input, activate) })
		})
	})
	return root
}

func emptyMessage(m l10n.Messages, options Options, loading func() bool, failure func() string) {
	message := func() string {
		switch {
		case failure() != "":
			return failure()
		case loading():
			return fallback(options.LoadingText, m.Text("loading"))
		}
		return fallback(options.EmptyText, m.Text("noMatchingCommands"))
	}
	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center),
		themed(func(t *ui.Theme) style.Attr { return style.Padding(t.Space(4)) })).Children(func() {
		ui.Text(message).Role(ui.RoleStatus).Style(style.TextColor(style.Palette.TextMuted))
	})
}

func resultList(s *State, c *ui.Context, results *ui.Memo[[]Item], options Options, input *ui.TextInputElement, activate func(string)) {
	m := l10n.In(c.Locale())
	active := s.ActiveID
	s.scroll.Key = func(i int) any { return results.Peek()[i].ID }
	components.List(&s.scroll, func() int { return len(results.Get()) }, func(i int) {
		item := results.Peek()[i]
		if item.Group != "" && (i == 0 || results.Peek()[i-1].Group != item.Group) {
			components.Text(item.Group).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true),
				themed(func(t *ui.Theme) style.Attr {
					return style.Of(style.FontSize(t.Rem(.8)), style.Padding(t.Space(2), t.Space(2.5)))
				}))
		}
		chosen := func() bool { return active.Get() == item.ID }
		row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.TextColor(style.Palette.Text),
			themed(func(t *ui.Theme) style.Attr {
				return style.Of(style.Gap(t.Space(2.5)), style.Padding(t.Space(2.5), t.Space(2.5)), style.Radius(t.Radius*1.5))
			}),
			style.Dynamic(func() style.Attr {
				switch {
				case chosen():
					return style.Background(style.Palette.Text.Alpha(.1))
				case item.Disabled:
					return style.Of()
				}
				return style.Hover(style.Background(style.Palette.Text.Alpha(.04)))
			})).Role(ui.RoleButton).
			Label(item.Title).Description(item.Description).Disabled(item.Disabled || item.ID == "").Selected(chosen)
		ui.Watch(chosen, func(on, _ bool) {
			if on {
				input.ActiveDescendant(row)
			}
		})
		row.OnClick(func() { input.Focus(); activate(item.ID) })
		row.Children(func() {
			size := ui.Untrack(func() float32 { return ui.Current().Theme().Space(5) })
			if item.Leading != nil {
				item.Leading(size)
			} else if item.Icon != nil {
				components.Icon(item.Icon).Style(style.Width(size), style.Height(size), style.NoShrink(true))
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				color := style.Palette.Text
				if item.Disabled {
					color = style.Palette.TextMuted
				}
				components.Text(item.Title).Style(style.TextColor(color), style.SingleLine(true))
				if item.Description != "" {
					components.Text(item.Description).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true),
						themed(func(t *ui.Theme) style.Attr { return style.FontSize(t.Rem(.85)) }))
				}
			})
			if item.Trailing != nil {
				item.Trailing()
			}
			if item.Shortcut != "" {
				components.Text(item.Shortcut).Style(style.TextColor(style.Palette.TextMuted), style.NoShrink(true), style.SingleLine(true),
					themed(func(t *ui.Theme) style.Attr { return style.FontSize(t.Rem(.8)) }))
			}
		})
	}).Label(fallback(options.ResultsLabel, m.Text("commands"))).Style(style.Width(style.Fill), style.Height(style.Fill), style.MinHeight(0),
		themed(func(t *ui.Theme) style.Attr { return style.Padding(0, t.Space(2), t.Space(3), t.Space(2)) }))
}
