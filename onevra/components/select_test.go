package components

import (
	"fmt"
	"strings"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func buildSelect(selected *ui.Signal[string], options []string, style ...func(ui.Element)) {
	sel := Select(selected)
	sel.Trigger.Label("size").Children(func() { ui.Text(selected).Style(s.SingleLine(true)) })
	sel.Popup(func(panel ui.Element) {
		for _, apply := range style {
			apply(panel)
		}
		for _, opt := range options {
			item := sel.Item(opt).Label("item " + opt)
			item.Children(func() { ui.Text(opt).Style(s.SingleLine(true)) })
		}
	})
}

func TestSelectItemBackgrounds(t *testing.T) {
	for _, mode := range []bool{false, true} {
		selected := ui.NewSignal("M")
		reference := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
				SidebarItem("Selected", nil, true)
				ui.Row().Label("Hover reference").Style(s.Width(100), s.Height(32), s.Background(s.Palette.Text.Alpha(.04)))
			})
		}, 320, 320)
		r, _ := reference.Find("Selected")
		pixel := reference.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
		selectedFill := s.RGB(pixel.R, pixel.G, pixel.B)
		r, _ = reference.Find("Hover reference")
		pixel = reference.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
		hoverFill := s.RGB(pixel.R, pixel.G, pixel.B)
		var background s.Color
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			background = c.Theme().Background
			// Isolate item state fills from the backdrop-dependent glass surface.
			buildSelect(selected, []string{"S", "M", "L"}, func(panel ui.Element) {
				panel.Material(nil).Style(s.Background(background))
			})
		}, 320, 320)
		_ = tt.Click("size")
		assertFill := func(label string, want s.Color) {
			t.Helper()
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			pixel := tt.Image().RGBAAt(int(r.X+4), int(r.Y+r.H/2))
			if pixel.R != want.R || pixel.G != want.G || pixel.B != want.B {
				t.Fatalf("mode=%v %s fill=%v, want %v", mode, label, pixel, want)
			}
		}
		moveTo := func(label string) {
			t.Helper()
			r, _ := tt.Find(label)
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		}
		assertFill("item M", selectedFill)
		moveTo("item M")
		assertFill("item M", selectedFill)
		moveTo("item S")
		assertFill("item S", hoverFill)
		assertFill("item M", selectedFill)
		// The highlight stays where the pointer left it, and the keys go on from it.
		tt.MoveTo(ui.Point{X: 310, Y: 310})
		assertFill("item S", hoverFill)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyDown)
		assertFill("item S", background)
		assertFill("item L", hoverFill)
		assertFill("item M", selectedFill)
		_ = tt.Click("item L")
		_ = tt.Click("size")
		assertFill("item L", selectedFill)
		moveTo("item M")
		assertFill("item M", hoverFill)
		assertFill("item L", selectedFill)
	}
}

func TestSelectPopupShadow(t *testing.T) {
	for _, mode := range []bool{false, true} {
		selected := ui.NewSignal("M")
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40), s.Background(s.Palette.Background)).Children(func() {
				sel := Select(selected)
				sel.Trigger.Label("size").Children(func() { ui.Text(selected) })
				sel.Popup(func(panel ui.Element) {
					panel.Label("options").Style(s.Width(180))
					sel.Item("L").Style(s.Padding(10)).Children(func() { Text("Large") })
				})
			})
		}, 320, 320)
		_ = tt.Click("size")
		panel, ok := tt.Find("options")
		if !ok {
			t.Fatal("popup missing")
		}
		img := tt.Image()
		x, y := int(panel.X+panel.W/2), int(panel.Y+panel.H+3)
		if img.RGBAAt(x, y) == img.RGBAAt(310, 310) {
			t.Fatalf("mode=%v: no shadow below popup", mode)
		}
	}
}

func TestSelectChoose(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := false
		if dark {
			mode = true
		}
		selected := ui.NewSignal("M")
		options := []string{"S", "M", "L"}
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			buildSelect(selected, options)
		}, 300, 300)
		if tt.HasText("item S") {
			t.Fatal("popup shows before the trigger is clicked")
		}
		if err := tt.Click("size"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText("item S") {
			t.Fatal("popup did not open")
		}
		if err := tt.Click("item L"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != "L" {
			t.Errorf("dark=%v: selected=%q, want L", dark, selected.Peek())
		}
		if tt.HasText("item S") {
			t.Errorf("dark=%v: popup stayed open after choosing", dark)
		}
	}
}

