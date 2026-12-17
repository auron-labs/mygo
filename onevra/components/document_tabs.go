package components

import (
	"slices"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// DocumentTab describes one tab of DocumentTabs.
type DocumentTab[K comparable] struct {
	// Key identifies the tab; it must be unique among the tabs.
	Key K
	// Label is the tab's title, ellipsized when it is long.
	Label string
	// Detail is shown dimmed after the label, to tell tabs with the same
	// label apart, such as the folder of a file.
	Detail string
	// Icon, if set, is shown before the label.
	Icon *ui.SVG
	// Tooltip, if set, shows when the pointer rests on the tab.
	Tooltip string
	// Dirty marks unsaved changes: the close button shows a dot until the
	// pointer is over the tab.
	Dirty bool
	// Pinned tabs show a pin in place of the close button, and bulk closes
	// skip them.
	Pinned bool
	// Preview shows the label in italics, for a tab that the next one opened
	// replaces.
	Preview bool
}

// DocumentTabsOptions configures DocumentTabs. Every callback is optional:
// without OnClose the tabs cannot be closed, and so on.
type DocumentTabsOptions[K comparable] struct {
	// OnClose removes the tab of key from the tabs. It runs from the
	// close button, the middle button, Delete on a focused tab and the
	// context menu's bulk closes, which call it once per tab, in order.
	// Pinned tabs are never passed to it. It runs from an event, never
	// while the tabs are built, so removing the tab there is safe; to ask
	// first, return without removing it. When the tab chosen is closed, the
	// tab after it is chosen, or the one before it for the last.
	OnClose func(key K)
	// OnReorder, if set, lets the user drag the tabs, and gets the keys in
	// the order the user dropped them in.
	OnReorder func(order []K)
	// OnPin, if set, adds Pin and Unpin to the context menu.
	OnPin func(key K, pinned bool)
	// OnNew, if set, adds a button after the tabs to open a new one.
	OnNew func()
	// Menu, if set, adds the items it makes to the context menu of the tab
	// of key, after the built-in ones.
	Menu func(key K, m *Menu)
	// MaxTabWidth is the widest a tab grows before its label is ellipsized,
	// in DIPs. It defaults to 200.
	MaxTabWidth float32
	// NewTabLabel names the button OnNew adds; empty means the localized
	// "New tab".
	NewTabLabel string
}

// DocumentTabs creates an editor or browser style strip of tabs for a
// changing set of documents, which tabs lists and selected names by key. A
// click chooses a tab, as do the arrows, Home and End while one has the
// focus; the middle button closes it, and the context menu offers closing
// the others or those to its right. The strip scrolls sideways when the tabs
// do not fit, keeping the chosen tab in view. The tab chosen shows on a
// raised face, and its close button, like that of a tab under the pointer,
// is visible.
//
// tabs is read in the view, so signals it reads rebuild the tabs that
// changed. Show the page of the chosen tab beside the strip.
func DocumentTabs[K comparable](selected *ui.Signal[K], tabs func() []DocumentTab[K], options DocumentTabsOptions[K]) ui.Element {
	if selected == nil || tabs == nil {
		panic("components.DocumentTabs: nil selection or tabs")
	}
	maxWidth := options.MaxTabWidth
	if maxWidth <= 0 {
		maxWidth = 200
	}
	// ui's tabs are numbered by place; the caller's are keyed.
	indexOf := func(list []DocumentTab[K], key K) int {
		return slices.IndexFunc(list, func(t DocumentTab[K]) bool { return t.Key == key })
	}
	index := ui.NewSignal(ui.Untrack(func() int { return indexOf(tabs(), selected.Get()) }))
	ui.Effect(func() { index.Set(indexOf(tabs(), selected.Get())) })

	// closeKeys closes the tabs of keys, none pinned, as OnClose says.
	closeKeys := func(keys ...K) {
		if options.OnClose == nil {
			return
		}
		list := tabs()
		// The tab to choose if the chosen one goes: the nearest after it,
		// else before it, that stays.
		var fallback K
		if at := indexOf(list, selected.Peek()); at >= 0 {
			stays := func(t DocumentTab[K]) bool { return !slices.Contains(keys, t.Key) || t.Pinned }
			if i := slices.IndexFunc(list[at+1:], stays); i >= 0 {
				fallback = list[at+1+i].Key
			} else if i := slices.IndexFunc(list[:at], stays); i >= 0 {
				fallback = list[i].Key
			}
		}
		for _, key := range keys {
			if at := indexOf(list, key); at >= 0 && !list[at].Pinned {
				options.OnClose(key)
			}
		}
		// ui numbers tabs as it closes one; settle on the keys.
		ui.AfterFrame(func() {
			list := tabs()
			if indexOf(list, selected.Peek()) < 0 && indexOf(list, fallback) >= 0 {
				selected.Set(fallback)
			}
			index.Set(indexOf(list, selected.Peek()))
		})
	}

	type holder struct{ el ui.Element }
	made := map[K]*holder{}
	ui.Watch(selected.Get, func(key, _ K) {
		if h := made[key]; h != nil {
			h.el.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})

	var parts *ui.TabsParts
	row := func(t DocumentTab[K]) {
		tab := parts.Tab().Label(t.Label).Group()
		tab.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Cursor(s.CursorDefault))
		tab.Style(s.NoShrink(true), s.MinWidth(0), s.MaxWidth(maxWidth), s.Gap(6), s.Padding(4, 4, 4, 10),
			s.TextColor(s.Palette.Text.Alpha(0.6)),
			s.Hover(s.Background(s.Palette.Text.Alpha(0.06))),
			s.Checked(s.TextColor(s.Palette.Text)),
			themed(func(th *ui.Theme) s.Attr {
				face, _, _, _ := toolbarFace(th)
				return s.Of(s.Radius(th.Radius), s.MinHeight(TouchMin()), s.Checked(s.Background(face)))
			}))
		if t.Tooltip != "" {
			Tooltip(tab, t.Tooltip)
		}
		h := &holder{tab}
		made[t.Key] = h
		ui.OnCleanup(func() {
			if made[t.Key] == h {
				delete(made, t.Key)
			}
		})
		if ui.Untrack(selected.Get) == t.Key {
			tab.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
		tab.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease && ev.Button == 2 {
				closeKeys(t.Key)
			}
		})
		ContextMenu(tab, func(m *Menu) {
			list := tabs()
			at := indexOf(list, t.Key)
			if at < 0 {
				return
			}
			words := localized()
			if options.OnClose != nil {
				m.Item(words.messages.Label("closeTab", t.Label)).Disabled(t.Pinned).OnClick(func() { closeKeys(t.Key) })
				others := func(keep func(i int) bool) []K {
					var keys []K
					for i, o := range list {
						if !keep(i) && !o.Pinned {
							keys = append(keys, o.Key)
						}
					}
					return keys
				}
				// What is chosen among the tabs closed goes to the tab the menu is for.
				closeAll := func(keys []K) {
					if slices.Contains(keys, selected.Peek()) {
						selected.Set(t.Key)
					}
					closeKeys(keys...)
				}
				m.Item(words.CloseOtherTabs).OnClick(func() { closeAll(others(func(i int) bool { return i == at })) })
				m.Item(words.CloseTabsToRight).Disabled(at == len(list)-1).OnClick(func() { closeAll(others(func(i int) bool { return i <= at })) })
			}
			if options.OnPin != nil {
				m.Separator()
				if t.Pinned {
					m.Item(words.UnpinTab).OnClick(func() { options.OnPin(t.Key, false) })
				} else {
					m.Item(words.PinTab).OnClick(func() { options.OnPin(t.Key, true) })
				}
			}
			if options.Menu != nil {
				m.Separator()
				options.Menu(t.Key, m)
			}
		})
		tab.Children(func() {
			if t.Icon != nil {
				Icon(t.Icon).Style(s.NoShrink(true), themed(func(th *ui.Theme) s.Attr { return s.Of(s.Width(th.Rem(1)), s.Height(th.Rem(1))) }))
			}
			Text(t.Label).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Italic(t.Preview))
			if t.Detail != "" {
				Text(t.Detail).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.TextColor(s.Palette.TextMuted.Alpha(0.7)))
			}
			documentTabSlot(parts, t, options.OnClose != nil, func() bool { return selected.Get() == t.Key })
		})
	}

	root := ui.Box().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.MinWidth(0))
	root.Children(func() {
		ScrollView(ScrollViewOptions{Axes: ScrollHorizontal}).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			parts = ui.TabsBase(index)
			parts.List.Style(s.Gap(2), s.Padding(2))
			parts.List.Children(func() {
				ui.For(tabs, func(t DocumentTab[K]) K { return t.Key }, row)
			})
			parts.List.OnChange(func() {
				list := tabs()
				if i := index.Peek(); i >= 0 && i < len(list) {
					selected.Set(list[i].Key)
				}
			})
			if options.OnClose != nil {
				parts.OnClose(func(i int) {
					if list := tabs(); i >= 0 && i < len(list) {
						closeKeys(list[i].Key)
					}
				})
			}
			if options.OnReorder != nil {
				parts.Reorder(func(from, to int) {
					list := tabs()
					keys := make([]K, len(list))
					for i, t := range list {
						keys[i] = t.Key
					}
					options.OnReorder(ui.MoveItems(keys, []int{from}, to))
				})
			}
		})
		if options.OnNew != nil {
			label := options.NewTabLabel
			if label == "" {
				label = localized().NewTab
			}
			IconButton(lucide.Plus(), label, IconButtonPlain).OnClick(options.OnNew)
		}
	})
	return root
}

