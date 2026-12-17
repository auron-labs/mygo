package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestClampPage(t *testing.T) {
	for _, c := range []struct{ page, total, size, want int }{
		{0, 0, 10, 0}, {5, 0, 10, 0}, {-3, 25, 10, 0}, {2, 25, 10, 2}, {3, 25, 10, 2},
		{1, 20, 10, 1}, {2, 20, 10, 1}, {4, 25, 0, 4},
	} {
		if got := ClampPage(c.page, c.total, c.size); got != c.want {
			t.Errorf("ClampPage(%d, %d, %d) = %d, want %d", c.page, c.total, c.size, got, c.want)
		}
	}
}

func buildPagination(page, size, total *ui.Signal[int], opts PaginationOptions) *ui.Tester {
	opts.Total = total.Get
	opts.PageSize = size
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		Pagination(page, opts)
	}, 480, 240)
	tt.Advance(time.Second)
	return tt
}

func TestPaginationRangeAndButtons(t *testing.T) {
	page, size, total := ui.NewSignal(0), ui.NewSignal(10), ui.NewSignal(25)
	tt := buildPagination(page, size, total, PaginationOptions{})
	if !tt.HasText("1–10 of 25") {
		t.Fatalf("first page caption missing: %v", tt.Texts())
	}
	_ = tt.Click("Next page")
	_ = tt.Click("Next page")
	tt.Advance(time.Second)
	if page.Get() != 2 || !tt.HasText("21–25 of 25") {
		t.Fatalf("page = %d, texts %v", page.Get(), tt.Texts())
	}
	_ = tt.Click("Next page") // disabled at the end
	if page.Get() != 2 {
		t.Fatalf("next at the end moved to %d", page.Get())
	}
	_ = tt.Click("Previous page")
	if page.Get() != 1 {
		t.Fatalf("previous gave page %d", page.Get())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestPaginationEmpty(t *testing.T) {
	page, size, total := ui.NewSignal(0), ui.NewSignal(10), ui.NewSignal(0)
	tt := buildPagination(page, size, total, PaginationOptions{})
	if !tt.HasText("0–0 of 0") {
		t.Fatalf("empty caption missing: %v", tt.Texts())
	}
	_ = tt.Click("Next page")
	_ = tt.Click("Previous page")
	if page.Get() != 0 {
		t.Fatalf("page = %d", page.Get())
	}
}

func TestPaginationClampsWhenTotalShrinks(t *testing.T) {
	page, size, total := ui.NewSignal(4), ui.NewSignal(10), ui.NewSignal(50)
	tt := buildPagination(page, size, total, PaginationOptions{})
	total.Set(12)
	tt.Advance(time.Second)
	if page.Get() != 1 {
		t.Fatalf("page = %d, want 1", page.Get())
	}
}

func TestPaginationKeepsPageWhileLoading(t *testing.T) {
	page, size, total := ui.NewSignal(3), ui.NewSignal(10), ui.NewSignal(0)
	loading := ui.NewSignal(true)
	buildPagination(page, size, total, PaginationOptions{Loading: loading.Get}).Advance(time.Second)
	if page.Get() != 3 {
		t.Fatalf("page = %d while loading", page.Get())
	}
}

func TestPaginationSizeChangeKeepsFirstItem(t *testing.T) {
	page, size, total := ui.NewSignal(3), ui.NewSignal(10), ui.NewSignal(100)
	tt := buildPagination(page, size, total, PaginationOptions{PageSizes: []int{10, 25, 50}})
	if err := tt.Click("Rows per page"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if err := tt.Click("50"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if size.Get() != 50 || page.Get() != 0 {
		t.Fatalf("size %d page %d, want 50 and 0", size.Get(), page.Get())
	}
	if !tt.HasText("1–50 of 100") {
		t.Fatalf("caption: %v", tt.Texts())
	}
}

func TestPaginationCompact(t *testing.T) {
	page, size, total := ui.NewSignal(1), ui.NewSignal(10), ui.NewSignal(25)
	tt := buildPagination(page, size, total, PaginationOptions{Compact: true})
	if tt.HasText("of 25") {
		t.Fatalf("range caption shown: %v", tt.Texts())
	}
	if !tt.HasText("2") || !tt.HasText("3") {
		t.Fatalf("page indicator missing: %v", tt.Texts())
	}
}
