// Package treemap draws hierarchical values as nested, squarified rectangles
// whose areas follow their values, as disk-usage and budget views do.
// Applications own the tree, localized labels, formatting and what opening a
// leaf means; the view owns layout, drilling, hover and transitions.
package treemap

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/plugins/glass"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Node is one rectangle. ID must be nonempty, unique and stable across
// frames. A leaf's Value sizes it; a branch takes the total of its children,
// or its Value when larger, leaving the difference as unlabeled space. Nodes
// without a finite positive size are omitted. Caption is secondary text a
// large leaf shows below its size.
//
// Measure is a second quantity, such as growth, that shades leaves when
// Options.MeasureLabel is set; branches report their leaves' size-weighted
// mean. A nonzero Color tints the node and its descendants; other nodes
// inherit their parent's, and top-level nodes take a palette color by order.
//
// Style overrides how the node's own tile paints, and HoverStyle how it
// paints while the pointer is on it rather than on a descendant.
type Node struct {
	ID, Label, Caption string
	Value, Measure     float64
	Color              style.Color
	Style, HoverStyle  Style
	Children           []Node
}

// Style overrides a tile's appearance; zero fields keep the tile's own.
// Background replaces the tinted gradient with a flat fill. Border, BorderWidth
// and BorderStyle replace the faint edge, such as with a dashed outline. A
// HoverStyle's fields blend from the tile's as the pointer arrives, and a
// border in it replaces the hover ring.
type Style struct {
	Background, Border style.Color
	BorderWidth        float32
	BorderStyle        style.LineStyle
}

// State retains navigation between frames. Root is the branch drilled into,
// "" for the whole tree; an unknown Root, or one without children, resets to
// "". Active is the tile of the shown level the keyboard is on, "" for none.
// Both are signals the host may set; the view makes them when they are nil.
// Keep one per view; its zero value is ready. A nil state is kept by the view.
type State struct {
	Root, Active *ui.Signal[string]
	view
}

// Detail describes a node for tips and assistive technology. Share is its
// part of its parent, or of the whole tree at the top level. Measure is NaN
// without Options.MeasureLabel.
type Detail struct {
	Path                 []Node
	Size, Share, Measure float64
}

// Options supplies presentation and application-owned content.
//
// Label names the chart and the first breadcrumb; Description guides
// assistive technology, such as through the keys. Height sets a fixed height
// for the breadcrumbs and tiles; zero fills the parent. HideHeader omits the
// breadcrumbs and total, so a host can drive State.Root itself. FormatValue formats sizes (nil uses numbers).
//
// MeasureLabel, when set, names Node.Measure and shades leaves by it within
// MeasureDomain, or the leaves' range when that is empty. FormatMeasure
// formats it (nil uses numbers).
//
// Clicking a tile of the shown level drills into it, and breadcrumbs lead
// back. Arrow keys move to the nearest tile in their direction, Home and End
// to the largest and smallest; Enter or Space drills in, and Escape or
// Backspace goes up a level. Opening a leaf calls Open on the UI thread.
//
// Menu, when set, returns the builder of a node's context menu, or nil for a
// node without one. The menu opens where the deepest tile is right-clicked,
// without drilling or choosing it, and for the active tile from the menu key
// or Shift+F10.
//
// As in charts, a tooltip follows the pointer for the deepest hovered node, or
// sits beside the active tile the keyboard chose while the view has the
// focus. Tip replaces its content, which by default shows the node's path,
// size, share, measure and caption. Empty replaces the tiles when nothing has a positive size
// (EmptyText, default "—", otherwise). AnimationDuration controls drilling and
// data transitions: zero uses 400 ms, negative disables them, and Reduced
// Motion and ui.Context.DisableAnimations always skip them.
type Options struct {
	Label, Description, EmptyText string
	Height                        float32
	HideHeader                    bool
	FormatValue                   func(float64) string
	MeasureLabel                  string
	MeasureDomain                 [2]float64
	FormatMeasure                 func(float64) string
	Open                          func(id string)
	Menu                          func(id string) func(m *ui.Menu)
	Tip                           func(d Detail)
	Empty                         func()
	AnimationDuration             time.Duration
}

// Path returns the nodes from the top level down to the node with id, or nil
// when it is absent.
func Path(nodes []Node, id string) []Node {
	return copyPath(find(nodes, id))
}

