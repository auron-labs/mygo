package treemap

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

var sample = []Node{
	{ID: "work", Label: "work", Children: []Node{
		{ID: "work/app", Label: "app", Children: []Node{
			{ID: "work/app/target", Label: "draft", Caption: "Reclaimable", Value: 960, Measure: 2},
			{ID: "work/app/web", Label: "web", Value: 80, Measure: 10},
		}},
		{ID: "work/kit", Label: "kit", Value: 750, Measure: -4},
	}},
	{ID: "cache", Label: "cache", Value: 1100, Children: []Node{
		{ID: "cache/mise", Label: "mise", Value: 400, Measure: 1},
	}},
	{ID: "local", Label: "local", Value: 900, Measure: 6},
	{ID: "empty", Label: "empty"},
}

func TestSquarify(t *testing.T) {
	values := []float64{6, 6, 4, 3, 2, 2, 1}
	r := ui.Rect{X: 10, Y: 20, W: 600, H: 400}
	rects := squarify(values, r)
	total := 24.0
	for i, got := range rects {
		want := values[i] / total * float64(r.W*r.H)
		if area := float64(got.W * got.H); math.Abs(area-want) > want*1e-3 {
			t.Fatalf("rect %d area %g, want %g", i, area, want)
		}
		if got.X < r.X-1e-3 || got.Y < r.Y-1e-3 || got.X+got.W > r.X+r.W+1e-3 || got.Y+got.H > r.Y+r.H+1e-3 {
			t.Fatalf("rect %d %+v outside %+v", i, got, r)
		}
		if ratio := max(got.W/got.H, got.H/got.W); ratio > 3 {
			t.Fatalf("rect %d aspect ratio %g", i, ratio)
		}
	}
}

func TestSizesMeasuresAndPath(t *testing.T) {
	var v view
	v.sizes, v.measures = make(map[*Node]float64), make(map[*Node]float64)
	if got := v.size(&sample[0]); got != 1790 {
		t.Fatalf("branch size %g, want the children's total", got)
	}
	if got, free := v.size(&sample[1]), v.free(&sample[1]); got != 1100 || free != 700 {
		t.Fatalf("larger branch value: size %g, free %g", got, free)
	}
	if order := v.order(sample, 0); len(order) != 3 || order[0] != 0 || order[2] != 2 {
		t.Fatalf("order %v", order)
	}
	if got, want := v.measure(&sample[0].Children[0]), (2*960+10*80)/1040.0; math.Abs(got-want) > 1e-9 {
		t.Fatalf("branch measure %g, want the size-weighted mean %g", got, want)
	}
	if got := v.leafRange(sample); got != [2]float64{-4, 10} {
		t.Fatalf("leaf range %v", got)
	}
	path := Path(sample, "work/app/web")
	if len(path) != 3 || path[0].ID != "work" || path[2].Label != "web" {
		t.Fatalf("path %+v", path)
	}
	if Path(sample, "missing") != nil || Path(sample, "") != nil {
		t.Fatal("missing nodes have no path")
	}
}

// tester shows sample in a 600×400 view at scale, without its header.
func tester(state *State, data *ui.Signal[[]Node], opts Options, scale float32) (*ui.Tester, func(id string) ui.Point) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(600), s.Height(400), s.Scale(scale), s.Origin(0, 0)).Children(func() {
			View(state, data, opts)
		})
	}, 600*scale, 400*scale)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	at := func(id string) ui.Point {
		for _, tl := range state.tiles {
			if tl.id == id {
				return ui.Point{X: (tl.rect.X + tl.rect.W/2) * scale, Y: (tl.rect.Y + tl.rect.H/2) * scale}
			}
		}
		return ui.Point{X: -1, Y: -1}
	}
	return tt, at
}

func newData(nodes []Node) *ui.Signal[[]Node] { return ui.NewSignalFunc(nodes, nil) }

func TestPointerDrilling(t *testing.T) {
	for _, scale := range []float32{1, 1.5} {
		state, data := State{}, newData(sample)
		var opened []string
		tt, at := tester(&state, data, Options{Label: "Usage", HideHeader: true, Open: func(id string) { opened = append(opened, id) }}, scale)
		pos := at("work/app/target")
		if pos.X < 0 {
			t.Fatalf("scale %g: no nested tile for target", scale)
		}
		// Clicks drill one level at a time into the shown level's tile.
		for _, want := range []string{"work", "work/app"} {
			tt.ClickAt(pos)
			if state.Root.Peek() != want {
				t.Fatalf("scale %g: click drilled to %q, want %q", scale, state.Root.Peek(), want)
			}
			tt.Frame()
			pos = at("work/app/target")
		}
		for _, tl := range state.tiles {
			if tl.id == "work" || tl.id == "cache" {
				t.Fatalf("scale %g: drilled view still tiles %q", scale, tl.id)
			}
		}
		tt.MoveTo(pos)
		if !tt.HasText("work / app") || !tt.HasText("960 · 92%") {
			t.Fatalf("scale %g: tip lacks the path or share: %q", scale, tt.Texts())
		}
		tt.ClickAt(pos)
		if len(opened) != 1 || opened[0] != "work/app/target" || state.Active.Peek() != "work/app/target" {
			t.Fatalf("scale %g: clicking a leaf opened %v, active %q", scale, opened, state.Active.Peek())
		}
		tt.Key(0, ui.KeyEscape)
		if state.Root.Peek() != "work" || state.Active.Peek() != "work/app" {
			t.Fatalf("scale %g: Escape left root %q, active %q", scale, state.Root.Peek(), state.Active.Peek())
		}
		tt.Key(0, ui.KeyBackspace)
		if state.Root.Peek() != "" || state.Active.Peek() != "work" {
			t.Fatalf("scale %g: Backspace left root %q, active %q", scale, state.Root.Peek(), state.Active.Peek())
		}
	}
}

