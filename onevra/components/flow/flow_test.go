package flow

import (
	"math"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func sample() Data {
	card := func(title string) func() {
		return func() { Card(CardOptions{Title: title, Description: title + " details"}) }
	}
	return Data{
		Nodes: []Node{
			{ID: "plan", Label: "Plan", Content: card("Plan")},
			{ID: "build", Label: "Build", Content: card("Build")},
			{ID: "test", Label: "Test", Content: card("Test")},
			{ID: "ship", Label: "Ship", Muted: true, Content: card("Ship")},
			{ID: "fixed", Label: "Fixed", Width: 90, Height: 40},
		},
		Edges: []Edge{
			{Source: "plan", Target: "build"},
			{Source: "plan", Target: "test", Dashed: true, Label: "depends on"},
			{Source: "build", Target: "ship"},
			{Source: "test", Target: "ship"},
			{Source: "ship", Target: "ship"},
			{Source: "ship", Target: "missing"},
		},
	}
}

type harness struct {
	tt               *ui.Tester
	state            State
	data             Data
	opts             Options
	selected, opened []string
	// changed makes the view read data and opts again.
	changed *ui.Signal[int]
}

// update tells the view that data or opts changed.
func (h *harness) update() { h.changed.Set(h.changed.Peek() + 1) }

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{data: sample(), changed: ui.NewSignal(0)}
	h.opts = Options{
		Label:  "Pipeline",
		Select: func(id string) { h.selected = append(h.selected, id); h.opts.Selected = id; h.update() },
		Open:   func(id string) { h.opened = append(h.opened, id) },
	}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		View(&h.state, func() Data { h.changed.Get(); return h.data }, func() Options { h.changed.Get(); return h.opts })
	}, 900, 700)
	h.tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.settle()
	if !h.state.Ready() {
		t.Fatal("diagram did not become ready")
	}
	return h
}

// settle builds a frame for changed data and lets measurement and motion
// finish.
func (h *harness) settle() {
	h.tt.Frame()
	for range 4 {
		h.tt.Advance(20 * time.Millisecond)
	}
}

func TestViewMeasuresAndLaysOut(t *testing.T) {
	h := newHarness(t)
	v := &h.state.view
	if len(v.nodes) != 5 || len(v.edges) != 4 {
		t.Fatalf("view kept %d nodes and %d edges", len(v.nodes), len(v.edges))
	}
	for _, n := range v.nodes {
		if !n.measured {
			t.Fatalf("node %s is unmeasured", n.id)
		}
	}
	if n := v.nodes[v.index["plan"]]; n.width != 240 || n.height <= 0 {
		t.Fatalf("card measured %vx%v", n.width, n.height)
	}
	if n := v.nodes[v.index["fixed"]]; n.width != 90 || n.height != 40 {
		t.Fatalf("fixed node measured %vx%v", n.width, n.height)
	}
	_, planY, _ := h.state.Position("plan")
	_, buildY, _ := h.state.Position("build")
	_, shipY, _ := h.state.Position("ship")
	if !(planY < buildY && buildY < shipY) {
		t.Fatalf("ranks at %v, %v, %v", planY, buildY, shipY)
	}
	if _, _, ok := h.state.Position("missing"); ok {
		t.Fatal("unknown node is laid out")
	}
	// The fitted diagram shows whole, at no more than its natural size.
	if z := h.state.Zoom(); z <= 0 || z > 1 {
		t.Fatalf("fitted zoom %v", z)
	}
	r, ok := h.tt.Find("Plan")
	if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > 900 || r.Y+r.H > 700 {
		t.Fatalf("plan shows at %v", r)
	}
	if _, ok := h.tt.Find("Pipeline"); !ok {
		t.Fatal("diagram has no accessible label")
	}
	if w := h.tt.OwnedWrites(); len(w) > 0 {
		t.Fatalf("view wrote signals while building: %v", w)
	}
}

func TestCardSlots(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		Card(CardOptions{
			Title:    "Replaced title",
			Header:   func() { components.Text("Status") },
			Leading:  func() { components.Text("Icon") },
			Body:     func() { components.Text("Custom body") },
			Trailing: func() { components.Text("Badge") },
			Footer:   func() { components.Text("Counts") },
		})
	}, 400, 300)
	tt.Frame()
	if _, ok := tt.Find("Replaced title"); ok {
		t.Fatal("title shows beside a body slot")
	}
	var boxes []ui.Rect
	for _, s := range []string{"Status", "Icon", "Custom body", "Badge", "Counts"} {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("slot %q does not show", s)
		}
		boxes = append(boxes, r)
	}
	if !(boxes[0].Y < boxes[2].Y && boxes[2].Y < boxes[4].Y) || !(boxes[1].X < boxes[2].X && boxes[2].X < boxes[3].X) {
		t.Fatalf("slots out of place: %v", boxes)
	}
}

func TestViewSelectsAndOpens(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Build"); err != nil {
		t.Fatal(err)
	}
	h.settle()
	if len(h.selected) != 1 || h.selected[0] != "build" {
		t.Fatalf("selected %v", h.selected)
	}
	if !h.state.emphasized(h.state.edges[0]) || h.state.emphasized(h.state.edges[1]) {
		t.Fatal("selection does not emphasize its edges alone")
	}
	r, _ := h.tt.Find("Test")
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	h.tt.ClickAt(at)
	h.tt.ClickCount(at, 2)
	h.settle()
	if len(h.opened) != 1 || h.opened[0] != "test" {
		t.Fatalf("opened %v", h.opened)
	}
	// Clicking empty space clears the selection without opening anything.
	h.tt.ClickAt(ui.Point{X: 4, Y: 690})
	h.settle()
	if last := h.selected[len(h.selected)-1]; last != "" || len(h.opened) != 1 {
		t.Fatalf("empty click selected %q and opened %v", last, h.opened)
	}
}