// level is the shown level: the branch drilled into, its path and children,
// with the free space it leaves and its size.
type level struct {
	root   string
	path   []*Node
	nodes  []Node
	color  style.Color
	extra  float64
	parent float64
}

// NodeList is what View takes as its tree: a slice, or a function, signal or
// memo giving one, which the view follows.
type NodeList interface {
	[]Node | func() []Node | *ui.Signal[[]Node] | *ui.Memo[[]Node]
}

func nodesOf[V NodeList](nodes V) func() []Node {
	switch x := any(nodes).(type) {
	case []Node:
		return func() []Node { return x }
	case func() []Node:
		return x
	case *ui.Signal[[]Node]:
		return x.Get
	default:
		return any(nodes).(*ui.Memo[[]Node]).Get
	}
}

// themed makes style attributes from the window's theme, which follow it.
func themed(attrs func(t *ui.Theme) style.Attr) style.Attr {
	return style.Dynamic(func() style.Attr { return attrs(ui.Current().Theme()) })
}

// View builds the treemap. nodes may change while it shows; options are read
// once.
func View[V NodeList](state *State, nodes V, opts Options) ui.Element {
	if state == nil {
		state = &State{}
	}
	state.ensure()
	read := nodesOf(nodes)
	v := &state.view
	// shown is the level on view, made again as the data, the root or the
	// theme change. A root that cannot be drilled into is reset.
	shown := ui.NewSignalFunc(level{}, nil)
	ui.WatchFunc(func() level {
		data := read()
		v.begin(data, opts)
		return v.resolve(state.Root.Get(), data)
	}, func(l, _ level) {
		shown.Set(l)
		if l.root != state.Root.Peek() {
			state.Root.Set(l.root)
		}
	}, nil)
	hasData := ui.NewMemo(func() bool { return v.total(shown.Get().nodes) > 0 })

	root := ui.Column().Style(style.MinWidth(0), themed(func(t *ui.Theme) style.Attr { return style.Gap(t.Space(2)) }))
	if opts.Height > 0 {
		root.Style(style.Width(style.Fill), style.Height(opts.Height))
	} else {
		root.Style(style.Width(style.Fill), style.Height(style.Fill))
	}
	root.Children(func() {
		if !opts.HideHeader {
			v.header(state, shown, opts)
		}
		ui.Show(hasData, func() { v.canvas(state, shown, opts) }, func() {
			v.tiles, v.hovered, v.placed = nil, -1, false
			ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center),
				themed(func(t *ui.Theme) style.Attr { return style.Padding(t.Space(6)) })).Children(func() {
				if opts.Empty != nil {
					opts.Empty()
					return
				}
				text := opts.EmptyText
				if text == "" {
					text = "—"
				}
				components.Text(text).Style(style.TextColor(style.Palette.TextMuted))
			})
		})
	})
	return root
}

// ensure makes the signals the host has not.
func (s *State) ensure() {
	if s.Root == nil {
		s.Root = ui.NewSignal("")
	}
	if s.Active == nil {
		s.Active = ui.NewSignal("")
	}
}

