package components

import (
	"fmt"
	"slices"
	"testing"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// menuTexts returns the texts tt shows from first on, without the
// accessible labels that repeat them.
func menuTexts(tt *ui.Tester, first string) []string {
	texts := tt.Texts()
	i := slices.Index(texts, first)
	if i < 0 {
		return nil
	}
	var out []string
	for _, s := range texts[i:] {
		if len(out) == 0 || out[len(out)-1] != s {
			out = append(out, s)
		}
	}
	return out
}

func TestContextMenu(t *testing.T) {
	var chosen []string
	pinned := false
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() {
			row := ui.ButtonBase().Key("row").Label("Report").Style(style.Width(200), style.Height(40))
			ContextMenu(row, func(m *Menu) {
				// A separator leading the menu does not show.
				m.Separator()
				// TODO(mygo 1.0): this handler changes chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
				m.Item("Open").Shortcut("⌘O").OnClick(func() {
					chosen = append(chosen, "Open")
				})
				// TODO(mygo 1.0): this handler changes pinned, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				m.Item("Pinned").Checked(pinned).OnClick(func() {
					pinned = !pinned
				})
				m.Group("Move to", func(m *Menu) {
					for _, f := range []string{"Desktop", "Documents"} {
						m.Item(f).OnClick(func() {
							chosen = append(chosen, f)
						})
					}
				})
				m.Item("Delete").Disabled(true).OnClick(func() {
					chosen = append(chosen, "Delete")
				})
			})
		})
	}, 500, 400)
	if tt.HasText("Open") {
		t.Fatal("menu shows before it opens")
	}
	if err := tt.RightClick("Report"); err != nil {
		t.Fatal(err)
	}
	if got := menuTexts(tt, "Open"); !slices.Equal(got, []string{"Open", "⌘O", "Pinned", "Move to", "Desktop", "Documents", "Delete"}) {
		t.Fatalf("menu: %q", got)
	}
	// It opens where it was clicked, the center of the row.
	if r, _ := tt.Find("Open"); r.Y < 40 || r.X < 100 {
		t.Fatalf("menu at %+v", r)
	}
	// The heading and a disabled item cannot be chosen.
	for _, label := range []string{"Move to", "Delete"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("Open") || len(chosen) != 0 {
			t.Fatalf("%s closed the menu or was chosen: %v", label, chosen)
		}
	}
	if err := tt.Click("Documents"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Open") || !slices.Equal(chosen, []string{"Documents"}) {
		t.Fatalf("choosing: %v", chosen)
	}
	// The keys move past the disabled item, round, and choose.
	if err := tt.RightClick("Report"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(chosen, []string{"Documents", "Desktop"}) {
		t.Fatalf("keys chose %v", chosen)
	}
	if err := tt.RightClick("Report"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !pinned || tt.HasText("Open") {
		t.Fatal("Pinned was not chosen")
	}
	// Escape closes it.
	if err := tt.RightClick("Report"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Open") {
		t.Fatal("Escape left the menu open")
	}
	// Shift+F10 opens it below the focus, away from the pointer, on its
	// first item.
	if err := tt.Click("Report"); err != nil {
		t.Fatal(err)
	}
	tt.Move(490, 390)
	tt.Key(ui.Shift, ui.KeyF10)
	if r, _ := tt.Find("Open"); r.Y < 60 || r.X > 40 {
		t.Fatalf("menu at %+v", r)
	}
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(chosen, []string{"Documents", "Desktop", "Open"}) {
		t.Fatalf("keys chose %v", chosen)
	}
}

func TestMenuButton(t *testing.T) {
	chosen := ""
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() {
			b := Button("Actions", ButtonSecondary)
			MenuButton(b, func(m *Menu) {
				for _, action := range []string{"Duplicate", "Rename"} {
					// TODO(mygo 1.0): this handler changes chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					m.Item(action).OnClick(func() {
						chosen = action
					})
				}
			})
		})
	}, 400, 300)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Actions")
	if !tt.HasText("Rename") {
		t.Fatal("menu did not open")
	}
	click("Actions")
	if tt.HasText("Rename") {
		t.Fatal("a second click left the menu open")
	}
	click("Actions")
	click("Rename")
	if chosen != "Rename" || tt.HasText("Rename") {
		t.Fatalf("chose %q", chosen)
	}
}

func TestContextMenuLeavesClicksToParents(t *testing.T) {
	clicks, chosen := 0, false
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() {
			row := ui.ButtonBase().Key("row").Label("Row").Style(style.Padding(8))
			row.Children(func() {
				label := ui.Box().Key("inside").Children(func() { Text("Inside") })
				ContextMenu(label, func(m *Menu) {
					// TODO(mygo 1.0): this handler changes chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					m.Item("Copy").OnClick(func() {
						chosen = true
					})
				})
			})
			// TODO(mygo 1.0): this handler changes clicks, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			row.OnClick(func() {
				clicks++
			})
		})
	}, 400, 300)
	if err := tt.Click("Inside"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 || tt.HasText("Copy") {
		t.Fatalf("clicks %d", clicks)
	}
	if err := tt.RightClick("Inside"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if !chosen || clicks != 1 {
		t.Fatalf("chosen %v, clicks %d", chosen, clicks)
	}
}

func TestLongMenuScrollsWithinWindow(t *testing.T) {
	const height = 300
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() {
			more := ui.ButtonBase().Key("more").Label("More").Style(style.Width(100), style.Height(30))
			MenuButton(more, func(m *Menu) {
				for i := range 40 {
					// TODO(mygo 1.0): Chosen() is gone: run the code in .OnClick(func() { … })
					m.Item(fmt.Sprintf("Item %02d", i)).Chosen()
				}
			})
		})
	}, 400, height)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	first, _ := tt.Find("Item 00")
	if r, _ := tt.Find("Item 39"); r.H > 0 {
		t.Fatalf("last item shows before scrolling: %+v", r)
	}
	tt.Scroll(first.X+first.W/2, first.Y+first.H/2, 0, 2000)
	r, _ := tt.Find("Item 39")
	if r.H == 0 || r.Y+r.H > height {
		t.Fatalf("scrolling did not bring the last item into the window: %+v", r)
	}
	tt.Scroll(first.X+first.W/2, first.Y+first.H/2, 0, -2000)
	tt.Key(0, ui.KeyEnd)
	r, _ = tt.Find("Item 39")
	// TODO(mygo 1.0): Focused reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
	if !tt.Focused() || r.H == 0 || r.Y+r.H > height {
		t.Fatalf("End did not reveal the last item: %+v", r)
	}
}
