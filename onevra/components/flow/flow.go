// Package flow draws a directed diagram, such as a workflow, a dependency
// graph or a plan of tasks, and lays it out automatically: nodes fall into
// ranks along the edges' direction, ranks are ordered to avoid crossings
// and edges run between them as orthogonal lines. Applications build each
// node's content and own selection and what opening a node means; the view
// owns layout, routing and the camera.
package flow

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Direction is the way edges point.
type Direction uint8

const (
	// TopToBottom places sources at the top and edges pointing down.
	TopToBottom Direction = iota
	// LeftToRight places sources at the left and edges pointing right.
	LeftToRight
)

// Node is one card of the diagram. ID must be nonempty, unique and stable
// across frames; later duplicates are ignored. Label is its accessible
// name. Content builds the card; Card provides a styled default.
//
// Positive Width and Height fix the node's size; otherwise the layout
// measures what Content builds, laying the diagram out again when that
// size changes. Muted fades the node and its edges, as for skipped or
// inactive steps.
type Node struct {
	ID, Label     string
	Width, Height float32
	Muted         bool
	Content       func()
}

// Edge points from Source to Target. Edges to unknown nodes and self-loops
// are ignored; edges closing a cycle are drawn against the layout's
// direction. Label, when set, sits on the line. Zero Color and Width use
// the theme's soft line, 1.5 DIPs wide.
type Edge struct {
	Source, Target string
	Label          string
	Dashed         bool
	Color          style.Color
	Width          float32
}

// Data is borrowed for the frame and never modified by the view.
type Data struct {
	Nodes []Node
	Edges []Edge
}

// Options supplies presentation and application-owned behavior.
//
// Label is the accessible description (a node and edge count by default).
// Height sets a fixed height; zero fills the parent. NodeGap separates
// nodes within a rank (default 40) and RankGap the ranks (default 72).
//
// Selected is the application's selected node, which the view rings and
// whose edges it emphasizes. Select is called on the UI thread when a node
// is clicked or activated from the keyboard, and with "" when empty space
// is clicked; Open when a node is double-clicked. Empty replaces the view
// when there are no nodes (EmptyText, default "—", otherwise). Overlay
// builds content in the top trailing corner above the diagram, such as
// zoom controls.
type Options struct {
	Label, EmptyText string
	Height           float32
	Direction        Direction
	NodeGap, RankGap float32
	Selected         string
	Select, Open     func(id string)
	Empty, Overlay   func()
}

// State retains measured sizes, layout and camera between frames. Keep one
// per diagram; its zero value is ready to use. Nil state uses element-local
// storage.
type State struct {
	view
}

// Ready reports whether every node has been measured, laid out and shown.
func (s *State) Ready() bool { return s.ready }

// Zoom returns the camera's scale.
func (s *State) Zoom() float32 { return float32(s.camera.zoom) }

// Fit moves the camera to show the whole diagram.
func (s *State) Fit() { s.fit(false) }

// ZoomIn and ZoomOut scale the view around its center.
func (s *State) ZoomIn()  { s.zoomAt(s.width/2, s.height/2, zoomStep, true) }
func (s *State) ZoomOut() { s.zoomAt(s.width/2, s.height/2, 1/zoomStep, true) }

// Reveal moves the camera to center the node with id, if it is shown.
func (s *State) Reveal(id string) { s.reveal(id) }

// Position returns the top left corner of the node with id in diagram
// coordinates, and false if it is not laid out.
func (s *State) Position(id string) (x, y float32, ok bool) {
	i, ok := s.index[id]
	if !ok || i >= len(s.result.x) {
		return 0, 0, false
	}
	return float32(s.result.x[i]), float32(s.result.y[i]), true
}