// canvas is the tiles, with the pointer, the keyboard, the context menu and
// the tooltip.
func (v *view) canvas(state *State, shown ui.Reader[level], opts Options) {
	c := ui.Current()
	canvas := ui.Box().Key("onevra.treemap.canvas").Focusable().Label(opts.Label).Description(opts.Description)
	size := canvas.Size()
	// hover is the deepest tile under the pointer, at ptr in the canvas,
	// when over.
	hover, ptr, over := ui.NewSignal(""), ui.NewSignal(ui.Point{}), ui.NewSignal(false)
	pressed, pointerTip, settled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(0)

	// laid counts the layouts, which place the tiles for the level and the
	// size, drilling or morphing from the last.
	laid := ui.NewSignal(0)
	ui.WatchFunc(func() struct {
		l  level
		sz ui.Size
	} {
		return struct {
			l  level
			sz ui.Size
		}{shown.Get(), size.Get()}
	}, func(in struct {
		l  level
		sz ui.Size
	}, _ struct {
		l  level
		sz ui.Size
	}) {
		v.width, v.height = in.sz.Width, in.sz.Height
		if v.width <= 0 || v.height <= 0 {
			v.tiles, v.placed = nil, false
		} else {
			v.place(in.l.root, in.l)
		}
		laid.Update(func(n int) int { return n + 1 })
	}, nil)
	updateHover := func() {
		v.hovered = -1
		if over.Peek() && !v.zooming {
			p := ptr.Peek()
			v.hovered = v.hit(p.X, p.Y)
		}
		id := ""
		if v.hovered >= 0 {
			id = v.tiles[v.hovered].id
		}
		if id != v.hoverID {
			v.hoverOut, v.hoverID, v.hoverStart = v.hoverID, id, c.Now()
			canvas.Repaint()
		}
		hover.Set(id)
	}
	// The active tile must be one of the shown level's, once they are laid out
	// for the root.
	ui.WatchFunc(func() int { state.Active.Get(); return laid.Get() }, func(int, int) {
		active := state.Active.Peek()
		if active != "" && len(v.tiles) > 0 && v.root == shown.Peek().root &&
			!slices.ContainsFunc(v.tiles, func(tl tile) bool { return tl.parent < 0 && tl.id == active }) {
			state.Active.Set("")
		}
	}, nil)
	ui.Watch(state.Active.Get, func(string, string) { pointerTip.Set(false) })
	ui.WatchFunc(func() struct{} {
		laid.Get()
		state.Active.Get()
		return struct{}{}
	}, func(struct{}, struct{}) {
		updateHover()
		canvas.Repaint()
	}, nil)

	canvas.Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip),
		style.Cursor(func() style.CursorShape {
			if hover.Get() != "" {
				return style.CursorPointer
			}
			return style.CursorDefault
		}))
	canvas.Value(func() string {
		laid.Get()
		if d, ok := v.detail(v.nodes, state.Active.Get()); ok {
			return v.describe(d)
		}
		return ""
	})
	canvas.OnPointerMove(func(x, y float32) {
		v.menuID = ""
		ptr.Set(ui.Point{X: x, Y: y})
		over.Set(true)
		pointerTip.Set(true)
		updateHover()
	})
	canvas.OnHover(func(in bool) {
		if !in {
			over.Set(false)
			updateHover()
		}
	})
	canvas.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed.Set(true)
				v.pressX, v.pressY = ev.X, ev.Y
			}
		case ui.PointerCancel:
			pressed.Set(false)
		case ui.PointerRelease:
			if pressed.Peek() && ev.Button == 0 {
				pressed.Set(false)
				// A press that moved on is a drag, not a click.
				if math.Hypot(float64(ev.X-v.pressX), float64(ev.Y-v.pressY)) < tapSlop {
					if i := v.hit(v.pressX, v.pressY); i >= 0 && !v.zooming {
						v.activate(state, v.tiles[v.topOf(i)].id, opts, false)
					}
				}
			}
		}
	})
	canvas.OnKey(func(k ui.KeyEvent) bool { return v.key(state, k, shown.Peek(), opts) })
	if opts.Menu != nil {
		// The menu key chose the active tile; otherwise the menu is for the
		// tile under the pointer. Either stays the same when the menu builds
		// again for the item chosen.
		canvas.ContextMenu(func(m *ui.Menu) {
			id := v.menuID
			if id == "" {
				id = hover.Peek()
			}
			if id == "" {
				return
			}
			if build := opts.Menu(id); build != nil {
				build(m)
			}
		})
	}
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		active := -1
		for i, tl := range v.tiles {
			if tl.parent < 0 && tl.id == state.Active.Peek() {
				active = i
			}
		}
		v.draw(p, r, p.Theme(), active, canvas.FocusVisible(), func() {
			c.Post(func() { settled.Update(func(n int) int { return n + 1 }) })
		})
	})

	// As in charts, the tooltip follows the pointer while it moved last, and
	// sits beside the active tile while the keyboard did.
	tip := ui.NewMemo(func() tipAt {
		laid.Get()
		settled.Get()
		if pointerTip.Get() {
			if id := hover.Get(); id != "" && !pressed.Get() {
				return tipAt{id: id, pointer: true, at: ptr.Get()}
			}
			return tipAt{}
		}
		active := state.Active.Get()
		if active == "" || !canvas.Focused() || v.zooming {
			return tipAt{}
		}
		if i := v.index(active); i >= 0 {
			return tipAt{id: active, rect: v.tiles[i].rect}
		}
		return tipAt{}
	})
	canvas.Children(func() {
		ui.DynamicOn(func() string { return tip.Get().id }, func(id string) {
			if d, ok := v.detail(v.nodes, id); ok && id != "" {
				v.tip(canvas, tip, d, v.tiles[v.index(id)].color, opts)
			}
		})
	})
}

