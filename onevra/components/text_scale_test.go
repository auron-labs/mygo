package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Key components follow the desktop's text scale, which is how phones report
// iOS Dynamic Type and Android's font scale: type grows inside them instead
// of clipping against a fixed-size container, and the installed theme keeps
// following the system's dark-mode switch at runtime.
func TestKeyComponentsGrowWithTextScale(t *testing.T) {
	date, selection, open := ui.NewSignal(time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC)), ui.NewSignal(0), ui.NewSignal(false)
	elements := map[string]ui.Element{}
	heights := func() map[string]float32 {
		h := map[string]float32{}
		for name, e := range elements {
			h[name] = e.LayoutBounds().H
		}
		return h
	}
	var c *ui.Context
	build := func() {
		c = ui.Current()
		theme.Apply()
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			// The menu button leads the column: the content below grows with
			// the text scale and would otherwise push its popover off-window.
			more := IconButton(lucide.Ellipsis(), "More", IconButtonPlain)
			MenuButton(more, func(m *Menu) {
				m.Item("Duplicate")
			})
			elements["button"] = Button("Save the document", ButtonPrimary)
			elements["badge"] = Badge("Active")
			elements["tabs"] = Tabs(selection, TabsUnderline, "Overview", "Details").List
			elements["sidebarItem"] = SidebarItem("Projects", nil, false)
			elements["treeItem"] = TreeItem("Folder", open, false, nil)
			elements["calendar"] = Calendar(date).Element
		})
	}
	tt := ui.NewTester(build, 500, 500)
	tt.Frame()
	// Menu rows build only while the menu shows.
	if err := tt.Click("More"); err != nil {
		t.Fatalf("opening the menu: %v", err)
	}
	row, ok := tt.Find("Duplicate")
	if !ok {
		t.Fatal("menu row not found")
	}
	base := heights()
	base["menuRow"] = row.H

	tt.SetPreferences(ui.Preferences{TextScale: 2})
	tt.Frame()
	tt.Advance(300 * time.Millisecond) // let the badge's label swap finish resizing
	tt.Frame()
	scaled := heights()
	if row, ok = tt.Find("Duplicate"); !ok {
		t.Fatal("menu row not found after scaling")
	}
	scaled["menuRow"] = row.H
	for name, h := range scaled {
		if h <= base[name] {
			t.Errorf("%s height = %.1f at TextScale 2, want more than %.1f at the usual scale",
				name, h, base[name])
		}
	}

	tt.SetDark(true)
	tt.Frame()
	tt.Frame()
	if !c.Theme().Dark {
		t.Error("the theme did not follow the system's dark mode")
	}
}
