package components

import (
	"strings"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SettingsState is application-owned presentation state, independent of setting values.
// An empty or unknown Category selects the first category. Searching preserves Category.
// A nil signal is made by Settings, so the zero value is usable.
type SettingsState struct {
	Category *ui.Signal[string]
	Query    *ui.Signal[string]
}

// SettingsCategory describes a navigation destination. IDs must be nonempty and
// unique among siblings; keep them stable across localization and rebuilds.
// Image, such as a project logo, replaces Icon in the navigation when set.
type SettingsCategory struct {
	ID, Title, Section, Description string
	Icon                            *ui.SVG
	Image                           ui.ImageSource
	// Leading replaces Image and Icon with application-built, non-interactive
	// sidebar content. It follows SidebarItemWithLeading's builder contract
	// and is not built in the narrow category selector or during metadata search.
	Leading func(size float32)
	// Placeholder, when set, shows application-built, non-interactive
	// content, such as an empty section's note, in the sidebar in place of
	// the category's navigation item, keeping its Section's heading and
	// actions. Such a category has no page and is never selected, searched
	// or offered by the narrow category selector. It follows Build's rules.
	Placeholder func()
	Groups      []SettingsGroup
}

// SettingsGroup groups related items. Title may be empty for an unheaded group.
// Actions optionally builds trailing controls on the group's header row, such
// as a refresh button; like Build, it runs on the UI thread only when the
// header is visible and must not start background work during rendering.
// Actions are not searched.
type SettingsGroup struct {
	ID, Title string
	Items     []SettingsItem
	Actions   func()
}

// SettingsItem describes a searchable row. Build runs synchronously on the UI
// thread only when visible. Applications own values, accessible control labels,
// persistence and effects; Build must not start background work during rendering.
// IDs must be nonempty and unique within the group.
//
// DescriptionContent optionally replaces Description's text with inline text
// elements, such as Text and a ButtonLink, built into the description's
// paragraph and styled like it. Only text elements belong in it; like Build,
// it runs only when visible. Description is still what search matches, so
// give it the same words.
type SettingsItem struct {
	ID, Title, Description string
	Keywords               []string
	Build                  func()
	DescriptionContent     func()
	// Leading builds content before the title and description, such as an
	// icon, avatar or status indicator.
	Leading func()
	// Stacked places Build below the text across the row's width, for wide
	// controls such as text boxes, sliders and option lists. Narrow layouts
	// always stack.
	Stacked bool
	// Content replaces the whole row with application-built content spanning
	// its width, such as a profile card, preview, banner or list; Leading,
	// Build and the displayed title and description are not used. Title,
	// Description and Keywords remain the row's search metadata. Like Build,
	// it runs only when visible.
	Content func()
}

// SettingsOptions controls presentation without imposing a window or dialog.
// Empty text fields use Onevra's catalog in the window's language. Narrow is supplied by the host from
// its allocated width (not the window width); it replaces the sidebar with a
// category selector and stacks each row's control below its text.
type SettingsOptions struct {
	Narrow                                                                        bool
	Title, SearchLabel, SearchPlaceholder, CategoryLabel, ResultsTitle, EmptyText string
	// HeaderActions builds optional trailing actions beside the close button.
	HeaderActions func()
	// SectionActions builds optional trailing controls on a section's
	// sidebar heading, such as an add button, for each nonempty Section; it
	// may build nothing for a section. The narrow category selector shows the
	// selected category's section actions beside it, so there a section of
	// only Placeholder categories has none. It follows Build's rules.
	// A section shows only while a category belongs to it.
	SectionActions func(section string)
	// Close, when set, shows a trailing close button that calls it, for hosts
	// that present Settings in a dialog or window. CloseLabel overrides its
	// accessible name; empty uses Onevra's catalog. Nil omits the button.
	Close      func()
	CloseLabel string
	// HideSearch removes the search field; Query is then ignored.
	HideSearch bool
	// HideSidebar removes category navigation, both the sidebar and the narrow
	// category selector, and shows every category on one page, each under its
	// title when there are several. To navigate from application UI instead,
	// pass only the selected category.
	HideSidebar bool
}

// SettingsResult identifies an item by slice indices in the supplied catalog.
// Results are valid only for that catalog snapshot and preserve declaration order.
type SettingsResult struct{ Category, Group, Item int }

// SearchSettings searches every category using case-insensitive, whitespace-
// separated terms. Every term must occur in the combined category, group, title,
// description or keywords. An empty query returns all items. No builders run.
func SearchSettings(categories []SettingsCategory, query string) []SettingsResult {
	terms := strings.Fields(strings.ToLower(query))
	var results []SettingsResult
	for ci, category := range categories {
		if category.Placeholder != nil {
			continue
		}
		for gi, group := range category.Groups {
			for ii, item := range group.Items {
				haystack := strings.ToLower(strings.Join([]string{category.Title, category.Section, category.Description, group.Title, item.Title, item.Description, strings.Join(item.Keywords, " ")}, " "))
				match := true
				for _, term := range terms {
					if !strings.Contains(haystack, term) {
						match = false
						break
					}
				}
				if match {
					results = append(results, SettingsResult{ci, gi, ii})
				}
			}
		}
	}
	return results
}

// settingsCategories is what Settings takes as its catalog: a slice, or a
// function, signal or memo giving one, which Settings follows.
type settingsCategories interface {
	[]SettingsCategory | func() []SettingsCategory | *ui.Signal[[]SettingsCategory] | *ui.Memo[[]SettingsCategory]
}

func settingsCategoriesOf[V settingsCategories](categories V) func() []SettingsCategory {
	switch x := any(categories).(type) {
	case func() []SettingsCategory:
		return x
	case *ui.Signal[[]SettingsCategory]:
		return x.Get
	case *ui.Memo[[]SettingsCategory]:
		return x.Get
	}
	list := any(categories).([]SettingsCategory)
	return func() []SettingsCategory { return list }
}

// settingsSpace styles an element with lengths in the theme's spacing units.
func settingsSpace(attrs func(space func(float32) float32) s.Attr) s.Attr {
	return themed(func(t *ui.Theme) s.Attr { return attrs(t.Space) })
}

// Settings builds a bounded, scrollable settings surface using application-owned
// state and definitions. Place it in a parent with a finite height. It fills its
// parent, and can be embedded in Dialog, Shell content, or a standalone window.
// The host supplies the background or material; navigation adds a subtle tint.
// Use a keyed parent to distinguish multiple instances. state must not be nil.
// Navigation clears Query; clearing Query alone restores the selected category.
// Give it a signal or a function as its categories to change them; options
// are fixed.
func Settings[V settingsCategories](state *SettingsState, categories V, opts SettingsOptions) ui.Element {
	words := localized()
	if state == nil {
		panic("components.Settings: nil state")
	}
	if state.Category == nil {
		state.Category = ui.NewSignal("")
	}
	if state.Query == nil {
		state.Query = ui.NewSignal("")
	}
	list := settingsCategoriesOf(categories)
	if opts.Title == "" {
		opts.Title = words.Settings
	}
	if opts.SearchLabel == "" {
		opts.SearchLabel = words.SearchSettings
	}
	if opts.SearchPlaceholder == "" {
		opts.SearchPlaceholder = words.SearchSettingsPlaceholder
	}
	if opts.CategoryLabel == "" {
		opts.CategoryLabel = words.SettingsCategory
	}
	if opts.ResultsTitle == "" {
		opts.ResultsTitle = words.SearchResults
	}
	if opts.EmptyText == "" {
		opts.EmptyText = words.NoSettings
	}
	if opts.CloseLabel == "" {
		opts.CloseLabel = words.CloseSettings
	}
	// selected is the category shown: the one named by state, else the first
	// with a page.
	selected := func() int {
		first := -1
		for i, category := range list() {
			if category.Placeholder != nil {
				continue
			}
			if category.ID == state.Category.Get() {
				return i
			}
			if first < 0 {
				first = i
			}
		}
		return first
	}
	current := func() SettingsCategory {
		if i := selected(); i >= 0 {
			return list()[i]
		}
		return SettingsCategory{}
	}
	ui.Watch(func() string { return current().ID }, func(id, _ string) {
		if id != "" && id != state.Category.Peek() {
			state.Category.Set(id)
		}
	})
	search := func() {
		TextBox(state.Query, TextBoxOptions{LeadingIcon: lucide.Search()}).Label(opts.SearchLabel).Placeholder(opts.SearchPlaceholder).Style(s.Width(s.Fill), s.MinWidth(0))
	}
	query := func() string {
		if opts.HideSearch {
			return ""
		}
		return state.Query.Get()
	}
	searching := func() bool { return strings.TrimSpace(query()) != "" }
	heading := func(title func() string, actions bool) {
		ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), settingsSpace(func(sp func(float32) float32) s.Attr {
			return s.Of(s.MinHeight(sp(14)), s.Padding(sp(3), sp(4)), s.Gap(sp(2)))
		})).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			ui.Spacer()
			if actions {
				if opts.HeaderActions != nil {
					opts.HeaderActions()
				}
				if opts.Close != nil {
					IconButton(lucide.X(), opts.CloseLabel, IconButtonPlain).OnClick(opts.Close)
				}
			}
		})
	}
	selectorVisible := func() bool { return opts.Narrow && !opts.HideSidebar && selected() >= 0 }
	inlineSearch := (opts.Narrow || opts.HideSidebar) && !opts.HideSearch
	return ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
		if !opts.Narrow && !opts.HideSidebar {
			ui.Column().Style(s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Text.Alpha(.035)),
				settingsSpace(func(sp func(float32) float32) s.Attr { return s.Width(sp(54)) })).Children(func() {
				heading(func() string { return opts.Title }, false)
				if !opts.HideSearch {
					ui.Column().Style(s.Width(s.Fill), settingsSpace(func(sp func(float32) float32) s.Attr {
						return s.Padding(0, sp(3), sp(4), sp(3))
					})).Children(search)
				}
				ScrollView(ScrollViewOptions{}).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					Sidebar().Children(func() { ui.Dynamic(func() { settingsSidebar(state, list(), selected, opts) }) })
				})
			})
			ui.Box().Style(s.Width(1), s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Border))
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
			heading(func() string {
				switch {
				case searching():
					return opts.ResultsTitle
				case !opts.Narrow && !opts.HideSidebar && selected() >= 0:
					return current().Title
				}
				return opts.Title
			}, true)
			ui.Show(func() bool { return inlineSearch || selectorVisible() }, func() {
				ui.Column().Style(s.Width(s.Fill), settingsSpace(func(sp func(float32) float32) s.Attr {
					return s.Of(s.Padding(0, sp(3), sp(3), sp(3)), s.Gap(sp(2)))
				})).Children(func() {
					ui.Show(selectorVisible, func() { settingsSelector(state, list, current, opts) })
					if inlineSearch {
						search()
					}
				})
			})
			ScrollView(ScrollViewOptions{}).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					all := searching() || opts.HideSidebar
					settingsResults(state, list(), selected(), query(), all, opts)
				})
			})
		})
	})
}

