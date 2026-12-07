package components

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestTreeDisclosureAndAppearance(t *testing.T) {
	for _, virtual := range []bool{false, true} {
		for _, dark := range []bool{false, true} {
			for _, disabled := range []bool{false, true} {
				t.Run(fmt.Sprintf("virtual=%v/dark=%v/disabled=%v", virtual, dark, disabled), func(t *testing.T) {
					open, selected := ui.NewSignal(false), ui.NewSignal("")
					var state TreeVirtualizedState[string]
					state.List.Selected = ui.NewSignal(-1)
					tt := ui.NewTester(func() {
						c := ui.Current()
						c.SetTheme(theme.Palette(dark))
						original := c.Theme()
						ui.Column().Disabled(disabled).Children(func() {
							if virtual {
								TreeVirtualized(&state, []string{"Folder", "Leaf"}, func(name string) []string {
									if name == "Folder" {
										return []string{"Child"}
									}
									return nil
								}, func(name string) {
									if c.Theme() != original {
										t.Error("row theme leaked")
									}
									Text(name)
								}).Style(s.Width(240), s.Height(160))
							} else {
								Tree(func() {
									TreeItem("Folder", open, func() bool { return selected.Get() == "Folder" }, func() {
										if c.Theme() != original {
											t.Error("child theme leaked")
										}
										TreeItem("Child", nil, func() bool { return selected.Get() == "Child" }, nil)
									}).OnClick(func() {
										selected.Set("Folder")
									})
									TreeItem("Leaf", nil, false, nil)
								}).Style(s.Width(240))
							}
						})
						if c.Theme() != original {
							t.Error("tree theme leaked")
						}
					}, 260, 200)
					pause := func() {
						tt.Advance(200 * time.Millisecond)
						tt.Frame()
					}
					click := func(label string) {
						t.Helper()
						if err := tt.Click(label); err != nil {
							t.Fatal(err)
						}
					}
					double := func(label string) {
						t.Helper()
						r, ok := tt.Find(label)
						if !ok {
							t.Fatalf("missing %q", label)
						}
						p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
						tt.ClickAt(p)
						tt.ClickCount(p, 2)
					}
					checkHover := func() {
						t.Helper()
						tt.MoveTo(ui.Point{X: 259, Y: 199})
						pause()
						before := bytes.Clone(tt.Image().Pix)
						r, _ := tt.Find("Folder")
						tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
						if !bytes.Equal(before, tt.Image().Pix) {
							t.Fatal("hover changed tree appearance")
						}
					}
					checkHover()
					click("Folder")
					if tt.HasText("Child") {
						t.Fatal("single row click expanded branch")
					}
					tt.ClickCount(ui.Point{X: 120, Y: 14}, 2)
					if tt.HasText("Child") == disabled {
						t.Fatal("double click expansion mismatch")
					}
					checkHover()
					if disabled {
						r, _ := tt.Find("Folder")
						tt.ClickAt(ui.Point{X: 12, Y: r.Y + r.H/2})
						tt.Key(0, ui.KeyRight)
						if tt.HasText("Child") {
							t.Fatal("disabled arrow or keyboard expanded branch")
						}
						if selected.Peek() != "" || state.List.Selected.Peek() != -1 {
							t.Fatal("disabled tree changed selection")
						}
						return
					}
					if virtual && state.List.Selected.Peek() != 0 || !virtual && selected.Peek() != "Folder" {
						t.Fatal("row click did not select")
					}
					r, _ := tt.Find("Folder")
					palette := theme.LightPalette()
					if dark {
						palette = theme.DarkPalette()
					}
					pixel := tt.Image().RGBAAt(220, int(r.Y+r.H/2))
					want := palette.Text.Alpha(.1).Over(palette.Background)
					delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
					if delta(pixel.R, want.R) > 1 || delta(pixel.G, want.G) > 1 || delta(pixel.B, want.B) > 1 {
						t.Fatalf("selection = %v, want %v", pixel, want)
					}
					// The arrow is independently clickable and must not require a double click.
					tt.ClickAt(ui.Point{X: 12, Y: r.Y + r.H/2})
					if tt.HasText("Child") {
						t.Fatal("arrow did not collapse")
					}
					pause()
					tt.ClickAt(ui.Point{X: 12, Y: r.Y + r.H/2})
					if !tt.HasText("Child") {
						t.Fatal("arrow did not expand")
					}
					pause()
					double("Folder")
					if tt.HasText("Child") {
						t.Fatal("double click did not collapse")
					}
					tt.Key(0, ui.KeyRight)
					if !tt.HasText("Child") {
						t.Fatal("Right did not expand")
					}
					tt.Key(0, ui.KeyLeft)
					if tt.HasText("Child") {
						t.Fatal("Left did not collapse")
					}
					double("Leaf")
					if tt.HasText("Child") || state.Open != nil && state.Open.Has("Leaf") {
						t.Fatal("leaf double click changed expansion")
					}
				})
			}
		}
	}
}

func TestTreeItemWithLeading(t *testing.T) {
	open, arrow := ui.NewSignal(true), float32(0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		arrow = c.Theme().Space(4)
		Tree(func() {
			TreeItemWithLeading("Folder", open, false, func(size float32) {
				ui.Box().Style(s.Width(size), s.Height(size)).Label("mark")
			}, func() { TreeItem("Child", nil, false, nil) })
		}).Style(s.Width(240))
	}, 260, 200)
	folder, _ := tt.Find("Folder")
	mark, ok := tt.Find("mark")
	if !ok || !tt.HasText("Child") {
		t.Fatal("missing leading mark or children")
	}
	// The mark follows the disclosure arrow inside its row.
	if mark.X < folder.X+arrow || mark.X+mark.W > folder.X+folder.W || mark.Y < folder.Y || mark.Y+mark.H > folder.Y+folder.H {
		t.Fatalf("mark %v outside row %v after its arrow", mark, folder)
	}
}

func TestTreeVirtualizedBuildsOnlyVisibleRows(t *testing.T) {
	var state TreeVirtualizedState[int]
	selected, built := ui.NewSignal(0), 0
	state.List.Selected = selected
	state.Open = ui.NewSet[int]()
	state.Open.Add(-1)
	items := make([]int, 10000)
	for i := range items {
		items[i] = i
	}
	tt := ui.NewTester(func() {
		TreeVirtualized(&state, []int{-1}, func(item int) []int {
			if item == -1 {
				return items
			}
			return nil
		}, func(item int) {
			built++
			ui.Textf("Item %d", item)
		}).Style(s.Width(240), s.Height(160))
	}, 260, 200)
	if built >= 1000 {
		t.Fatalf("built %d rows", built)
	}
	if err := tt.Click("Item 0"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	if selected.Peek() != 10000 || !tt.HasText("Item 9999") {
		t.Fatal("End did not reveal last row")
	}
	tt.Key(0, ui.KeyLeft)
	if selected.Peek() != 0 || !tt.HasText("Item -1") {
		t.Fatal("Left did not select parent")
	}
	tt.Key(0, ui.KeyLeft)
	if state.Open.Has(-1) || state.Rows() != 1 {
		t.Fatal("Left did not collapse parent")
	}
}