// View builds the diagram. data and opts are read as the diagram builds and
// again whenever the signals they read change; data is borrowed and never
// modified by the view. Drag empty space or two fingers on a touchpad to
// pan, use the wheel or a pinch to zoom around the pointer, and
// double-click empty space to zoom in, or out with Shift. Nodes take the
// keyboard focus in data order when the application can select or open
// them, and the camera follows the focused node. Node content is built
// again each time data runs; whether nodes can be selected or opened is
// decided as they are first built.
func View(state *State, data func() Data, opts func() Options) ui.Element {
	if state == nil {
		state = &State{}
	}
	v := &state.view
	l := v.mount(ui.Current())
	// Options come first: the data's layout uses their gaps and direction.
	ui.WatchFunc(opts, func(o, _ Options) {
		v.setOptions(o)
		l.height.Set(o.Height)
		l.label.Set(o.Label)
		bump(l.options)
		v.refresh()
	}, nil)
	ui.WatchFunc(data, func(d, _ Data) {
		v.setData(d)
		ids := make([]string, len(v.nodes))
		for i, n := range v.nodes {
			ids[i] = n.id
		}
		if !slices.Equal(ids, l.ids.Peek()) {
			l.ids.Set(ids)
		}
		l.count.Set(len(ids))
		bump(l.content)
		v.refresh()
	}, nil)
	ui.Watch(l.measured.Get, func(n, _ int) {
		if n > 0 {
			v.refresh()
		}
	})
	root := ui.Box().Style(style.Overflow(style.Clip), style.MinWidth(0), style.Dynamic(func() style.Attr {
		if h := l.height.Get(); h > 0 {
			return style.Of(style.Width(style.Fill), style.Height(h))
		}
		return style.Of(style.Width(style.Fill), style.Height(style.Fill))
	}))
	root.Children(func() {
		ui.Show(func() bool { return l.count.Get() == 0 },
			func() { ui.DynamicOn(l.options.Get, func(int) { v.buildEmpty() }) }, func() { v.buildDiagram(root) })
	})
	return root
}

func (v *view) buildEmpty() {
	o := v.options
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center),
		themed(func(t *ui.Theme) style.Attr { return style.Padding(t.Space(6)) })).Children(func() {
		if o.Empty != nil {
			o.Empty()
			return
		}
		text := o.EmptyText
		if text == "" {
			text = "—"
		}
		components.Text(text).Style(style.TextColor(style.Palette.TextMuted))
	})
}

func (v *view) buildDiagram(root ui.Element) {
	l := v.l
	canvas := ui.Box().Key("onevra.flow.canvas").Style(style.Width(style.Fill), style.Height(style.Fill),
		style.Dynamic(func() style.Attr {
			if l.panning.Get() {
				return style.Cursor(style.CursorGrabbing)
			}
			return style.Cursor(style.CursorGrab)
		})).Role(ui.RoleGroup).Label(func() string {
		if label := l.label.Get(); label != "" {
			return label
		}
		return fmt.Sprintf("%d nodes, %d edges", l.count.Get(), len(v.edges))
	})
	size := canvas.Size()
	ui.Watch(size.Get, func(sz, _ ui.Size) {
		v.resize(float64(sz.Width), float64(sz.Height))
		v.refresh()
	})
	v.navigation.Handle(canvas, v.navigate).DragAxis(style.Horizontal, style.Vertical).OnPointer(v.pointer)
	v.build(canvas)
	ui.Box().Style(style.Position(style.Absolute),
		themed(func(t *ui.Theme) style.Attr { return style.Of(style.Top(t.Space(2)), style.Right(t.Space(2))) })).Children(func() {
		ui.DynamicOn(l.options.Get, func(int) {
			if o := v.options; o.Overlay != nil {
				o.Overlay()
			}
		})
	})
}

// build places the nodes on the camera's plane and measures them for the
// next layout; edges paint beneath them.
func (v *view) build(canvas ui.Element) {
	l := v.l
	canvas.Children(func() {
		// Absolute nodes size to their content within their parent, so the
		// plane leaves them room to the right and below.
		plane := ui.Box().Key("onevra.flow.plane").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Origin(0, 0),
			style.Width(func() float32 { l.layout.Get(); return float32(v.result.width) + planeRoom }),
			style.Height(func() float32 { l.layout.Get(); return float32(v.result.height) + planeRoom }),
			style.Opacity(func() float32 {
				l.layout.Get()
				if v.ready {
					return 1
				}
				return 0
			}),
			ui.LivePose(ui.AnimatedPose{X: l.x, Y: l.y, Scale: l.zoom}))
		plane.Draw(func(p *ui.Painter, r ui.Rect) { v.paintEdges(p, r, v.palette(ui.Current().Theme())) })
		plane.DrawOver(func(p *ui.Painter, r ui.Rect) { v.paintSelection(p, r, v.palette(ui.Current().Theme())) })
		ui.Effect(func() {
			l.paint.Get()
			ui.Current().Theme()
			for i := range v.nodes {
				if n := &v.nodes[i]; n.ax != nil {
					n.ax.Get()
					n.ay.Get()
				}
			}
			plane.Repaint()
		})
		plane.Children(func() {
			ui.For(l.ids, func(id string) string { return id }, v.buildNode)
		})
	})
}