// settingsSidebar builds the category navigation, grouped by section.
func settingsSidebar(state *SettingsState, categories []SettingsCategory, selected func() int, opts SettingsOptions) {
	for start := 0; start < len(categories); {
		section := categories[start].Section
		end := start + 1
		for end < len(categories) && categories[end].Section == section {
			end++
		}
		items := func() {
			for i := start; i < end; i++ {
				category := categories[i]
				if category.Placeholder != nil {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), settingsSpace(func(sp func(float32) float32) s.Attr {
						return s.Padding(sp(1), sp(2))
					})).Children(func() { category.Placeholder() })
					continue
				}
				isSelected := func() bool { return selected() == i }
				var item ui.Element
				switch {
				case category.Leading != nil:
					item = SidebarItemWithLeading(category.Title, isSelected, category.Leading)
				case category.Image != nil:
					item = SidebarImageItem(category.Title, category.Image, isSelected)
				default:
					item = SidebarItem(category.Title, category.Icon, isSelected)
				}
				item.Key(category.ID).OnClick(func() {
					state.Category.Set(category.ID)
					state.Query.Set("")
				})
			}
		}
		if section != "" {
			var actions func()
			if opts.SectionActions != nil {
				actions = func() { opts.SectionActions(section) }
			}
			SidebarSectionWithActions(section, actions, items)
		} else {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), settingsSpace(func(sp func(float32) float32) s.Attr {
				return s.Gap(sp(1))
			})).Children(items)
		}
		start = end
	}
}

