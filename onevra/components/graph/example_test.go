package graph_test

import (
	"fmt"
	"time"

	"github.com/auron-labs/mygo/onevra/components/graph"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func ExampleView() {
	var state graph.State
	var opened string
	data := graph.Data{
		Nodes: []graph.Node{
			{ID: "index", Label: "Index", Openable: true},
			{ID: "ideas", Label: "Ideas", Group: "notes", Openable: true},
			{ID: "sketch", Label: "sketch.png", Group: "notes", Size: 8, Color: s.Hex("#e0b35a")},
		},
		Edges: []graph.Edge{
			{Source: "index", Target: "ideas", Style: graph.EdgeStyle{Distance: 160}},
			{Source: "ideas", Target: "sketch", Style: graph.EdgeStyle{Distance: 64, Opacity: .13}},
		},
	}
	view := func() {
		theme.Apply()
		graph.View(&state, func() graph.Data { return data }, func() graph.Options {
			return graph.Options{
				Label: "Notes graph", Height: 360,
				Open: func(id string) { opened = id },
			}
		})
	}
	// Supply view to a Onevra Shell, or run it without a window.
	tt := ui.NewTester(view, 480, 360)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	// The tester's clock stands still until the test advances it.
	tt.Advance(100 * time.Millisecond)
	fmt.Println(state.Settled(), opened == "")
	// Output: true true
}
