package components

import (
	"runtime"
	"slices"
	"testing"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestListKeyedSelectionAndActivation(t *testing.T) {
	items := ui.NewSignalFunc([]string{"Alpha", "Beta", "Charlie", "Delta"}, slices.Equal)
	item := func(i int) string {
		if rows := items.Get(); i < len(rows) {
			return rows[i]
		}
		return ""
	}
	selected, selection := ui.NewSignal(-1), ui.NewSet[any]()
	changes, submits := 0, 0
	state := ListState{
		Selected: selected, Selection: selection,
		Key: func(i int) any { return item(i) }, Label: item,
		OnChange: func() { changes++ }, OnSubmit: func(int) { submits++ },
	}
	tt := ui.NewTester(func() {
		List(&state, func() int { return len(items.Get()) }, func(i int) { Text(item(i)).Style(s.Padding(8)) }).Style(s.Width(200), s.Height(160))
	}, 240, 200)
	click := func(mods ui.Modifiers, label string) {
		t.Helper()
		tt.HoldModifiers(mods)
		defer tt.HoldModifiers(0)
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click(0, "Alpha")
	click(selectionModifier(), "Charlie")
	if selection.Len() != 2 || !selection.Has("Alpha") || !selection.Has("Charlie") || selected.Peek() != 2 {
		t.Fatal("additive keyed selection failed")
	}
	// On macOS a range replaces only what Shift last chose: Alpha stays.
	mac := runtime.GOOS == "darwin"
	ranged := 2
	if mac {
		ranged = 3
	}
	click(ui.Shift, "Delta")
	if selection.Len() != ranged || selection.Has("Alpha") != mac || !selection.Has("Charlie") || !selection.Has("Delta") {
		t.Fatal("range selection failed")
	}
	// Reordering keeps both the cursor and the range anchor with their keys.
	items.Set([]string{"Delta", "Alpha", "Charlie", "Beta"})
	tt.Frame()
	if selected.Peek() != 0 || !selection.Has("Delta") {
		t.Fatal("selection did not follow reordered keys")
	}
	click(ui.Shift, "Beta")
	if !mac && selection.Len() != 2 || !selection.Has("Charlie") || !selection.Has("Beta") {
		t.Fatal("range anchor did not follow its key")
	}
	tt.Key(selectionModifier(), ui.KeyA)
	if selection.Len() != 4 {
		t.Fatal("select all failed")
	}
	before := changes
	tt.Key(selectionModifier(), ui.KeyA)
	if changes != before {
		t.Fatal("unchanged selection emitted OnChange")
	}
	tt.Key(0, ui.KeyEnter)
	if submits != 1 {
		t.Fatalf("Enter submitted %d times", submits)
	}
	alpha, _ := tt.Find("Alpha")
	tt.ClickCount(alpha.Center(), 1)
	tt.ClickCount(alpha.Center(), 2)
	if submits != 2 {
		t.Fatalf("double click submitted %d times", submits)
	}
	// Type-to-select still operates on the focused collection, not row widgets.
	tt.Key(0, ui.KeyC)
	tt.Key(0, ui.KeyH)
	if item(selected.Peek()) != "Charlie" {
		t.Fatalf("type-to-select chose %d", selected.Peek())
	}
	items.Set([]string{"Delta", "Alpha", "Beta"})
	tt.Frame()
	if selected.Peek() != -1 {
		t.Fatal("removed cursor key selected an unrelated row")
	}
	items.Set(nil)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	if selected.Peek() != -1 {
		t.Fatal("empty list changed selection")
	}
}

func TestIndependentAndNestedCollections(t *testing.T) {
	a, b := ui.NewSignal(0), ui.NewSignal(0)
	first, second := ListState{Selected: a}, ListState{Selected: b}
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			List(&first, 3, func(i int) { ui.Textf("A%d", i).Style(s.Padding(8)) }).Style(s.Width(160), s.Height(150))
			List(&second, 3, func(i int) { ui.Textf("B%d", i).Style(s.Padding(8)) }).Style(s.Width(160), s.Height(150))
		})
	}, 340, 180)
	if err := tt.Click("B1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if a.Peek() != 0 || b.Peek() != 2 {
		t.Fatal("lists share keyboard or selection state")
	}
	var nested ListState
	tt = ui.NewTester(func() {
		List(nil, 1, func(int) {
			List(&nested, 1000, func(i int) { ui.Textf("Nested %d", i).Style(s.Padding(8)) }).Style(s.Height(100), s.Width(s.Fill))
		}).Style(s.Width(200), s.Height(140))
	}, 220, 180)
	nested.ScrollToEnd()
	tt.Frame()
	if !tt.HasText("Nested 999") {
		t.Fatal("nested virtual list did not scroll independently")
	}
}

func TestTreeVirtualizedCollapseSelectedDescendant(t *testing.T) {
	selected := ui.NewSignal(2)
	state := TreeVirtualizedState[string]{Open: ui.NewSet[string]()}
	state.List.Selected = selected
	state.Open.Add("Root")
	state.Open.Add("Branch")
	tt := ui.NewTester(func() {
		TreeVirtualized(&state, []string{"Root", "Other"}, func(item string) []string {
			switch item {
			case "Root":
				return []string{"Branch"}
			case "Branch":
				return []string{"Child"}
			}
			return nil
		}, func(item string) { Text(item) }).Style(s.Width(240), s.Height(180))
	}, 260, 200)
	r, ok := tt.Find("Root")
	if !ok {
		t.Fatal("missing root")
	}
	tt.ClickAt(ui.Point{X: 12, Y: r.Y + r.H/2})
	if state.Open.Has("Root") || selected.Peek() != 0 || state.Rows() != 2 {
		t.Fatalf("collapse lost cursor: selected=%d rows=%d", selected.Peek(), state.Rows())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != 1 || state.Item(selected.Peek()) != "Branch" {
		t.Fatal("Right did not move into child")
	}
	tt.Key(0, ui.KeyLeft)
	if state.Open.Has("Branch") {
		t.Fatal("Left did not collapse branch")
	}
	tt.Key(0, ui.KeyLeft)
	if selected.Peek() != 0 {
		t.Fatal("Left did not select parent")
	}
}

func TestTreeFocusNavigationAndNesting(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		Tree(func() {
			TreeItem("Root", open, false, func() {
				TreeItem("Child", nil, false, nil)
			})
			TreeItem("Sibling", nil, false, nil)
		}).Style(s.Width(200))
		Tree(func() { TreeItem("Separate", nil, false, nil) }).Style(s.Width(200))
	}, 240, 240)
	if err := tt.Click("Root"); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		key   ui.Key
		label string
	}{
		{ui.KeyRight, "Child"},
		{ui.KeyDown, "Sibling"},
		{ui.KeyHome, "Root"},
		{ui.KeyEnd, "Sibling"},
		{ui.KeyUp, "Child"},
		{ui.KeyLeft, "Root"},
	} {
		tt.Key(0, step.key)
		if !tt.Focused(step.label) {
			t.Fatalf("key %v did not focus %s", step.key, step.label)
		}
	}
	tt.Key(0, ui.KeyLeft)
	if open.Peek() || tt.HasText("Child") {
		t.Fatal("keyboard did not collapse")
	}
	// Several tree builders in one context must not share their build scope.
	for i := range 3 {
		tt.Key(0, ui.KeyDown)
		if !tt.Focused("Sibling") {
			t.Fatalf("tree navigation escaped its scope on step %d", i)
		}
	}
}