// settingsSelector builds the narrow layout's category selector, with the
// selected category's section actions beside it.
func settingsSelector(state *SettingsState, list func() []SettingsCategory, current func() SettingsCategory, opts SettingsOptions) {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), settingsSpace(func(sp func(float32) float32) s.Attr {
		return s.Gap(sp(2))
	})).Children(func() {
		sel := Select(state.Category)
		sel.Trigger.Label(opts.CategoryLabel).Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() {
			ui.Text(func() string { return current().Title }).Style(s.SingleLine(true))
		})
		sel.Popup(func(panel ui.Element) {
			for _, category := range list() {
				if category.Placeholder != nil {
					continue
				}
				sel.Item(category.ID).Label(category.Title).Children(func() { ui.Text(category.Title) })
			}
		})
		sel.Trigger.OnChange(func() { state.Query.Set("") })
		if opts.SectionActions != nil {
			ui.DynamicOn(func() string { return current().Section }, func(section string) {
				if section != "" {
					opts.SectionActions(section)
				}
			})
		}
	})
}

// settingsResults builds the rows of the selected category, or of every
// category that matches query when all is set.
func settingsResults(state *SettingsState, categories []SettingsCategory, selected int, query string, all bool, opts SettingsOptions) {
	searching := strings.TrimSpace(query) != ""
	results := SearchSettings(categories, query)
	ui.Column().Key(state.Category.Peek()).Style(s.Width(s.Fill), s.MinWidth(0), settingsSpace(func(sp func(float32) float32) s.Attr {
		return s.Of(s.Padding(sp(5)), s.Gap(sp(5)))
	})).Children(func() {
		count, lastCategory, lastGroup := 0, -1, -1
		for _, result := range results {
			if !all && result.Category != selected {
				continue
			}
			category := categories[result.Category]
			group := category.Groups[result.Group]
			item := group.Items[result.Item]
			if lastCategory != result.Category {
				if searching || (all && len(categories) > 1) {
					Text(category.Title).Style(s.FontWeight(s.Bold))
				}
				if category.Description != "" {
					Text(category.Description).Style(s.TextColor(s.Palette.TextMuted), s.Wrap(true))
				}
			}
			if (lastCategory != result.Category || lastGroup != result.Group) && (group.Title != "" || group.Actions != nil) {
				ui.Column().Style(s.Width(s.Fill), settingsSpace(func(sp func(float32) float32) s.Attr { return s.Gap(sp(3)) })).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), settingsSpace(func(sp func(float32) float32) s.Attr {
						return s.Gap(sp(3))
					})).Children(func() {
						Text(group.Title).Style(s.Grow(1), s.MinWidth(0), s.Wrap(true))
						if group.Actions != nil {
							group.Actions()
						}
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
				})
			}
			lastCategory, lastGroup = result.Category, result.Group
			count++
			key := struct{ Category, Group, Item string }{category.ID, group.ID, item.ID}
			if item.Content != nil {
				ui.Column().Key(key).Style(s.Width(s.Fill), s.MinWidth(0)).Children(item.Content)
				continue
			}
			settingsRow(item, opts.Narrow || item.Stacked).Key(key)
		}
		if count == 0 {
			Text(opts.EmptyText).Style(s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		}
	})
}