// tipAt is where the tooltip is: beside the pointer in the canvas, or beside
// rect.
type tipAt struct {
	id      string
	pointer bool
	at      ui.Point
	rect    ui.Rect
}

// resolve finds the shown level, falling back to the whole tree for a root
// that cannot be drilled into.
func (v *view) resolve(rootID string, nodes []Node) level {
	path := find(nodes, rootID)
	if rootID != "" && (path == nil || !v.branch(path[len(path)-1])) {
		rootID, path = "", nil
	}
	l := level{root: rootID, path: path, nodes: nodes, parent: v.total(nodes)}
	if len(path) > 0 {
		n := path[len(path)-1]
		l.nodes, l.extra, l.parent = n.Children, v.free(n), v.size(n)
		l.color = paletteColor(topIndex(nodes, path))
		for _, n := range path {
			if n.Color != (style.Color{}) {
				l.color = n.Color
			}
		}
	}
	return l
}

// header shows the breadcrumbs to the shown level and its rolling total.
func (v *view) header(state *State, shown ui.Reader[level], opts Options) {
	ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center),
		themed(func(t *ui.Theme) style.Attr { return style.Gap(t.Space(3)) })).Children(func() {
		items := ui.NewMemoFunc(func() []string {
			out := []string{opts.Label}
			for _, n := range shown.Get().path {
				out = append(out, n.Label)
			}
			return out
		}, nil)
		chosen := ui.NewSignal(0)
		components.Breadcrumbs(items, chosen).OnChange(func() {
			l := shown.Peek()
			i := chosen.Peek()
			if i >= len(l.path) {
				return
			}
			next := ""
			if i > 0 {
				next = l.path[i-1].ID
			}
			// Keep the keyboard on the branch the view came up from.
			state.Root.Set(next)
			state.Active.Set(l.path[i].ID)
		}).Style(style.Grow(1), style.Shrink(1))
		// The total rolls to its new value as the view drills or the data
		// changes.
		total := func() float32 { return float32(shown.Get().parent) }
		shownTotal := total
		if opts.duration() > 0 {
			shownTotal = ui.AnimateTo(total, ui.Animation{Duration: opts.duration(), Ease: ui.EaseInOut}).Get
		}
		ui.Box().Style(style.NoShrink(true)).Children(func() {
			ui.Text(func() string {
				value := float64(shownTotal())
				if !finite(value) {
					value = float64(total())
				}
				return v.format(value)
			}).Style(style.TextColor(style.Palette.TextMuted), style.NoWrap(true),
				themed(func(t *ui.Theme) style.Attr { return style.FontSize(t.FontSize - 1) }))
		})
	})
}

// duration is how long drilling and data transitions take, 0 for none.
func (o Options) duration() time.Duration {
	switch {
	case o.AnimationDuration < 0:
		return 0
	case o.AnimationDuration == 0:
		return 400 * time.Millisecond
	}
	return o.AnimationDuration
}

