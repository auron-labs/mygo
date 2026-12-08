package components

import (
	"fmt"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestCollectionsPreserveRootBackground(t *testing.T) {
	for _, name := range []string{"List", "Tree", "TreeVirtualized"} {
		for _, dark := range []bool{false, true} {
			for _, background := range []s.Color{s.Transparent, s.Hex("#473b8c")} {
				t.Run(fmt.Sprintf("%s/%v/%v", name, dark, background), func(t *testing.T) {
					selected, open := ui.NewSignal(0), ui.NewSignal(true)
					list := ListState{Selected: selected}
					tree := TreeVirtualizedState[int]{Open: ui.NewSet[int]()}
					tree.Open.Add(-1)
					items := make([]int, 10000)
					for i := range items {
						items[i] = i
					}
					tt := ui.NewTester(func() {
						c := ui.Current()
						c.SetTheme(theme.Palette(dark))
						original := c.Theme()
						c.Root().Style(s.Background(background))
						switch name {
						case "List":
							List(&list, len(items), func(i int) {
								if c.Theme() != original {
									t.Error("row changed the theme")
								}
								ui.Textf("Item %d", i).Style(s.Padding(8))
							}).Style(s.Width(200), s.Height(160))
						case "Tree":
							Tree(func() {
								TreeItem("Folder", open, true, func() {
									TreeItem("Child", nil, false, nil)
								})
							}).Style(s.Width(200))
						case "TreeVirtualized":
							TreeVirtualized(&tree, []int{-1}, func(i int) []int {
								if i == -1 {
									return items
								}
								return nil
							}, func(i int) { ui.Textf("Item %d", i) }).Style(s.Width(200), s.Height(160))
						}
						if c.Theme() != original {
							t.Error("component changed the theme")
						}
					}, 260, 240)
					assertBackground := func() {
						t.Helper()
						got := tt.Image().RGBAAt(250, 230)
						if got.A != background.A {
							t.Fatalf("root alpha = %d, want %d", got.A, background.A)
						}
						if background.A == 255 && (got.R != background.R || got.G != background.G || got.B != background.B) {
							t.Fatalf("root background = %v, want %v", got, background)
						}
					}
					assertBackground()
					switch name {
					case "List":
						list.ScrollToEnd()
					case "TreeVirtualized":
						tree.List.ScrollToEnd()
					case "Tree":
						open.Set(false)
					}
					tt.Frame()
					assertBackground()
					if name != "Tree" && !tt.HasText("Item 9999") {
						t.Fatal("scroll did not build late rows at the end")
					}
				})
			}
		}
	}
}
