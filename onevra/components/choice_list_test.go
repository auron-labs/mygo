package components

import (
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func newSelection(v ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(v, slices.Equal)
}

func labelChoices() []Choice[string] {
	return []Choice[string]{
		{Value: "bug", Label: "Bug", Detail: "Something is broken"},
		{Value: "docs", Label: "Documentation"},
		{Value: "feat", Label: "Feature", Detail: "New behaviour"},
		{Value: "wip", Label: "Blocked", Disabled: true},
	}
}

func TestChoiceListToggleKeepsChoiceOrder(t *testing.T) {
	selected := newSelection("feat")
	var changed [][]string
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		ChoiceList(selected, labelChoices, ChoiceListOptions[string]{OnChange: func(v []string) { changed = append(changed, v) }})
	}, 300, 400)
	if err := tt.Click("Bug"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"bug", "feat"}; !slices.Equal(selected.Peek(), want) {
		t.Fatalf("selected = %v, want %v", selected.Peek(), want)
	}
	if err := tt.Click("Feature"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"bug"}; !slices.Equal(selected.Peek(), want) || len(changed) != 2 {
		t.Fatalf("selected = %v after %d changes", selected.Peek(), len(changed))
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestChoiceListSingle(t *testing.T) {
	selected := newSelection("bug")
	var picked []string
	tt := ui.NewTester(func() {
		ChoiceList(selected, labelChoices, ChoiceListOptions[string]{Single: true, OnPick: func(v string) { picked = append(picked, v) }})
	}, 300, 400)
	_ = tt.Click("Documentation")
	_ = tt.Click("Documentation")
	if !slices.Equal(selected.Peek(), []string{"docs"}) || len(picked) != 2 {
		t.Fatalf("selected = %v, picked = %v", selected.Peek(), picked)
	}
}

func TestChoiceListFilterAndKeyboard(t *testing.T) {
	selected := newSelection()
	tt := ui.NewTester(func() {
		ChoiceList(selected, labelChoices, ChoiceListOptions[string]{AutoFocus: true, EmptyText: "Nothing found", FilterPlaceholder: "Filter labels"})
	}, 300, 400)
	tt.Type("NEW")
	if tt.HasText("Bug") || !tt.HasText("Feature") {
		t.Fatal("filter did not match detail case-insensitively")
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Peek(), []string{"feat"}) {
		t.Fatalf("Enter chose %v, want the first match", selected.Peek())
	}
	tt.Type("zzz")
	if !tt.HasText("Nothing found") {
		t.Fatal("empty result not shown")
	}
	tt.Key(0, ui.KeyEnter)
	if len(selected.Peek()) != 1 {
		t.Fatal("Enter with no match changed the selection")
	}
}

func TestChoiceListArrowsSkipDisabled(t *testing.T) {
	selected := newSelection()
	tt := ui.NewTester(func() {
		ChoiceList(selected, labelChoices, ChoiceListOptions[string]{AutoFocus: true, EmptyText: "Nothing found", FilterPlaceholder: "Filter labels"})
	}, 300, 400)
	for range 5 {
		tt.Key(0, ui.KeyDown)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Peek(), []string{"feat"}) {
		t.Fatalf("Down stopped on %v, want the last enabled row", selected.Peek())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(selected.Peek(), []string{"docs", "feat"}) {
		t.Fatalf("Up did not move to the previous row: %v", selected.Peek())
	}
}

func TestChoiceListDisabledAndNoFilter(t *testing.T) {
	selected := newSelection()
	tt := ui.NewTester(func() {
		ChoiceList(selected, labelChoices, ChoiceListOptions[string]{NoFilter: true, FilterPlaceholder: "Filter labels"})
	}, 300, 400)
	if tt.HasText("Filter labels") {
		t.Fatal("filter shown")
	}
	_ = tt.Click("Blocked")
	if len(selected.Peek()) != 0 {
		t.Fatal("disabled row was chosen")
	}
}

func TestChoiceListFollowsChoices(t *testing.T) {
	selected := newSelection()
	extra := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ChoiceList(selected, func() []Choice[string] {
			out := labelChoices()
			if extra.Get() {
				out = append(out, Choice[string]{Value: "new", Label: "Fresh"})
			}
			return out
		}, ChoiceListOptions[string]{})
	}, 300, 400)
	extra.Set(true)
	tt.Advance(1)
	if !tt.HasText("Fresh") {
		t.Fatal("new choice not shown")
	}
}