// tip shows a node's detail in a tooltip beside the pointer or the active
// tile of canvas, styled as charts'.
func (v *view) tip(canvas ui.Element, at *ui.Memo[tipAt], d Detail, color style.Color, opts Options) {
	c := ui.Current()
	ui.Overlay(func() {
		panel := ui.Column().Role(ui.RoleTooltip).PassThrough(true).Material(glass.Glass{Tint: style.Palette.Background.Alpha(.92)})
		size, window := panel.Size(), c.Size()
		panel.Style(style.Position(style.Absolute), style.TextColor(style.Palette.Text), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
			themed(func(t *ui.Theme) style.Attr {
				return style.Of(style.MinWidth(t.Space(30)), style.MaxWidth(t.Space(80)), style.Padding(t.Space(2), t.Space(2.5)),
					style.Gap(t.Space(1)), style.Radius(t.Radius), style.FontSize(t.FontSize-1),
					style.Shadow(style.BoxShadow{Y: t.Space(1), Blur: t.Space(4), Color: style.RGBA(0, 0, 0, .14)}))
			}),
			// Beside the anchor, on its far side when the window has no room.
			style.Dynamic(func() style.Attr {
				target, sz, room := at.Get(), size.Get(), window.Get()
				shown, laid := canvas.Bounds(), canvas.LayoutBounds()
				scale := float32(1)
				if laid.W > 0 {
					scale = shown.W / laid.W
				}
				anchor := ui.Rect{X: shown.X + target.rect.X*scale, Y: shown.Y + target.rect.Y*scale, W: target.rect.W * scale, H: target.rect.H * scale}
				if target.pointer {
					anchor = ui.Rect{X: shown.X + target.at.X*scale, Y: shown.Y + target.at.Y*scale}
				}
				gap := c.Theme().Space(3)
				left := anchor.X + anchor.W + gap
				if left+sz.Width > room.Width {
					left = max(0, anchor.X-gap-sz.Width)
				}
				return style.Of(style.Left(left), style.Top(max(0, min(anchor.Y, room.Height-sz.Height))))
			}))
		panel.Children(func() {
			if opts.Tip != nil {
				opts.Tip(d)
				return
			}
			n := d.Path[len(d.Path)-1]
			if len(d.Path) > 1 {
				components.Text(pathLabel(d.Path[:len(d.Path)-1])).Style(style.TextColor(style.Palette.TextMuted), style.NoWrap(true), style.Ellipsis("…"))
			}
			tipRow := func(fn func()) {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center),
					themed(func(t *ui.Theme) style.Attr { return style.Gap(t.Space(1.5)) })).Children(fn)
			}
			tipRow(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.NoShrink(true), style.Radius(3), style.Background(color))
				components.Text(n.Label).Style(style.MinWidth(0), style.Shrink(1), style.NoWrap(true), style.Ellipsis("…"))
				ui.Box().Style(style.Grow(1))
				components.Text(v.format(d.Size)+" · "+percent(d.Share)).Style(style.FontWeight(style.Bold), style.NoWrap(true))
			})
			if !math.IsNaN(d.Measure) {
				tipRow(func() {
					components.Text(opts.MeasureLabel).Style(style.TextColor(style.Palette.TextMuted), style.MinWidth(0), style.Shrink(1), style.NoWrap(true), style.Ellipsis("…"))
					ui.Box().Style(style.Grow(1))
					components.Text(v.formatMeasure(d.Measure)).Style(style.FontWeight(style.Bold), style.NoWrap(true))
				})
			}
			if n.Caption != "" {
				components.Text(n.Caption).Style(style.TextColor(style.Palette.TextMuted))
			}
		})
	})
}

// detail describes the node with id.
func (v *view) detail(nodes []Node, id string) (Detail, bool) {
	path := find(nodes, id)
	if path == nil {
		return Detail{}, false
	}
	n := path[len(path)-1]
	d := Detail{Path: copyPath(path), Size: v.size(n), Measure: v.measureOrNaN(n)}
	parent := v.total(nodes)
	if len(path) > 1 {
		parent = v.size(path[len(path)-2])
	}
	if parent > 0 {
		d.Share = d.Size / parent
	}
	return d, true
}

func (v *view) describe(d Detail) string {
	parts := []string{pathLabel(d.Path), v.format(d.Size), percent(d.Share)}
	if !math.IsNaN(d.Measure) {
		parts = append(parts, v.measureLabel+": "+v.formatMeasure(d.Measure))
	}
	return strings.Join(parts, ", ")
}

// activate drills into the branch with id, or opens it as a leaf. Drilling by
// keyboard puts the keyboard on the branch's largest child.
func (v *view) activate(state *State, id string, opts Options, keyboard bool) {
	c := ui.Current()
	d, ok := v.detail(v.nodes, id)
	if !ok {
		return
	}
	n := find(v.nodes, id)
	branch := n[len(n)-1]
	if !v.branch(branch) {
		state.Active.Set(id)
		if opts.Open != nil {
			opts.Open(id)
		}
		return
	}
	state.Root.Set(id)
	state.Active.Set("")
	if o := v.order(branch.Children, 0); keyboard && len(o) > 0 {
		state.Active.Set(branch.Children[o[0]].ID)
	}
	c.Announce(v.describe(d))
}