// buildNode makes the element of the node with id: placed at its animated
// position, sized to its content, selectable and openable.
func (v *view) buildNode(id string) {
	l := v.l
	i := v.index[id]
	n := &v.nodes[i]
	x, y := v.laidOut(i)
	n.ax, n.ay = ui.NewAnimated(float32(x), ui.Smooth), ui.NewAnimated(float32(y), ui.Smooth)
	o := v.options
	interactive := o.Select != nil || o.Open != nil
	el := ui.Box().Key(id).Style(style.Position(style.Absolute), style.Left(0), style.Top(0),
		ui.LivePose(ui.AnimatedPose{X: n.ax, Y: n.ay}),
		style.Dynamic(func() style.Attr {
			l.content.Get()
			n := v.byID(id)
			attrs := []style.Attr{}
			if n.fixedW > 0 {
				attrs = append(attrs, style.Width(float32(n.fixedW)))
			}
			if n.fixedH > 0 {
				attrs = append(attrs, style.Height(float32(n.fixedH)))
			}
			return style.Of(attrs...)
		}),
		style.Opacity(func() float32 {
			l.layout.Get()
			switch n := v.byID(id); {
			case !n.measured:
				// Unmeasured nodes take their size before showing.
				return 0
			case n.muted:
				return mutedNodeOpacity
			}
			return 1
		})).Label(func() string { l.content.Get(); return v.byID(id).label })
	if interactive {
		el.Focusable().Role(ui.RoleButton).Style(style.Cursor(style.CursorPointer))
		el.OnClick(func() {
			if sel := v.options.Select; sel != nil {
				v.selected = id
				sel(id)
			}
		}).OnPointer(func(ev ui.PointerEvent) {
			if open := v.options.Open; open != nil && ev.Kind == ui.PointerPress && ev.Clicks == 2 {
				open(id)
			}
		})
		ui.Watch(func() bool { return el.Focused() && el.FocusVisible() }, func(on, _ bool) {
			switch {
			case on:
				v.focused = id
				v.revealIfHidden(id)
			case v.focused == id:
				v.focused = ""
			}
		})
	}
	el.OnHover(func(in bool) {
		switch {
		case in:
			v.hovered = id
		case v.hovered == id:
			v.hovered = ""
		default:
			return
		}
		bump(l.paint)
	})
	size := el.Size()
	ui.Watch(size.Get, func(sz, _ ui.Size) {
		if sz.Width <= 0 && sz.Height <= 0 {
			return
		}
		if n := v.byID(id); n.measure(float64(sz.Width), float64(sz.Height)) {
			bump(l.measured)
		}
	})
	el.Children(func() {
		ui.Dynamic(func() {
			l.content.Get()
			if src := v.data.Nodes[v.byID(id).source]; src.Content != nil {
				src.Content()
			}
		})
	})
}

type renderNode struct {
	id, label string
	source    int
	muted     bool
	fixedW    float64
	fixedH    float64
	// width and height are the measured size, valid once measured.
	width, height float64
	measured      bool
	// ax and ay are where the node shows, which lead its laid out place
	// while it moves there; nil until the node is built.
	ax, ay *ui.Animated
}

// measure records the node's size and reports whether it changed.
func (n *renderNode) measure(w, h float64) bool {
	if n.fixedW > 0 {
		w = n.fixedW
	}
	if n.fixedH > 0 {
		h = n.fixedH
	}
	if n.measured && math.Abs(n.width-w) <= .25 && math.Abs(n.height-h) <= .25 {
		return false
	}
	n.width, n.height, n.measured = w, h, true
	return true
}

func (n *renderNode) size() (float64, float64) {
	if n.measured {
		return n.width, n.height
	}
	w, h := n.fixedW, n.fixedH
	if w <= 0 {
		w = fallbackWidth
	}
	if h <= 0 {
		h = fallbackHeight
	}
	return w, h
}

type renderEdge struct {
	source, target int
	label          string
	dashed         bool
	color          style.Color
	width          float32
}

// setOptions takes the application's options, which lay the diagram out and
// say what is selected.
func (v *view) setOptions(opts Options) {
	v.init()
	v.options = opts
	v.selected, v.selectFn, v.direction = opts.Selected, opts.Select, opts.Direction
	v.gaps = spacing{node: defaultNodeGap, rank: defaultRankGap, edge: edgeGap}
	if opts.NodeGap > 0 {
		v.gaps.node = float64(opts.NodeGap)
	}
	if opts.RankGap > 0 {
		v.gaps.rank = float64(opts.RankGap)
	}
}