func TestCanceledPressDrillsNothing(t *testing.T) {
	state, data := State{}, newData(sample)
	tt, at := tester(&state, data, Options{Label: "Usage", HideHeader: true}, 1)
	tt.Press(at("work/app/target"), 0)
	tt.CancelPress()
	tt.Frame()
	if state.Root.Peek() != "" {
		t.Fatalf("canceled press drilled to %q", state.Root.Peek())
	}
}

func TestKeyboard(t *testing.T) {
	state, data := State{}, newData(sample)
	tt, _ := tester(&state, data, Options{Label: "Usage", HideHeader: true, MeasureLabel: "Growth"}, 1)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	if state.Active.Peek() != "work" {
		t.Fatalf("Home chose %q", state.Active.Peek())
	}
	tt.Key(0, ui.KeyRight)
	right := state.Active.Peek()
	if right == "work" || right == "" {
		t.Fatal("Right stayed on the largest tile")
	}
	tt.Key(0, ui.KeyLeft)
	if state.Active.Peek() != "work" {
		t.Fatalf("Left went to %q", state.Active.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if state.Active.Peek() != "work" {
		t.Fatal("Left passed the edge")
	}
	tt.Key(0, ui.KeyEnd)
	if state.Active.Peek() != "local" {
		t.Fatalf("End chose %q", state.Active.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	if state.Root.Peek() != "work" || state.Active.Peek() != "work/app" {
		t.Fatalf("Enter drilled to %q, active %q", state.Root.Peek(), state.Active.Peek())
	}
	announced := tt.Announcements()
	if len(announced) == 0 || !strings.Contains(announced[len(announced)-1], "Growth: ") {
		t.Fatalf("announcements lack the measure: %q", announced)
	}
	tt.Key(0, ui.KeySpace)
	if state.Root.Peek() != "work/app" || state.Active.Peek() != "work/app/target" {
		t.Fatalf("Space drilled to %q, active %q", state.Root.Peek(), state.Active.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	if state.Root.Peek() != "" || state.Active.Peek() != "" {
		t.Fatalf("Escape left root %q, active %q", state.Root.Peek(), state.Active.Peek())
	}
}

func TestTooltip(t *testing.T) {
	state, data := State{}, newData(sample)
	tt, at := tester(&state, data, Options{Label: "Usage", HideHeader: true}, 1)
	pos := at("local")
	tt.MoveTo(pos)
	r, ok := tt.Find("local")
	if !ok || (r.X < pos.X && r.X+r.W > pos.X) || !tt.HasText("900 · 24%") {
		t.Fatalf("tooltip is not beside the pointer: %+v %q", r, tt.Texts())
	}
	tt.MoveTo(ui.Point{X: pos.X, Y: 900})
	if tt.HasText("900 · 24%") {
		t.Fatal("tooltip stayed after the pointer left")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if !tt.HasText("900 · 24%") {
		t.Fatal("keyboard choice has no tooltip")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("900 · 24%") {
		t.Fatal("tooltip stayed without an active tile")
	}
}

func TestContextMenu(t *testing.T) {
	state, data := State{}, newData(sample)
	var chosen []string
	opts := Options{Label: "Usage", HideHeader: true, Menu: func(id string) func(m *ui.Menu) {
		if id == "local" {
			return nil
		}
		return func(m *ui.Menu) {
			m.Item("Reveal " + id).OnClick(func() {
				chosen = append(chosen, id)
			})
		}
	}}
	tt, at := tester(&state, data, opts, 1)
	pos := at("work/app/target")
	tt.RightClickAt(pos)
	if menu := tt.Menu(); len(menu) != 1 || menu[0] != "Reveal work/app/target" {
		t.Fatalf("right-click opened %q", menu)
	}
	tt.MoveTo(ui.Point{X: pos.X + 400, Y: pos.Y})
	if err := tt.ChooseMenuItem("Reveal work/app/target"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(chosen) != 1 || chosen[0] != "work/app/target" || state.Root.Peek() != "" || state.Active.Peek() != "" {
		t.Fatalf("chose %v, root %q, active %q", chosen, state.Root.Peek(), state.Active.Peek())
	}
	tt.RightClickAt(at("local"))
	if menu := tt.Menu(); menu != nil {
		t.Fatalf("a node without a menu opened %q", menu)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(ui.Shift, ui.KeyF10)
	if menu := tt.Menu(); len(menu) != 1 || menu[0] != "Reveal work" {
		t.Fatalf("the menu key opened %q", menu)
	}
}

func TestBreadcrumbs(t *testing.T) {
	state, data := State{Root: ui.NewSignal("work/app")}, newData(sample)
	tt, _ := tester(&state, data, Options{Label: "Usage"}, 1)
	if err := tt.Click("work"); err != nil {
		t.Fatal(err)
	}
	if state.Root.Peek() != "work" || state.Active.Peek() != "work/app" {
		t.Fatalf("crumb left root %q, active %q", state.Root.Peek(), state.Active.Peek())
	}
	if !tt.HasText("1790") {
		t.Fatal("header lacks the shown level's total")
	}
}

func TestTransitions(t *testing.T) {
	state, data := State{}, newData(sample)
	tt, at := tester(&state, data, Options{Label: "Usage", HideHeader: true, AnimationDuration: 40 * time.Millisecond}, 1)
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()
	tt.ClickAt(at("work"))
	tt.Frame()
	if !state.zooming || !state.zoomIn || state.zoomRoot != "work" {
		t.Fatal("drilling did not zoom")
	}
	// The branch grows from its tile to the whole view, carrying its old
	// contents as the new level fades in; corners follow each tile's size.
	frame := func(e float32, id string, old bool) zoomed {
		for _, z := range state.zoomFrame(e) {
			if z.tl.id == id && slices.ContainsFunc(state.old, func(tl tile) bool { return tl == z.tl }) == old {
				return z
			}
		}
		t.Fatalf("no zoomed tile %q", id)
		return zoomed{}
	}
	branch := state.old[slices.IndexFunc(state.old, func(tl tile) bool { return tl.id == "work" })].rect
	if z := frame(0, "work", true); !near(z.b, branch) || z.opacity != 1 {
		t.Fatalf("the branch starts at %+v, opacity %g", z.b, z.opacity)
	}
	if z := frame(1, "work", true); !near(z.b, ui.Rect{W: state.width, H: state.height}) || z.opacity != 0 {
		t.Fatalf("the branch ends at %+v, opacity %g", z.b, z.opacity)
	}
	if z := frame(0, "local", true); z.opacity != 1 {
		t.Fatal("a tile beside the branch fades instead of flying out")
	}
	if z := frame(0, "work/kit", false); z.opacity != 0 || z.b.X < branch.X-.5 || z.b.X+z.b.W > branch.X+branch.W+.5 {
		t.Fatalf("the new level does not open inside the branch: %+v, opacity %g", z.b, z.opacity)
	}
	if z := frame(.5, "work/kit", false); z.radius <= 0 || z.radius > min(z.b.W, z.b.H)/3 {
		t.Fatalf("corners do not follow the tile's size: radius %g for %+v", z.radius, z.b)
	}
	tt.Advance(100 * time.Millisecond)
	if state.zooming || tt.Animating() {
		t.Fatal("zoom did not settle")
	}

	tt.Key(0, ui.KeyEscape)
	if !state.zooming || state.zoomIn {
		t.Fatal("going up did not zoom out")
	}
	if z := frame(0, "work", false); !near(z.b, ui.Rect{W: state.width, H: state.height}) || z.opacity != 0 {
		t.Fatalf("zooming out does not shrink the branch from the whole view: %+v, opacity %g", z.b, z.opacity)
	}
	tt.Advance(100 * time.Millisecond)
	data.Set([]Node{sample[0], sample[1], {ID: "local", Label: "local", Value: 2000}})
	tt.Frame()
	if !state.morphing {
		t.Fatal("changed sizes did not morph")
	}
	tt.Advance(100 * time.Millisecond)
	if state.morphing {
		t.Fatal("morph did not settle")
	}
}

func TestEmptyAndInvalidRoot(t *testing.T) {
	var state State
	state.Root = ui.NewSignal("local")
	data := newData(sample)
	tt := ui.NewTester(func() {
		View(&state, data, Options{Height: 200, EmptyText: "Nothing"})
	}, 400, 300)
	tt.Frame()
	if state.Root.Peek() != "" {
		t.Fatalf("a leaf root was kept: %q", state.Root.Peek())
	}
	data.Set([]Node{{ID: "zero", Label: "Zero"}, {ID: "nan", Label: "NaN", Value: math.NaN()}})
	tt.Frame()
	if !tt.HasText("Nothing") {
		t.Fatal("empty text not shown")
	}
}
