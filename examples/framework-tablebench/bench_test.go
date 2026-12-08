// Package tablebench measures Onevra's virtualized table and list at
// thousands of rows. It holds only tests and benchmarks.
package tablebench

import (
	"fmt"
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

var sizes = []int{1_000, 10_000, 100_000}

var columns = []ui.TableColumn{
	{Title: "Night", Width: 160},
	{Title: "Start", Width: 120},
	{Title: "Events", Width: 90},
	{Title: "Lowest SpO2", Width: 120},
}

func tableTester(rows int, built *int) (*ui.Tester, *components.TableVirtualizedState) {
	state := &components.TableVirtualizedState{}
	state.List.Selected = ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			components.TableVirtualized(state, columns, rows, func(row, col int) {
				if built != nil && col == 0 {
					*built++
				}
				components.Text(fmt.Sprintf("r%d c%d", row, col))
			}).Style(s.Grow(1))
		})
	}, 640, 480)
	tt.Frame()
	return tt, state
}

func listTester(rows int, built *int) (*ui.Tester, *components.ListState) {
	state := &components.ListState{}
	state.Selected = ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			components.List(state, rows, func(row int) {
				if built != nil {
					*built++
				}
				components.Text(fmt.Sprintf("event %d", row))
			}).Style(s.Grow(1))
		})
	}, 640, 480)
	tt.Frame()
	return tt, state
}

// BenchmarkTable measures one frame (build, layout, CPU paint) of Onevra's
// virtualized table at rest, while the wheel scrolls it, and after jumping
// to a far row.
func BenchmarkTable(b *testing.B) {
	for _, n := range sizes {
		b.Run(fmt.Sprintf("%d rows/first frame", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				tableTester(n, nil)
			}
		})
		b.Run(fmt.Sprintf("%d rows/steady frame", n), func(b *testing.B) {
			tt, _ := tableTester(n, nil)
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
		b.Run(fmt.Sprintf("%d rows/wheel scroll", n), func(b *testing.B) {
			tt, _ := tableTester(n, nil)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				tt.Scroll(ui.Point{X: 300, Y: 240}, 0, 40+float32(i%7))
				tt.Frame()
			}
		})
		b.Run(fmt.Sprintf("%d rows/jump to middle", n), func(b *testing.B) {
			tt, state := tableTester(n, nil)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				state.List.ScrollTo(n/2+i%50, s.Start)
				tt.Frame()
			}
		})
	}
}

// BenchmarkList is BenchmarkTable for Onevra's list.
func BenchmarkList(b *testing.B) {
	for _, n := range sizes {
		b.Run(fmt.Sprintf("%d rows/first frame", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				listTester(n, nil)
			}
		})
		b.Run(fmt.Sprintf("%d rows/steady frame", n), func(b *testing.B) {
			tt, _ := listTester(n, nil)
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
		b.Run(fmt.Sprintf("%d rows/wheel scroll", n), func(b *testing.B) {
			tt, _ := listTester(n, nil)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				tt.Scroll(ui.Point{X: 300, Y: 240}, 0, 40+float32(i%7))
				tt.Frame()
			}
		})
		b.Run(fmt.Sprintf("%d rows/jump to middle", n), func(b *testing.B) {
			tt, state := listTester(n, nil)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				state.ScrollTo(n/2+i%50, s.Start)
				tt.Frame()
			}
		})
	}
}