// documentTabSlot builds the square at the end of a tab, there for every
// tab that has something in it so that tabs keep their width as it changes:
// the close button, which shows on the chosen tab and while the pointer is
// over the tab, and, for a tab with unsaved changes, a dot in its place
// until then; or, for a pinned tab, its pin.
func documentTabSlot[K comparable](parts *ui.TabsParts, t DocumentTab[K], closable bool, active func() bool) {
	closable = closable && !t.Pinned
	if !closable && !t.Pinned && !t.Dirty {
		return
	}
	side := func(th *ui.Theme) float32 { return max(th.Rem(1.25), TouchMin()) }
	var slot ui.Element
	if closable {
		slot = parts.CloseButton()
		slot.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.1))))
	} else {
		slot = ui.Box()
	}
	slot.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorDefault))
	slot.Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted), themed(func(th *ui.Theme) s.Attr {
		return s.Of(s.Width(side(th)), s.Height(side(th)), s.Radius(th.Radius))
	}))
	glyph := themed(func(th *ui.Theme) s.Attr { return s.Of(s.Width(th.Rem(.8125)), s.Height(th.Rem(.8125))) })
	slot.Children(func() {
		if t.Dirty {
			dot := ui.Box().Style(s.Background(s.Palette.Text.Alpha(0.7)), s.Opacity(1), themed(func(th *ui.Theme) s.Attr {
				d, off := th.Rem(.5), (side(th)-th.Rem(.5))/2
				return s.Of(s.Width(d), s.Height(d), s.Radius(d/2), s.Position(s.Absolute), s.Top(off), s.Left(off))
			}))
			if closable {
				dot.Style(s.GroupHover(s.Opacity(0)))
			}
		}
		switch {
		case closable:
			// A dirty tab shows its dot until the pointer is over the tab.
			Icon(lucide.X()).Style(glyph, s.Dynamic(func() s.Attr {
				shown := float32(0)
				if active() && !t.Dirty {
					shown = 1
				}
				return s.Of(s.Opacity(shown), s.GroupHover(s.Opacity(1)))
			}))
		case t.Pinned && !t.Dirty:
			Icon(lucide.Pin()).Style(glyph)
		}
	})
}
