package components

import (
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/ui"
)

// docTabsFixture shows DocumentTabs over a list of tabs a test changes.
type docTabsFixture struct {
	selected *ui.Signal[string]
	list     *ui.Signal[[]DocumentTab[string]]
	tt       *ui.Tester
}

func newDocTabs(t *testing.T, names []string, width float32, with func(f *docTabsFixture, o *DocumentTabsOptions[string])) *docTabsFixture {
	t.Helper()
	f := &docTabsFixture{selected: ui.NewSignal(names[0])}
	tabs := make([]DocumentTab[string], len(names))
	for i, n := range names {
		tabs[i] = DocumentTab[string]{Key: n, Label: n}
	}
	f.list = ui.NewSignalFunc(tabs, func(a, b []DocumentTab[string]) bool { return false })
	f.tt = ui.NewTester(func() {
		o := DocumentTabsOptions[string]{}
		if with != nil {
			with(f, &o)
		}
		DocumentTabs(f.selected, f.list.Get, o)
	}, width, 300)
	return f
}

func (f *docTabsFixture) keys() []string {
	var keys []string
	for _, t := range f.list.Peek() {
		keys = append(keys, t.Key)
	}
	return keys
}

func (f *docTabsFixture) remove(key string) {
	f.list.Set(slices.DeleteFunc(slices.Clone(f.list.Peek()), func(t DocumentTab[string]) bool { return t.Key == key }))
}

func (f *docTabsFixture) edit(key string, change func(t *DocumentTab[string])) {
	list := slices.Clone(f.list.Peek())
	for i := range list {
		if list[i].Key == key {
			change(&list[i])
		}
	}
	f.list.Set(list)
}

