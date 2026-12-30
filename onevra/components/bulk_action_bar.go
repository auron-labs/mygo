package components

import (
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// BulkAction is a button of a BulkActionBar.
type BulkAction struct {
	Label string
	// Icon leads the label; nil shows the label alone.
	Icon *ui.SVG
	// Destructive shows the action in the theme's danger color.
	Destructive bool
	// Disabled turns the action off while it returns true.
	Disabled func() bool
	// Run applies the action to the selected items. It leaves the selection
	// as it is: clear it there when the action consumed it.
	Run func()
	// Menu makes the button open a menu of choices, such as the folders to
	// move the items to, in place of Run.
	Menu func(m *Menu)
}

// BulkActionBarOptions configures a BulkActionBar.
type BulkActionBarOptions struct {
	Actions []BulkAction
	// OnClear empties the selection, which hides the bar. The close button
	// runs it, as does Escape while the focus is in the bar.
	OnClear func()
	// OnSelectAll selects every item. Nil shows no such button.
	OnSelectAll func()
	// Total is how many items there are: the button for OnSelectAll shows
	// while fewer are selected. Nil always shows it.
	Total func() int
	// Label names the bar for assistive technology; empty uses the catalog's
	// "Selection actions".
	Label string
	// Floating lays the bar over the bottom center of its parent, which must
	// be positioned (s.Position(s.Relative)), rather than in its flow. Leave
	// room under the last row, so that it can scroll clear of the bar.
	Floating bool
}

// BulkActionBar shows what can be done with the selected items of a list,
// table or grid while count, the number selected, is above zero. Give it the
// size of the collection's selection:
//
//	components.BulkActionBar(selection.Len, components.BulkActionBarOptions{
//		OnClear: func() { selection.Clear() },
//		Actions: []components.BulkAction{
//			{Label: "Archive", Icon: lucide.Archive(), Run: archive},
//			{Label: "Delete", Icon: lucide.Trash(), Destructive: true, Run: remove},
//		},
//	})
//
// It is one stop of Tab, the arrow keys move among its buttons, and actions
// that do not fit go into an overflow menu.
func BulkActionBar[C CountValue](count C, options BulkActionBarOptions) ui.Element {
	selected := countOf(count)
	root := ui.Row().Style(s.Justify(s.Center), s.MinWidth(0))
	if options.Floating {
		root.Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.MarginX(s.AutoMargin), s.Width(s.Fit),
			themed(func(t *ui.Theme) s.Attr { return s.Of(s.Bottom(t.Space(4)), s.MaxWidth(s.Percent(100))) }))
	}
	root.Children(func() {
		ui.Show(func() bool { return selected() > 0 }, func() { bulkActionBar(selected, options) })
	})
	return root
}

func bulkActionBar(selected func() int, options BulkActionBarOptions) {
	words := func(key string) string { return localized().messages.Text(key) }
	// The last count stays while the bar leaves.
	last := 0
	countText := func() string {
		if n := selected(); n > 0 {
			last = n
		}
		return localized().messages.Count("selectedCount", last)
	}
	bar := ui.Toolbar(func() {
		ui.Text(countText).Role(ui.RoleStatus).Style(
			s.FontWeight(s.Medium), s.SingleLine(true), s.NoShrink(true),
			themed(func(t *ui.Theme) s.Attr { return s.Margin(0, t.Space(2)) }))
		if options.OnSelectAll != nil {
			ui.Show(func() bool { return options.Total == nil || selected() < options.Total() }, func() {
				bulkButton(func() string { return words("selectAll") }, nil).OnClick(options.OnSelectAll)
			})
		}
		if len(options.Actions) > 0 {
			ui.Box().Style(s.Width(1), s.NoShrink(true), s.Background(s.Palette.Border),
				themed(func(t *ui.Theme) s.Attr { return s.Of(s.Height(t.Rem(1)), s.Margin(0, t.Space(1))) }))
		}
		for _, action := range options.Actions {
			b := bulkButton(func() string { return action.Label }, action.Icon)
			if action.Destructive {
				b.Style(s.TextColor(s.Palette.Danger))
			}
			if action.Disabled != nil {
				b.Disabled(action.Disabled)
			}
			if action.Menu != nil {
				MenuButton(b, action.Menu)
			} else if action.Run != nil {
				b.OnClick(action.Run)
			}
		}
		if options.OnClear != nil {
			IconButton(lucide.X(), ui.Untrack(func() string { return words("clearSelection") }), IconButtonPlain).
				OnClick(options.OnClear)
		}
	})
	bar.Label(func() string {
		if options.Label != "" {
			return options.Label
		}
		return words("selectionActions")
	})
	if options.OnClear != nil {
		bar.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEscape || k.Mods != 0 {
				return false
			}
			options.OnClear()
			return true
		})
	}
	bar.Style(
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Padding(t.Space(1)), s.Gap(t.Space(1)), s.Radius(t.Radius*1.5),
				s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(4), Color: s.RGBA(0, 0, 0, .14)}))
		}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Y(10)), s.Exit(s.Opacity(0), s.Y(10)),
	).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)})
}

// bulkButton is a compact button of the bar.
func bulkButton(label func() string, icon *ui.SVG) ui.Element {
	b := styleButton(ui.ButtonBase(), ButtonGhost).Label(label).Style(themed(func(t *ui.Theme) s.Attr {
		return s.Of(s.Gap(t.Space(1.5)), s.Padding(t.Space(1), t.Space(2)))
	}))
	b.Children(func() {
		if icon != nil {
			Icon(icon).Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1)), s.Height(t.Rem(1))) }))
		}
		ui.Text(label).Style(s.SingleLine(true)).Unselectable()
	})
	return dimmed(b)
}
