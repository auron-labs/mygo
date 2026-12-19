package components

import (
	"strconv"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// defaultPageSize is the page size of a Pagination given none.
const defaultPageSize = 50

// PaginationOptions configure Pagination.
type PaginationOptions struct {
	// Total reports the number of items across all pages. It may read signals.
	Total func() int
	// PageSize is the number of items per page; PageSizes' Select writes it.
	// Nil uses a page size of 50 owned by the pager.
	PageSize *ui.Signal[int]
	// PageSizes, when not empty, adds a Select of page sizes labelled with
	// the localized "rows per page". Changing the size keeps the first item
	// shown on the page it lands on.
	PageSizes []int
	// Loading, when it reports true, shows a Spinner and leaves the page as
	// it is, as Total may not be known yet.
	Loading func() bool
	// Compact hides the range caption and shows "page of pages" between the
	// buttons instead.
	Compact bool
}

// ClampPage returns page limited to the pages that total items fill at size
// items each: at least page 0, which exists when there are no items. A size
// below 1 counts as 1.
func ClampPage(page, total, size int) int {
	last := max(0, (total+max(size, 1)-1)/max(size, 1)-1)
	return max(0, min(page, last))
}

// Pagination creates a compact pager for a table or list: the range of items
// shown, previous and next buttons that disable at the ends, and optionally a
// page size Select and a Spinner. page is zero-based and owned by the caller,
// who cuts the items to show from it and PageSize. The pager clamps page
// when Total or the page size shrinks.
func Pagination(page *ui.Signal[int], opts PaginationOptions) ui.Element {
	size := opts.PageSize
	if size == nil {
		size = ui.NewSignal(defaultPageSize)
	}
	total := func() int { return max(0, opts.Total()) }
	loading := func() bool { return opts.Loading != nil && opts.Loading() }
	pages := func() int { return ClampPage(1<<30, total(), size.Get()) + 1 }

	ui.Watch(func() int {
		if loading() {
			return page.Get()
		}
		return ClampPage(page.Get(), total(), size.Get())
	}, func(v, _ int) {
		if v != page.Peek() {
			page.Set(v)
		}
	})
	ui.Watch(size.Get, func(now, was int) {
		if was > 0 && now > 0 {
			page.Set(page.Peek() * was / now)
		}
	})

	words := localized()
	row := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.TextColor(s.Palette.TextMuted))
	row.Children(func() {
		ui.Show(loading, func() {
			Spinner(SpinnerRing).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1.25)), s.Height(t.Rem(1.25))) }))
		})
		if len(opts.PageSizes) > 0 {
			Text(words.RowsPerPage).Style(s.SingleLine(true))
			sel := Select(size)
			sel.Trigger.Label(words.RowsPerPage).Children(func() {
				ui.Text(func() string { return strconv.Itoa(size.Get()) }).Style(s.SingleLine(true))
			})
			sel.Popup(func(panel ui.Element) {
				for _, n := range opts.PageSizes {
					sel.Item(n).Label(strconv.Itoa(n)).Children(func() {
						ui.Text(strconv.Itoa(n)).Style(s.SingleLine(true))
					})
				}
			})
		}
		if !opts.Compact {
			ui.Text(func() string {
				n, first := total(), page.Get()*size.Get()
				if n == 0 {
					first = -1
				}
				return localized().messages.Format("pageRange", map[string]any{
					"start": first + 1, "end": min(first+size.Get(), n), "total": n,
				})
			}).Style(s.SingleLine(true))
		}
		IconButton(lucide.ChevronLeft(), words.PreviousPage, IconButtonCompact).
			Disabled(func() bool { return page.Get() <= 0 }).
			OnClick(func() { page.Set(page.Peek() - 1) })
		if opts.Compact {
			ui.Text(func() string {
				return localized().messages.Format("pageOf", map[string]any{"page": page.Get() + 1, "pages": pages()})
			}).Style(s.SingleLine(true))
		}
		IconButton(lucide.ChevronRight(), words.NextPage, IconButtonCompact).
			Disabled(func() bool { return page.Get() >= pages()-1 }).
			OnClick(func() { page.Set(page.Peek() + 1) })
	})
	return row
}