func TestViewPansAndZooms(t *testing.T) {
	h := newHarness(t)
	v := &h.state.view
	before := v.shown()
	h.tt.Press(ui.Point{X: 4, Y: 690}, 0)
	h.tt.MoveTo(ui.Point{X: 40, Y: 650})
	h.tt.MoveTo(ui.Point{X: 64, Y: 640})
	h.tt.Release(ui.Point{X: 64, Y: 640})
	h.settle()
	if v.shown().x-before.x != 60 || v.shown().y-before.y != -50 {
		t.Fatalf("pan moved the camera from %v to %v", before, v.shown())
	}
	if len(h.selected) != 0 {
		t.Fatal("panning selected")
	}
	zoom := h.state.Zoom()
	h.state.ZoomIn()
	h.settle()
	if h.state.Zoom() <= zoom {
		t.Fatal("zoom in did not zoom")
	}
	h.state.Fit()
	h.settle()
	if h.state.Zoom() != zoom || v.userMoved {
		t.Fatalf("fit zoom %v, want %v", h.state.Zoom(), zoom)
	}
}

func TestViewRelaysOutWhenDataChanges(t *testing.T) {
	h := newHarness(t)
	h.data.Nodes = append(h.data.Nodes, Node{ID: "docs", Label: "Docs", Content: func() { Card(CardOptions{Title: "Docs"}) }})
	h.data.Edges = append(h.data.Edges, Edge{Source: "ship", Target: "docs"})
	h.update()
	h.settle()
	_, shipY, _ := h.state.Position("ship")
	_, docsY, ok := h.state.Position("docs")
	if !ok || docsY <= shipY {
		t.Fatalf("new node at %v below %v", docsY, shipY)
	}
	if !h.state.view.nodes[h.state.index["docs"]].measured {
		t.Fatal("new node is unmeasured")
	}
	// Content that grows is measured and laid out again.
	h.data.Nodes[0].Content = func() { Card(CardOptions{Width: 320, Title: "Plan"}) }
	h.update()
	h.settle()
	if n := h.state.view.nodes[0]; n.width != 320 {
		t.Fatalf("resized card measured %v wide", n.width)
	}
	if x, _, _ := h.state.Position("plan"); h.state.view.result.width < float64(x)+320 {
		t.Fatal("layout did not follow the resized card")
	}
	h.data = Data{}
	h.opts.EmptyText = "Nothing planned"
	h.update()
	h.settle()
	if !h.tt.HasText("Nothing planned") {
		t.Fatal("empty state is missing")
	}
}

// settled reports whether v shows its camera, which the shown camera holds
// as float32s.
func settled(v *view) bool {
	c := v.camera
	return v.shown() == camera{float64(float32(c.x)), float64(float32(c.y)), float64(float32(c.zoom))}
}

func TestViewShownAgainKeepsLayout(t *testing.T) {
	var state State
	data := sample()
	shown, collapsed := ui.NewSignal(true), false
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Show(shown, func() {
			View(&state, func() Data { return data }, func() Options { return Options{Label: "Pipeline"} })
		})
	}, 900, 700)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	camera := state.view.camera
	if !state.Ready() {
		t.Fatal("diagram did not become ready")
	}
	shown.Set(false)
	tt.Frame()
	shown.Set(true)
	tt.Frame()
	for _, n := range state.view.nodes {
		collapsed = collapsed || (state.view.ready && n.width == 0)
	}
	if collapsed || state.view.camera != camera || !settled(&state.view) {
		t.Fatalf("diagram shown again moved: collapsed %v, camera %+v from %+v", collapsed, state.view.camera, camera)
	}
}

func TestViewPlacesSettlingContentAtOnce(t *testing.T) {
	var state State
	data := sample()
	changed := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply()
		View(&state, func() Data { changed.Get(); return data }, func() Options { return Options{Label: "Pipeline"} })
	}, 900, 700)
	tt.Frame()
	v := &state.view
	moved := func() bool {
		for i, n := range v.nodes {
			x, y, _ := state.Position(n.id)
			nx, ny := v.nodePos(i)
			if math.Abs(nx-float64(x)) > .01 || math.Abs(ny-float64(y)) > .01 {
				return true
			}
		}
		return !settled(v)
	}
	// Content that settles to a new size places the diagram at once.
	data.Nodes[0].Content = func() { Card(CardOptions{Width: 320, Title: "Plan"}) }
	changed.Set(1)
	tt.Frame()
	if moved() {
		t.Fatal("resized content animated the layout")
	}
	// A new topology still moves the nodes.
	data.Nodes = append(data.Nodes, Node{ID: "docs", Label: "Docs", Width: 120, Height: 40})
	data.Edges = append(data.Edges, Edge{Source: "plan", Target: "docs"})
	changed.Set(2)
	tt.Frame()
	if !moved() {
		t.Fatal("new topology did not animate")
	}
}