// key moves the active tile and drills with the keys, reporting whether it
// took the key.
func (v *view) key(state *State, k ui.KeyEvent, shown level, opts Options) bool {
	c := ui.Current()
	active := state.Active.Peek()
	if k.Key == ui.KeyContextMenu && k.Mods == 0 || k.Key == ui.KeyF10 && k.Mods == ui.Shift {
		v.menuID = active
		return false
	}
	if k.Mods != 0 {
		return false
	}
	var tops []int
	current := -1
	for i, tl := range v.tiles {
		if tl.parent < 0 {
			tops = append(tops, i)
			if tl.id == active {
				current = i
			}
		}
	}
	to := -2
	switch k.Key {
	case ui.KeyRight:
		to = v.nearest(tops, current, 1, 0)
	case ui.KeyLeft:
		to = v.nearest(tops, current, -1, 0)
	case ui.KeyDown:
		to = v.nearest(tops, current, 0, 1)
	case ui.KeyUp:
		to = v.nearest(tops, current, 0, -1)
	case ui.KeyHome:
		to = -1
		if len(tops) > 0 {
			to = tops[0]
		}
	case ui.KeyEnd:
		to = -1
		if len(tops) > 0 {
			to = tops[len(tops)-1]
		}
	case ui.KeyEnter, ui.KeySpace:
		if current >= 0 {
			v.activate(state, active, opts, true)
		}
		return true
	case ui.KeyEscape, ui.KeyBackspace:
		if len(shown.path) == 0 {
			state.Active.Set("")
		} else {
			up := ""
			if len(shown.path) > 1 {
				up = shown.path[len(shown.path)-2].ID
			}
			state.Active.Set(state.Root.Peek())
			state.Root.Set(up)
		}
	default:
		return false
	}
	if to >= 0 {
		state.Active.Set(v.tiles[to].id)
	}
	if d, ok := v.detail(v.nodes, state.Active.Peek()); ok {
		c.Announce(v.describe(d))
	}
	return true
}

// nearest returns the top-level tile nearest current in the direction dx, dy,
// or current when none lies that way; without current, the largest tile.
func (v *view) nearest(tops []int, current int, dx, dy float32) int {
	if current < 0 {
		if len(tops) == 0 {
			return -1
		}
		return tops[0]
	}
	from := v.tiles[current].rect
	fx, fy := from.X+from.W/2, from.Y+from.H/2
	best, score := current, float32(math.Inf(1))
	for _, i := range tops {
		r := v.tiles[i].rect
		ox, oy := r.X+r.W/2-fx, r.Y+r.H/2-fy
		along, across := ox*dx+oy*dy, ox*dy-oy*dx
		if i == current || along <= 0 {
			continue
		}
		// Prefer tiles straight ahead over nearer ones off to the side.
		if s := along + 2*float32(math.Abs(float64(across))); s < score {
			best, score = i, s
		}
	}
	return best
}

var palette = [...]style.Color{
	style.Hex("#5b8ff0"), style.Hex("#e8a33d"), style.Hex("#3fb68b"), style.Hex("#a07ce0"),
	style.Hex("#7d93ab"), style.Hex("#e0707f"), style.Hex("#3aa9bd"), style.Hex("#b58f5e"),
}

func paletteColor(index int) style.Color { return palette[index%len(palette)] }

// find returns the path from the top level to the node with id.
func find(nodes []Node, id string) []*Node {
	if id == "" {
		return nil
	}
	var path []*Node
	var walk func([]Node) bool
	walk = func(list []Node) bool {
		for i := range list {
			path = append(path, &list[i])
			if list[i].ID == id || walk(list[i].Children) {
				return true
			}
			path = path[:len(path)-1]
		}
		return false
	}
	if walk(nodes) {
		return path
	}
	return nil
}

// topIndex returns the index of the top-level node a path starts from.
func topIndex(nodes []Node, path []*Node) int {
	for i := range nodes {
		if &nodes[i] == path[0] {
			return i
		}
	}
	return 0
}

func copyPath(path []*Node) []Node {
	if len(path) == 0 {
		return nil
	}
	out := make([]Node, len(path))
	for i, n := range path {
		out[i] = *n
	}
	return out
}

func pathLabel(path []Node) string {
	labels := make([]string, len(path))
	for i, n := range path {
		labels[i] = n.Label
	}
	return strings.Join(labels, " / ")
}

func percent(share float64) string {
	p := share * 100
	if p >= 10 || p == 0 {
		return strconv.FormatFloat(p, 'f', 0, 64) + "%"
	}
	return strconv.FormatFloat(p, 'f', 1, 64) + "%"
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (v *view) format(value float64) string {
	if v.formatValue != nil {
		return v.formatValue(value)
	}
	return strconv.FormatFloat(value, 'g', 5, 64)
}

func (v *view) formatMeasure(value float64) string {
	if v.formatMeasureFn != nil {
		return v.formatMeasureFn(value)
	}
	return strconv.FormatFloat(value, 'g', 4, 64)
}
