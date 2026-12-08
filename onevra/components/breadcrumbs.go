package components

import (
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// BreadcrumbsControl keeps its OnChange handler apart from Element styling.
type BreadcrumbsControl struct {
	ui.Element
	changed func()
}

// OnChange runs fn when an ancestor is activated, even if chosen already held
// its index.
func (b *BreadcrumbsControl) OnChange(fn func()) *BreadcrumbsControl {
	b.changed = fn
	return b
}

// BreadcrumbItems is what Breadcrumbs takes as its path: a slice, or a
// function, signal or memo giving one.
type BreadcrumbItems interface {
	[]string | func() []string | *ui.Signal[[]string] | *ui.Memo[[]string]
}

func breadcrumbItems[V BreadcrumbItems](items V) func() []string {
	switch x := any(items).(type) {
	case []string:
		return func() []string { return x }
	case func() []string:
		return x
	case *ui.Signal[[]string]:
		return x.Get
	default:
		return any(items).(*ui.Memo[[]string]).Get
	}
}

// Breadcrumbs displays a path with interactive ancestors and a non-interactive
// final item. Activation writes the ancestor index to chosen; applications own
// navigation and the path itself. A nil chosen signal is invalid.
// Keep the control to call OnChange after applying Element layout methods.
//
// The path fills its parent's width. When it does not fit, the ancestors after
// the first collapse, nearest last, into an ellipsis button whose menu lists
// them in order; the first and final items stay and truncate if still too wide.
func Breadcrumbs[V BreadcrumbItems](items V, chosen *ui.Signal[int]) *BreadcrumbsControl {
	if chosen == nil {
		panic("components.Breadcrumbs: nil chosen")
	}
	path := breadcrumbItems(items)
	b := &BreadcrumbsControl{Element: ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(2)).Role(ui.RoleGroup)}
	width := b.Element.Size()
	// The width is the last frame's layout, which the first frame lacks: a
	// path that could collapse stays invisible until it is laid out, and is
	// built again then.
	b.Element.Style(s.Opacity(func() float32 {
		if width.Get().Width == 0 && len(path()) > 2 {
			return 0
		}
		return 1
	}))
	// Only a change of width builds the path again, not one of height.
	fits := ui.NewMemo(func() float32 { return width.Get().Width })
	activate := func(i int) {
		chosen.Set(i)
		if b.changed != nil {
			b.changed()
		}
	}
	separator := func() {
		Icon(lucide.ChevronRight).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(3)), s.Height(t.Space(3))) }),
			s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Role(ui.RoleNone)
	}
	b.Element.Children(func() {
		ui.Dynamic(func() {
			list := path()
			hidden := 0
			if w := fits.Get(); len(list) > 2 && w > 0 {
				hidden = breadcrumbsHidden(list, w)
			}
			for i, item := range list {
				if hidden > 0 && i > 0 && i <= hidden {
					if i == 1 {
						separator()
						breadcrumbsMore(list[1:hidden+1], func(j int) { activate(1 + j) })
					}
					continue
				}
				if i > 0 {
					separator()
				}
				if i == len(list)-1 {
					// Match the links' padding and border so the path keeps its
					// height and text position as items become current.
					Text(item).Style(s.SingleLine(true), s.MinWidth(0), s.FontWeight(s.Medium), crumbPadding(1))
					continue
				}
				ui.Box().Key(i).Style(s.MinWidth(0)).Children(func() {
					link := Button(item, ButtonGhost).Role(ui.RoleLink).Style(s.MinWidth(0), s.TextColor(s.Palette.TextMuted), crumbPadding(0))
					link.OnClick(func() { activate(i) })
				})
			}
		})
	})
	return b
}

// crumbPadding is the padding of an item: a link's padding, or that plus its
// border for the final item, so both lay out alike.
func crumbPadding(border float32) s.Attr {
	return themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(.5)+border, t.Space(1.5)+border) })
}

// breadcrumbsMore is the ellipsis menu button standing in for the collapsed
// ancestors, reporting the chosen one's index among them.
func breadcrumbsMore(items []string, choose func(int)) {
	ui.Box().Key(breadcrumbsMoreKey{}).Style(s.NoShrink(true)).Children(func() {
		more := Button("", ButtonGhost).Label(l10n.In(ui.Current().Locale()).Text("breadcrumbsMore")).
			Style(s.TextColor(s.Palette.TextMuted), crumbPadding(0))
		more.Children(func() {
			Icon(lucide.Ellipsis).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(4)), s.Height(t.Space(4))) }))
		})
		more.Menu(func(m *ui.Menu) {
			for j, item := range items {
				m.Item(item).OnClick(func() { choose(j) })
			}
		})
	})
}

// breadcrumbsMoreKey keys the ellipsis button's slot.
type breadcrumbsMoreKey struct{}

// breadcrumbsHidden returns how many ancestors after the first collapse so the
// path fits width: none when it all fits, otherwise the fewest that do, up to
// every ancestor between the first and final items.
func breadcrumbsHidden(items []string, width float32) int {
	t := ui.Current().Theme()
	// Each item's text plus its padding and border, and each separator with
	// its gaps.
	inset := 2 * (t.Space(1.5) + 1)
	separator := t.Space(3) + 2*t.Space(.5)
	widths := make([]float32, len(items))
	total := float32(0)
	for i, item := range items {
		var face s.Attr
		if i == len(items)-1 {
			face = s.FontWeight(s.Medium)
		}
		widths[i] = ui.ShapeText(item, face, 0).Width + inset
		total += widths[i]
	}
	total += separator * float32(len(items)-1)
	if total <= width {
		return 0
	}
	// Collapsing replaces the hidden items and their separators with the
	// ellipsis and one separator.
	total += t.Space(4) + inset + separator
	hidden := 0
	for hidden < len(items)-2 && total > width {
		hidden++
		total -= widths[hidden] + separator
	}
	return hidden
}
