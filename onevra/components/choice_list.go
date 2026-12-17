package components

import (
	"slices"
	"strings"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Choice is one row of a ChoiceList.
type Choice[T comparable] struct {
	// Value is what the row stands for, and what selected holds.
	Value T
	// Label is the row's text and its accessible name.
	Label string
	// Detail is muted text under the label. The filter matches it too.
	Detail string
	// Leading, if set, makes what shows between the mark and the label, such
	// as a color dot or an avatar.
	Leading func()
	// Disabled keeps the row from being chosen.
	Disabled bool
}

// ChoiceListOptions configures ChoiceList.
type ChoiceListOptions[T comparable] struct {
	// Single makes the rows radio-like: choosing one replaces the selection.
	// The default toggles each row in and out of it.
	Single bool
	// NoFilter leaves out the filter field.
	NoFilter bool
	// FilterPlaceholder is the filter field's placeholder and accessible
	// name; empty means the localized "Filter".
	FilterPlaceholder string
	// EmptyText is shown when no row matches; empty means the localized "No
	// matches".
	EmptyText string
	// AutoFocus focuses the filter field as the list shows, for a list in a
	// popover.
	AutoFocus bool
	// MaxHeight is the height past which the rows scroll; 0 means 240.
	MaxHeight float32
	// Label is the accessible name of the list.
	Label string
	// OnChange runs with the new selection after the user changes it.
	OnChange func([]T)
	// OnPick runs with the row the user chose, in either mode.
	OnPick func(T)
}

// ChoiceList creates a list of choices to pick from, with a filter field
// above it, meant for popovers (labels, assignees, filters) and usable inline.
// The rows toggle their value in selected, which keeps the order of choices;
// with Single they set it to that value alone. choices is read as the list
// builds and again as it changes, so it may follow signals. The filter keeps
// the rows whose label or detail contain the typed text, ignoring case. Up and
// Down move the highlight, Enter chooses the highlighted row, and the pointer
// moves it too.
func ChoiceList[T comparable](selected *ui.Signal[[]T], choices func() []Choice[T], opts ChoiceListOptions[T]) ui.Element {
	query := ui.NewSignal("")
	filtered := func() []Choice[T] {
		all := choices()
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		if q == "" {
			return all
		}
		var out []Choice[T]
		for _, c := range all {
			if strings.Contains(strings.ToLower(c.Label+"\n"+c.Detail), q) {
				out = append(out, c)
			}
		}
		return out
	}
	chosen := func(v T) bool { return slices.Contains(selected.Get(), v) }
	type cursor struct {
		value T
		set   bool
	}
	first := func(rows []Choice[T]) cursor {
		for _, c := range rows {
			if !c.Disabled {
				return cursor{c.Value, true}
			}
		}
		return cursor{}
	}
	hot := ui.NewSignal(ui.Untrack(func() cursor { return first(filtered()) }))
	// A row that filtering removed cannot stay highlighted.
	ui.Effect(func() {
		rows := filtered()
		if h := hot.Peek(); !h.set || !slices.ContainsFunc(rows, func(c Choice[T]) bool { return c.Value == h.value && !c.Disabled }) {
			hot.Set(first(rows))
		}
	})

	rowAt := map[T]ui.Element{}
	move := func(dir int) {
		rows := ui.Untrack(filtered)
		at := slices.IndexFunc(rows, func(c Choice[T]) bool { return hot.Peek().set && c.Value == hot.Peek().value })
		for i := at + dir; i >= 0 && i < len(rows); i += dir {
			if rows[i].Disabled {
				continue
			}
			hot.Set(cursor{rows[i].Value, true})
			if el, ok := rowAt[rows[i].Value]; ok {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
			return
		}
		if at < 0 && len(rows) > 0 {
			hot.Set(first(rows))
		}
	}
	pick := func(v T) {
		was := selected.Peek()
		var next []T
		if opts.Single {
			next = []T{v}
		} else {
			in := !slices.Contains(was, v)
			for _, c := range choices() {
				if c.Value == v && in || c.Value != v && slices.Contains(was, c.Value) {
					next = append(next, c.Value)
				}
			}
			// Values the choices no longer hold stay selected, after the others.
			for _, w := range was {
				if w != v && !slices.ContainsFunc(choices(), func(c Choice[T]) bool { return c.Value == w }) {
					next = append(next, w)
				}
			}
		}
		selected.Set(next)
		if opts.OnChange != nil {
			opts.OnChange(next)
		}
		if opts.OnPick != nil {
			opts.OnPick(v)
		}
	}
	activate := func() {
		if h := hot.Peek(); h.set {
			pick(h.value)
		}
	}

	root := ui.Column().Role(ui.RoleListBox).Style(s.Width(s.Fill), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(1.5)) }))
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	root.Children(func() {
		if !opts.NoFilter {
			placeholder := opts.FilterPlaceholder
			if placeholder == "" {
				placeholder = localized().Filter
			}
			box := TextBox(query, TextBoxOptions{LeadingIcon: lucide.Search()}).Placeholder(placeholder).Label(placeholder)
			box.Style(s.Width(s.Fill))
			if opts.AutoFocus {
				box.AutoFocus()
			}
			box.input.OnTextKey(func(k ui.TextKey) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyDown:
					move(1)
				case ui.KeyUp:
					move(-1)
				case ui.KeyEnter:
					activate()
				default:
					return false
				}
				return true
			})
		} else {
			root.Focusable().OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 {
					return false
				}
				switch k.Key {
				case ui.KeyDown:
					move(1)
				case ui.KeyUp:
					move(-1)
				case ui.KeyEnter, ui.KeySpace:
					activate()
				default:
					return false
				}
				return true
			})
		}
		maxHeight := opts.MaxHeight
		if maxHeight == 0 {
			maxHeight = 240
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(maxHeight)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				ui.For(filtered, func(c Choice[T]) T { return c.Value }, func(c Choice[T]) {
					v := c.Value
					row := ui.Row().Role(ui.RoleOption).KeepFocus().Label(c.Label).Disabled(c.Disabled)
					rowAt[v] = row
					ui.OnCleanup(func() { delete(rowAt, v) })
					row.Checked(func() bool { return chosen(v) }).AccessSelected(func() bool { return chosen(v) })
					row.Style(s.Width(s.Fill), s.Align(s.Center), s.Cursor(s.CursorPointer),
						themed(func(t *ui.Theme) s.Attr {
							face := s.Of()
							if h := hot.Get(); h.set && h.value == v && !c.Disabled {
								face = s.Background(s.Palette.Text.Alpha(.06))
							}
							return s.Of(s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius), face)
						}))
					dimmed(row)
					row.OnClick(func() { pick(v) })
					row.OnHover(func(in bool) {
						if in && !c.Disabled {
							hot.Set(cursor{v, true})
						}
					})
					row.Children(func() {
						mark := ui.Box().Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr {
							face := s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(t.Border.Mix(t.Text, 0.25)))
							if chosen(v) {
								face = s.Background(s.Palette.Accent)
							}
							r := t.Space(1)
							if opts.Single {
								r = t.Space(2)
							}
							return s.Of(s.Width(t.Space(4)), s.Height(t.Space(4)), s.Radius(r), face)
						}))
						mark.DrawOver(func(p *ui.Painter, r ui.Rect) {
							if !ui.Untrack(func() bool { return chosen(v) }) {
								return
							}
							t := p.Theme()
							if opts.Single {
								d := t.Space(2)
								p.Fill(ui.Rect{X: r.X + (r.W-d)/2, Y: r.Y + (r.H-d)/2, W: d, H: d}, s.Palette.AccentText, d/2)
								return
							}
							var path ui.Path
							path.MoveTo(r.X+r.W*0.22, r.Y+r.H*0.52).
								LineTo(r.X+r.W*0.42, r.Y+r.H*0.71).
								LineTo(r.X+r.W*0.78, r.Y+r.H*0.31)
							p.StrokePath(&path, t.Space(0.5), s.Palette.AccentText)
						})
						ui.Effect(func() { chosen(v); mark.Repaint() })
						if c.Leading != nil {
							c.Leading()
						}
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							Text(c.Label).Style(s.SingleLine(true))
							if c.Detail != "" {
								Text(c.Detail).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted), themed(func(t *ui.Theme) s.Attr { return s.FontSize(fontDIPs(12)) }))
							}
						})
					})
				})
				ui.Show(func() bool { return len(filtered()) == 0 }, func() {
					text := opts.EmptyText
					if text == "" {
						text = localized().NoMatches
					}
					Text(text).Style(s.TextColor(s.Palette.TextMuted), themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(2)) }))
				})
			})
		})
	})
	return root
}