// setData reconciles application data with the retained nodes, keeping
// measured sizes by ID; layout follows in prepare, once sizes are known.
func (v *view) setData(data Data) {
	v.init()
	v.data = data
	previous := make(map[string]renderNode, len(v.nodes))
	for _, n := range v.nodes {
		previous[n.id] = n
	}
	index := make(map[string]int, len(data.Nodes))
	nodes := v.nodes[:0:0]
	for i, n := range data.Nodes {
		if _, ok := index[n.ID]; ok || n.ID == "" {
			continue
		}
		index[n.ID] = len(nodes)
		rn := renderNode{id: n.ID, label: n.Label, source: i, muted: n.Muted, fixedW: float64(max(0, n.Width)), fixedH: float64(max(0, n.Height))}
		if old, ok := previous[n.ID]; ok {
			rn.width, rn.height, rn.measured, rn.ax, rn.ay = old.width, old.height, old.measured, old.ax, old.ay
			if old.fixedW != rn.fixedW || old.fixedH != rn.fixedH {
				rn.measured = false
			}
		}
		if rn.label == "" {
			rn.label = n.ID
		}
		nodes = append(nodes, rn)
	}
	edges := make([]renderEdge, 0, len(data.Edges))
	for _, e := range data.Edges {
		s, ok1 := index[e.Source]
		d, ok2 := index[e.Target]
		if !ok1 || !ok2 || s == d {
			continue
		}
		edges = append(edges, renderEdge{source: s, target: d, label: e.Label, dashed: e.Dashed, color: e.Color, width: e.Width})
	}
	v.nodes, v.edges, v.index = nodes, edges, index
}

// prepare lays the diagram out again when its topology, node sizes or
// spacing change, and shows it once every node is measured and the view
// has a size. Nodes and the camera move to a new topology or spacing, and
// to sizes measured while they do; other new sizes, such as those of
// content settling after the diagram appears, take effect at once.
func (v *view) prepare(now time.Time) {
	var h, structure hasher
	structure.reset()
	structure.int(int(v.direction))
	structure.float(v.gaps.node)
	structure.float(v.gaps.rank)
	for _, n := range v.nodes {
		structure.string(n.id)
	}
	for _, e := range v.edges {
		structure.int(e.source)
		structure.int(e.target)
		dashed := byte(0)
		if e.dashed {
			dashed = 1
		}
		structure.byte(dashed)
	}
	h.sum = structure.sum
	all := true
	for i := range v.nodes {
		n := &v.nodes[i]
		w, ht := n.size()
		h.float(math.Round(w * 2))
		h.float(math.Round(ht * 2))
		all = all && n.measured
	}
	if structure.sum != v.structureKey {
		v.structureKey = structure.sum
		if v.ready {
			v.structureAt = now
		}
	}
	v.snap = false
	if h.sum != v.layoutKey || len(v.result.x) != len(v.nodes) {
		v.layoutKey = h.sum
		v.snap = now.Sub(v.structureAt) > relayoutMotion
		nodes := make([]layoutNode, len(v.nodes))
		for i := range v.nodes {
			w, ht := v.nodes[i].size()
			nodes[i] = layoutNode{w, ht}
		}
		edges := make([]layoutEdge, len(v.edges))
		for i, e := range v.edges {
			edges[i] = layoutEdge{e.source, e.target, e.dashed}
		}
		v.result = layout(nodes, edges, v.direction, v.gaps)
		if v.ready && !v.userMoved {
			v.fit(v.snap)
		}
	}
	if !v.ready && all && v.width > 0 {
		v.ready = true
		v.fit(true)
	}
}

// hasher is FNV-1a over the fields that decide whether the layout changed.
type hasher struct{ sum uint64 }

func (h *hasher) reset() { h.sum = 14695981039346656037 }

func (h *hasher) byte(b byte) {
	h.sum ^= uint64(b)
	h.sum *= 1099511628211
}

func (h *hasher) uint(v uint64) {
	for range 8 {
		h.byte(byte(v))
		v >>= 8
	}
}

func (h *hasher) string(s string) {
	for i := 0; i < len(s); i++ {
		h.byte(s[i])
	}
	h.byte(0)
}

func (h *hasher) int(v int)       { h.uint(uint64(v)) } // #nosec G115 -- Hash the signed integer bit pattern.
func (h *hasher) float(v float64) { h.uint(math.Float64bits(v)) }