func TestDocumentTabsChoose(t *testing.T) {
	f := newDocTabs(t, []string{"a.go", "b.go", "c.go"}, 600, nil)
	if err := f.tt.Click("b.go"); err != nil {
		t.Fatal(err)
	}
	if f.selected.Peek() != "b.go" || !f.tt.Checked("b.go") || f.tt.Checked("a.go") {
		t.Fatalf("a click chose %q", f.selected.Peek())
	}
	f.tt.Key(0, ui.KeyRight)
	if f.selected.Peek() != "c.go" {
		t.Errorf("Right chose %q", f.selected.Peek())
	}
	// Keys, not places, are chosen: a tab that comes before it moves it.
	f.list.Set(slices.Concat([]DocumentTab[string]{{Key: "z.go", Label: "z.go"}}, f.list.Peek()))
	f.tt.Frame()
	if !f.tt.Checked("c.go") || f.tt.Checked("z.go") {
		t.Errorf("c.go stays chosen when a tab comes first")
	}
	f.selected.Set("a.go")
	f.tt.Frame()
	if !f.tt.Checked("a.go") || f.tt.Checked("c.go") {
		t.Errorf("selected set from outside chooses a.go")
	}
	if u := f.tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestDocumentTabsClose(t *testing.T) {
	var closed []string
	f := newDocTabs(t, []string{"a.go", "b.go", "c.go"}, 600, func(f *docTabsFixture, o *DocumentTabsOptions[string]) {
		o.OnClose = func(k string) { closed = append(closed, k); f.remove(k) }
	})
	f.selected.Set("b.go")
	f.tt.Frame()
	// The button after the label of the tab chosen.
	label, _ := f.tt.Find("b.go")
	f.tt.ClickAt(ui.Point{X: label.X + label.W - 14, Y: label.Y + label.H/2})
	if !slices.Equal(closed, []string{"b.go"}) || !slices.Equal(f.keys(), []string{"a.go", "c.go"}) {
		t.Fatalf("close button: closed %v, left %v", closed, f.keys())
	}
	if f.selected.Peek() != "c.go" || !f.tt.Checked("c.go") {
		t.Errorf("closing the chosen tab chose %q, want the one after it", f.selected.Peek())
	}
	// The last one chosen goes to the one before it, by the middle button.
	label, _ = f.tt.Find("c.go")
	p := ui.Point{X: label.X + 2, Y: label.Y + label.H/2}
	f.tt.PressButton(p, 2, 1)
	f.tt.ReleaseButton(p, 2)
	f.tt.Frame()
	if !slices.Equal(f.keys(), []string{"a.go"}) || f.selected.Peek() != "a.go" || !f.tt.Checked("a.go") {
		t.Errorf("middle click: left %v, chose %q", f.keys(), f.selected.Peek())
	}
	// Delete on the focused tab closes it as well.
	f.list.Set([]DocumentTab[string]{{Key: "a.go", Label: "a.go"}, {Key: "d.go", Label: "d.go"}})
	f.tt.Click("a.go")
	f.tt.Key(0, ui.KeyDelete)
	if !slices.Equal(f.keys(), []string{"d.go"}) || f.selected.Peek() != "d.go" {
		t.Errorf("Delete: left %v, chose %q", f.keys(), f.selected.Peek())
	}
}

func TestDocumentTabsCloseRefused(t *testing.T) {
	// A handler that asks first leaves the tab and the choice alone.
	var asked []string
	f := newDocTabs(t, []string{"a.go", "b.go", "c.go"}, 600, func(f *docTabsFixture, o *DocumentTabsOptions[string]) {
		o.OnClose = func(k string) { asked = append(asked, k) }
	})
	f.selected.Set("c.go")
	f.tt.Frame()
	label, _ := f.tt.Find("a.go")
	p := ui.Point{X: label.X + 2, Y: label.Y + label.H/2}
	f.tt.PressButton(p, 2, 1)
	f.tt.ReleaseButton(p, 2)
	f.tt.Frame()
	if !slices.Equal(asked, []string{"a.go"}) || f.selected.Peek() != "c.go" || !f.tt.Checked("c.go") || len(f.keys()) != 3 {
		t.Errorf("asked %v, chose %q, checked c.go %v", asked, f.selected.Peek(), f.tt.Checked("c.go"))
	}
}

func TestDocumentTabsMenu(t *testing.T) {
	var closed []string
	var pinned []string
	f := newDocTabs(t, []string{"a.go", "b.go", "c.go", "d.go"}, 600, func(f *docTabsFixture, o *DocumentTabsOptions[string]) {
		o.OnClose = func(k string) { closed = append(closed, k); f.remove(k) }
		o.OnPin = func(k string, on bool) { pinned = append(pinned, k) }
		o.Menu = func(k string, m *Menu) { m.Item("Reveal " + k) }
	})
	f.edit("a.go", func(t *DocumentTab[string]) { t.Pinned = true })
	f.tt.Frame()
	if err := f.tt.RightClick("c.go"); err != nil {
		t.Fatal(err)
	}
	if f.selected.Peek() != "a.go" {
		t.Errorf("the context menu chose %q", f.selected.Peek())
	}
	for _, want := range []string{"Close other tabs", "Close tabs to the right", "Pin tab", "Reveal c.go"} {
		if !f.tt.HasText(want) {
			t.Errorf("menu lacks %q", want)
		}
	}
	// The pinned tab stays, and the tab the menu is for takes the choice.
	f.tt.Click("Close other tabs")
	if !slices.Equal(closed, []string{"b.go", "d.go"}) || !slices.Equal(f.keys(), []string{"a.go", "c.go"}) {
		t.Fatalf("close others: closed %v, left %v", closed, f.keys())
	}
	if f.selected.Peek() != "a.go" {
		// a.go was chosen and stays: pinned tabs are not closed.
		t.Errorf("chose %q", f.selected.Peek())
	}
	if err := f.tt.RightClick("c.go"); err != nil {
		t.Fatal(err)
	}
	if err := f.tt.Click("Pin tab"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pinned, []string{"c.go"}) {
		t.Errorf("pinned %v", pinned)
	}
	f.list.Set([]DocumentTab[string]{{Key: "a.go", Label: "a.go"}, {Key: "b.go", Label: "b.go"}, {Key: "c.go", Label: "c.go"}})
	f.selected.Set("c.go")
	f.tt.Frame()
	if err := f.tt.RightClick("a.go"); err != nil {
		t.Fatal(err)
	}
	if err := f.tt.Click("Close tabs to the right"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.keys(), []string{"a.go"}) || f.selected.Peek() != "a.go" {
		t.Errorf("close to the right: left %v, chose %q", f.keys(), f.selected.Peek())
	}
}

func TestDocumentTabsPinnedAndDirty(t *testing.T) {
	var closed []string
	f := newDocTabs(t, []string{"a.go", "b.go"}, 600, func(f *docTabsFixture, o *DocumentTabsOptions[string]) {
		o.OnClose = func(k string) { closed = append(closed, k); f.remove(k) }
	})
	f.edit("a.go", func(t *DocumentTab[string]) { t.Pinned = true; t.Icon = lucide.File() })
	f.tt.Frame()
	label, _ := f.tt.Find("a.go")
	f.tt.ClickAt(ui.Point{X: label.X + label.W - 14, Y: label.Y + label.H/2})
	f.tt.Click("a.go")
	f.tt.Key(0, ui.KeyDelete)
	f.tt.Frame()
	if len(closed) != 0 || !slices.Equal(f.keys(), []string{"a.go", "b.go"}) {
		t.Errorf("a pinned tab closed: %v", closed)
	}
	// A dirty tab still closes from its button.
	f.edit("b.go", func(t *DocumentTab[string]) { t.Dirty = true })
	f.tt.Frame()
	label, _ = f.tt.Find("b.go")
	f.tt.ClickAt(ui.Point{X: label.X + label.W - 14, Y: label.Y + label.H/2})
	if !slices.Equal(closed, []string{"b.go"}) {
		t.Errorf("dirty tab closed %v", closed)
	}
}

func TestDocumentTabsReorder(t *testing.T) {
	var order []string
	f := newDocTabs(t, []string{"a.go", "b.go", "c.go"}, 600, func(f *docTabsFixture, o *DocumentTabsOptions[string]) {
		o.OnReorder = func(keys []string) {
			order = keys
			byKey := map[string]DocumentTab[string]{}
			for _, t := range f.list.Peek() {
				byKey[t.Key] = t
			}
			var list []DocumentTab[string]
			for _, k := range keys {
				list = append(list, byKey[k])
			}
			f.list.Set(list)
		}
	})
	a, _ := f.tt.Find("a.go")
	c, _ := f.tt.Find("c.go")
	from, to := ui.Point{X: a.X + 2, Y: a.Y + a.H/2}, ui.Point{X: c.X + c.W - 4, Y: c.Y + c.H/2}
	f.tt.Press(from, 0)
	f.tt.MoveTo(ui.Point{X: from.X + 8, Y: from.Y + 8})
	f.tt.MoveTo(to)
	f.tt.Release(to)
	if !slices.Equal(order, []string{"b.go", "c.go", "a.go"}) {
		t.Fatalf("order %v", order)
	}
	if f.selected.Peek() != "a.go" || !f.tt.Checked("a.go") {
		t.Errorf("chose %q after the drop", f.selected.Peek())
	}
}

func TestDocumentTabsNewAndOverflow(t *testing.T) {
	var names []string
	for i := range 12 {
		names = append(names, "document-"+string(rune('a'+i))+".txt")
	}
	opened := 0
	f := newDocTabs(t, names, 400, func(f *docTabsFixture, o *DocumentTabsOptions[string]) {
		o.OnNew = func() { opened++ }
	})
	if err := f.tt.Click("New tab"); err != nil || opened != 1 {
		t.Fatalf("new tab: %v, opened %d", err, opened)
	}
	// The tabs do not fit, and the chosen one is brought into view.
	last := names[len(names)-1]
	if r, _ := f.tt.Find(last); r.X < 400 {
		t.Fatalf("the last tab at %v is in view before it is chosen", r)
	}
	f.selected.Set(last)
	f.tt.Frame()
	f.tt.Frame()
	if r, ok := f.tt.Find(last); !ok || r.X+r.W > 400 || r.X < 0 {
		t.Errorf("the chosen tab is at %v, not in view", r)
	}
}