func TestSelectSearch(t *testing.T) {
	for _, mode := range []bool{false, true} {
		selected, query := ui.NewSignal("M"), ui.NewSignal("")
		changed := false
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			sel := Select(selected)
			sel.Trigger.Label("size").Children(func() { ui.Text(selected) }).OnChange(func() { changed = true })
			sel.Popup(func(panel ui.Element) {
				panel.Style(s.MinWidth(200))
				sel.SearchField(query).Placeholder("Search…").Label("Search sizes")
				matches := func() []string {
					var out []string
					for _, option := range []string{"S", "M", "L"} {
						if strings.Contains(strings.ToLower(option), strings.ToLower(query.Get())) {
							out = append(out, option)
						}
					}
					return out
				}
				ui.For(matches, func(option string) string { return option }, func(option string) {
					sel.Item(option).Label("item " + option).Style(s.Padding(8)).Children(func() { Text(option) })
				})
				ui.Show(func() bool { return len(matches()) == 0 }, func() { Text("No matches") })
			})
		}, 320, 320)
		if err := tt.Click("size"); err != nil {
			t.Fatal(err)
		}
		search, ok := tt.Find("Search sizes")
		if !ok {
			t.Fatal("search input missing")
		}
		first, ok := tt.Find("item S")
		if !ok || first.Y <= search.Y+search.H {
			t.Fatal("missing spacing below search input")
		}
		tt.Type("l")
		if query.Peek() != "l" || !tt.HasText("item L") || tt.HasText("item M") || selected.Peek() != "M" || changed {
			t.Fatalf("search did not filter independently: query=%q selected=%q changed=%t", query.Peek(), selected.Peek(), changed)
		}
		if err := tt.Click("item L"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != "L" || !changed || tt.HasText("Search sizes") {
			t.Fatal("filtered selection did not choose and close")
		}
		query.Set("missing")
		_ = tt.Click("size")
		if !tt.HasText("No matches") {
			t.Fatal("empty results message missing")
		}
		tt.Key(0, ui.KeyEnter)
		if selected.Peek() != "L" {
			t.Fatal("empty results changed selection")
		}
		tt.Key(0, ui.KeyEscape)
		if tt.HasText("Search sizes") {
			t.Fatal("Escape from search did not close")
		}
	}
}

func TestSelectSearchKeyboard(t *testing.T) {
	selected, query := ui.NewSignal("M"), ui.NewSignal("")
	tt := ui.NewTester(func() {
		sel := Select(selected)
		sel.Trigger.Label("size").Children(func() { ui.Text(selected) })
		sel.Popup(func(panel ui.Element) {
			panel.Style(s.MinWidth(200))
			sel.SearchField(query).Label("Search sizes")
			matches := func() []string {
				var out []string
				for _, option := range []string{"S", "M", "L"} {
					if strings.Contains(strings.ToLower(option), strings.ToLower(query.Get())) {
						out = append(out, option)
					}
				}
				return out
			}
			ui.For(matches, func(option string) string { return option }, func(option string) {
				sel.Item(option).Children(func() { Text(option) })
			})
		})
	}, 320, 320)
	_ = tt.Click("size")
	tt.Type("l")
	tt.Key(0, ui.KeyDown) // Move from the input to the filtered options with MyGo.
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "L" || tt.HasText("Search sizes") {
		t.Fatal("keyboard did not choose the filtered result")
	}
}

func TestSelectKeyboard(t *testing.T) {
	selected := ui.NewSignal("M")
	options := []string{"S", "M", "L"}
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		buildSelect(selected, options)
	}, 300, 300)
	if err := tt.Click("size"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "L" {
		t.Errorf("Down+Enter chose %q, want L", selected.Peek())
	}
	// Escape closes an open popup.
	if err := tt.Click("size"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("item S") {
		t.Error("Escape did not close the popup")
	}
}

// TestSelectWheelScrollsPastHighlight checks that a long popup stays where the
// wheel leaves it while the pointer is over it, and that keyboard navigation
// still reveals the option it highlights.
func TestSelectWheelScrollsPastHighlight(t *testing.T) {
	options := make([]string, 60)
	for i := range options {
		options[i] = fmt.Sprintf("Option %02d", i)
	}
	selected := ui.NewSignal(options[0])
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		sel := Select(selected)
		sel.Trigger.Label("size").Children(func() { ui.Text("Size").Style(s.SingleLine(true)) })
		sel.Popup(func(panel ui.Element) {
			ScrollView(ScrollViewOptions{}).Style(s.MaxHeight(200)).Children(func() {
				for _, opt := range options {
					sel.Item(opt).Children(func() { ui.Text(opt).Style(s.SingleLine(true)) })
				}
			})
		})
	}, 400, 600)
	if err := tt.Click("size"); err != nil {
		t.Fatal(err)
	}
	first, ok := tt.Find("Option 00")
	if !ok {
		t.Fatalf("popup did not open: %q", tt.Texts())
	}
	x, y := first.X+first.W/2, first.Y+first.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	for range 30 {
		tt.Scroll(ui.Point{X: x, Y: y}, 0, 120)
	}
	if last, ok := tt.Find("Option 59"); !ok || last.Y+last.H > first.Y+200 {
		t.Fatalf("wheel did not keep the popup scrolled to the end: last=%v first=%v", last, first)
	}
	// The highlight follows the pointer over the options the wheel brings
	// under it; the keys go on from there and scroll to what they highlight.
	tt.Key(0, ui.KeyHome)
	if next, ok := tt.Find("Option 00"); !ok || next.Y < first.Y-next.H || next.Y > first.Y+200 {
		t.Errorf("Home highlighted an option out of view: %v; first was %v", next, first)
	}
}