// settingsRow builds an item's row: its leading content, title and
// description, and its control beside the text, or below it when stacked.
func settingsRow(item SettingsItem, stacked bool) ui.Element {
	var row ui.Element
	if stacked {
		row = ui.Column()
	} else {
		row = ui.Row()
	}
	row.Style(s.Width(s.Fill), s.MinWidth(0), settingsSpace(func(sp func(float32) float32) s.Attr { return s.Gap(sp(3)) })).Children(func() {
		text := func() {
			ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinWidth(0), settingsSpace(func(sp func(float32) float32) s.Attr {
				return s.Gap(sp(1))
			})).Children(func() {
				if item.Title != "" {
					Text(item.Title).Style(s.Wrap(true))
				}
				muted := themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.875)) })
				switch {
				case item.DescriptionContent != nil:
					ui.RichText(item.DescriptionContent).Style(s.Width(s.Fill), s.TextColor(s.Palette.TextMuted), muted, s.Wrap(true))
				case item.Description != "":
					Text(item.Description).Style(s.TextColor(s.Palette.TextMuted), muted, s.Wrap(true))
				}
			})
		}
		if item.Leading != nil {
			ui.Row().Style(s.Width(s.Fill), s.Shrink(1), s.MinWidth(0), s.Align(s.Center), settingsSpace(func(sp func(float32) float32) s.Attr {
				return s.Gap(sp(3))
			})).Children(func() {
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(item.Leading)
				text()
			})
		} else {
			text()
		}
		if item.Build != nil {
			item.Build()
		}
	})
	return row
}
