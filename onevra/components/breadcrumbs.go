package components

import (
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// BreadcrumbsControl retains activation separately from Element styling.
type BreadcrumbsControl struct {
	ui.Element
	changed bool
}

// Changed reports activation of an ancestor, even if chosen already held its index.
func (b *BreadcrumbsControl) Changed() bool { return b.changed }

// Breadcrumbs displays a path with interactive ancestors and a non-interactive
// final item. Activation writes the ancestor index to chosen; applications own
// navigation and the path itself. A nil chosen binding is invalid.
// Keep the control to query Changed after applying Element layout methods.
//
// The path fills its parent's width. When it does not fit, the ancestors after
// the first collapse, nearest last, into an ellipsis button whose menu lists
// them in order; the first and final items stay and truncate if still too wide.
func Breadcrumbs(items []string, chosen *int) *BreadcrumbsControl {
	c := ui.Current()
	if chosen == nil {
		panic("components.Breadcrumbs: nil chosen")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := &BreadcrumbsControl{Element: ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(.5))).Role(ui.RoleGroup)}
	// The width is the last frame's layout, which the first frame lacks: a
	// path that could collapse hides rather than show uncollapsed, and builds
	// again once laid out.
	hidden := 0
	if len(items) > 2 {
		if r := b.LayoutBounds(); r.W > 0 {
			hidden = breadcrumbsHidden(items, r.W)
		} else {
			b.Invisible()
			// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
			c.AnimationFrame()
		}
	}
	activate := func(i int) { *chosen, b.changed = i, true }
	separator := func() {
		// TODO(mygo 1.0): .Size(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		Icon(lucide.ChevronRight).Style(s.Width(t.Space(3)), s.Height(t.Space(3)), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Role(ui.RoleNone)
	}
	b.Element.Children(func() {
		for i, item := range items {
			if hidden > 0 && i > 0 && i <= hidden {
				if i == 1 {
					separator()
					breadcrumbsMore(items[1:hidden+1], func(j int) { activate(1 + j) })
				}
				continue
			}
			if i > 0 {
				separator()
			}
			if i == len(items)-1 {
				// Match the links' padding and border so the path keeps its
				// height and text position as items become current.
				Text(item).SingleLine().MinWidth(0).FontWeight(500).Padding(t.Space(.5)+1, t.Space(1.5)+1)
				continue
			}
			ui.Box().Key(i).Style(s.MinWidth(0)).Children(func() {
				// TODO(mygo 1.0): .Padding(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				link := Button(item, ButtonGhost).Role(ui.RoleLink).Style(s.MinWidth(0), s.Padding(t.Space(.5), t.Space(1.5)), s.TextColor(s.Palette.
					TextMuted))
				link.OnClick(func() {
					activate(i)
				})
			})
		}
	})
	return b
}

// breadcrumbsMore is the ellipsis menu button standing in for the collapsed
// ancestors, reporting the chosen one's index among them.
func breadcrumbsMore(items []string, choose func(int)) {
	c := ui.Current()
	t := c.Theme()
	ui.Box().Key(breadcrumbsMoreKey{}).Style(s.NoShrink(true)).Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		more := Button("", ButtonGhost).Label(l10n.In(c.Locale()).Text("breadcrumbsMore")).
			Style(s.Padding(t.Space(.5), t.Space(1.5)), s.TextColor(s.Palette.TextMuted))
		more.Children(func() {
			// TODO(mygo 1.0): .Size(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			Icon(lucide.Ellipsis).Style(s.Width(t.Space(4)), s.Height(t.Space(4)))
		})
		more.Menu(func(m *ui.Menu) {
			for j, item := range items {
				m.Item(item).OnClick(func() {
					choose(j)
				})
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
	c := ui.Current()
	t := c.Theme()
	// Each item's text plus its padding and border, and each separator with
	// its gaps.
	inset := 2 * (t.Space(1.5) + 1)
	separator := t.Space(3) + 2*t.Space(.5)
	widths := make([]float32, len(items))
	total := float32(0)
	for i, item := range items {
		span := ui.Span{Text: item}
		if i == len(items)-1 {
			span.Weight = 500
		}
		// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
		w, _ := c.MeasureText(0, span)
		widths[i] = w + inset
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
