package components

import (
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// HoneycombItem describes one round cell of a Honeycomb.
type HoneycombItem struct {
	// ID is returned when the item is chosen and matched against
	// HoneycombOptions.Selected. Keep IDs stable and unique.
	ID, Label string
	// Image draws a decoded bitmap or SVG centered in the cell, replaced by
	// Content when that is set.
	Image ui.ImageSource
	// Content, when set, builds the item at the given size instead of drawing
	// Image, such as a generated monogram. It fills the cell's circle itself:
	// the cell does not clip it, so a rectangular mark would show its corners.
	// A clipped cell would take a mask the GPU makes anew every frame as the
	// honeycomb turns it, which costs the frame.
	Content func(size float32)
	// Images, when it holds more than one image, draws them in the cell
	// instead of Content or Image, overlapping as a group: the first is the
	// largest and lies in front, each is edged in the theme's background and
	// wears the ring, and a badge counts those beyond the first three when
	// there are more than four. A single image fills the cell alone.
	Images []HoneycombImage
	// Overlay, when set, builds content over the item and its ring at the
	// given size, such as a badge on its edge. Like Content it is not clipped.
	Overlay func(size float32)
	// Ring colors the ring the item nearest the middle of the view wears, such
	// as the main color of its image; transparent uses the theme's accent.
	Ring s.Color
	// Caption, when set, shows under the item while it is nearest the middle
	// of the view, such as its name, fading in and out with its ring. It lies
	// on a glass label over the items below.
	Caption string
	// Menu, when set, fills the item's context menu, which opens where the
	// item is right-clicked, without choosing it, and, while it has the
	// focus, from the menu key or Shift+F10.
	Menu func(m *ui.Menu)
}

// HoneycombImage is one round image of a HoneycombItem's Images.
type HoneycombImage struct {
	// Image draws a decoded bitmap or SVG filling the image's circle,
	// replaced by Content when that is set.
	Image ui.ImageSource
	// Content, when set, builds the image at the given size instead of
	// drawing Image. Like HoneycombItem.Content it fills its circle itself.
	Content func(size float32)
}

// HoneycombOptions configures a Honeycomb. Curvature, OffsetY and Gap are read
// once, as the honeycomb is made.
type HoneycombOptions struct {
	// Items keep their order: each takes the cell of its position, so a
	// reordered list moves them around. They slide to their new cells, fading in
	// and out, as items are added and removed. NewHoneycombItems makes it.
	Items *ui.Signal[[]HoneycombItem]
	// Selected is the chosen item's ID, which the honeycomb pans to center and
	// sets as the user chooses an item. It is made when nil; a selection
	// naming no item shows no items.
	Selected *ui.Signal[string]
	// SelectedLabel names the selected item for assistive technology and
	// tests; the others are named by their own labels.
	SelectedLabel string
	// OnPress runs as the primary button goes down on the honeycomb. The
	// honeycomb takes the press for its pan and choice, so it does not reach
	// elements around it, such as a background that ripples where the pointer
	// presses.
	OnPress func()
	// Curvature scales how sharply the ball the honeycomb lies on curves:
	// how far items further out turn away, how much smaller they are than the
	// one in the middle, and how far in from the edge of the view they shrink
	// and fade out. Zero uses 1. Negative values lay the honeycomb flat, with
	// every item at the same size, to show many at once; values above 1 curve
	// it more, up to 2.
	Curvature float32
	// OffsetY shifts the honeycomb, and the point it settles and chooses
	// around, up or down within its view in DIPs: negative moves it up. Use it
	// when content floating over one edge leaves less room there, such as a
	// composer at the bottom, so the honeycomb centers in the visible space.
	// The view and its edge fade stay where they are.
	OffsetY float32
	// Gap is the space between neighboring items in DIPs, unmagnified, which
	// the lens magnifies with the items, scaled to the theme's spacing like
	// the rest of the honeycomb. Zero uses 10; negative values set the items
	// edge to edge; values above 56 are 56, the size of an item.
	Gap float32
}

const (
	// The honeycomb is magnified as through a lens: an item is honeycombLarge
	// in the middle of the view, shrinking smoothly towards honeycombTiny
	// further out, over about honeycombFall of the honeycomb, and the space
	// between items shrinks with them. honeycombSmall is an item's size
	// unmagnified, which every item has on a flat honeycomb; a curvature
	// below 1 weakens the lens towards it, and one above 1 shortens the fall.
	honeycombLarge = 84
	honeycombSmall = 56
	honeycombTiny  = 14
	honeycombFall  = 150
	// honeycombRing is the width of the accent ring round the item nearest the
	// middle of the view, drawn at honeycombRingOpacity so the item shows
	// through and the ring tints its edge instead of covering it.
	honeycombRing        = 2
	honeycombRingOpacity = .5
	// The caption of the item nearest the middle hangs honeycombCaptionGap
	// below it, at most honeycombCaptionWidth wide.
	honeycombCaptionGap   = 6
	honeycombCaptionWidth = 200
	// honeycombGap is the default space between neighboring items,
	// unmagnified, and honeycombGapMax the largest HoneycombOptions.Gap.
	honeycombGap    = 10
	honeycombGapMax = honeycombSmall
	// The view fills the space it is given; honeycombWidth and honeycombHeight
	// are its size before it is laid out.
	honeycombWidth  = 400
	honeycombHeight = 240
	// honeycombTap is how far the pointer may move while pressed for its
	// release to still click the item under it.
	honeycombTap = 4
	// honeycombInertia is how long a released drag goes on at its speed, as it
	// eases to a stop.
	honeycombInertia = .3
	// honeycombRubber is how much of the pointer's travel moves the items past
	// the edge of the honeycomb.
	honeycombRubber = .35
	// The honeycomb sits on the surface of a ball behind it: an item in the
	// middle faces the viewer, and one honeycombTiltFall or so out turns away
	// in the direction of its distance from the middle, up to honeycombTilt
	// degrees at the far edge. A larger honeycombTiltFall makes a larger,
	// gentler ball; this one covers the whole view, so its surface spans it.
	// HoneycombOptions.Curvature scales the tilt, which stays below
	// honeycombTiltMax so items edge-on to the viewer do not vanish.
	honeycombTilt     = 60
	honeycombTiltFall = 420
	honeycombTiltMax  = 80
	// honeycombCurvatureMax is the largest HoneycombOptions.Curvature.
	honeycombCurvatureMax = 2
)

var (
	honeycombDuration = 420 * time.Millisecond
	// honeycombSettle is how long scrolling must stop before the honeycomb
	// settles on an item.
	honeycombSettle = 150 * time.Millisecond
)

// honeycombMetrics are the lengths of a honeycomb in DIPs, scaled to the frame
// theme. spacing is the distance between the centers of neighboring cells,
// unmagnified. Within edge of the edge of the view, items shrink further, to
// honeycombTiny, and fade out; minHeight keeps the selected item and the rows
// beside it in view when space is short.
type honeycombMetrics struct {
	large, small, tiny, fall, tiltFall, spacing, ring, edge, minHeight, width, height float32
	captionGap, captionWidth                                                          float32
}

// honeycombMetricsFor scales one design DIP to the theme's spacing, so a
// roomier theme makes the whole honeycomb roomier too, with gap between items
// as HoneycombOptions.Gap gives it.
func honeycombMetricsFor(t *ui.Theme, gap float32) honeycombMetrics {
	s := t.Space(.25)
	spacing := honeycombSmall + honeycombGapFor(gap)
	return honeycombMetrics{
		large:        honeycombLarge * s,
		small:        honeycombSmall * s,
		tiny:         honeycombTiny * s,
		fall:         honeycombFall * s,
		tiltFall:     honeycombTiltFall * s,
		spacing:      spacing * s,
		ring:         honeycombRing * s,
		edge:         spacing * s,
		minHeight:    2 * spacing * s,
		width:        honeycombWidth * s,
		height:       honeycombHeight * s,
		captionGap:   honeycombCaptionGap * s,
		captionWidth: honeycombCaptionWidth * s,
	}
}

// NewHoneycombItems returns the items of a Honeycomb, which the application
// changes with Set as items come and go.
func NewHoneycombItems(items ...HoneycombItem) *ui.Signal[[]HoneycombItem] {
	// HoneycombItem holds functions, which cannot be compared: every Set tells
	// what follows the items.
	return ui.NewSignalFunc(items, func(a, b []HoneycombItem) bool { return false })
}

// Honeycomb draws the items as a honeycomb, as on a watch face, in a view that
// fills the width and grows into the height of its column. The honeycomb is
// magnified most in the middle of the view, shifted by OffsetY, so items and
// the space between them shrink smoothly the further out they are, and shrink
// further and fade out as they near the edge of the view. The honeycomb lies
// on the surface of a ball behind it, so each item turns away from the viewer
// the further out it is, and dragging it pans over that ball. The item nearest
// the middle wears a ring in its own color or the theme's accent, and its
// caption under it.
//
// Dragging the items, or scrolling over them, pans the honeycomb, which then
// settles with the item nearest the middle centered and chosen; choosing an
// item, here or elsewhere, pans it over to center that item. The keyboard
// reaches every item and pans to the focused one. A choice by input sets
// HoneycombOptions.Selected and runs OnChange of the returned element.
//
// Applications own the items, their decoded images, labels, selected ID and any
// action a choice triggers. Items without a Content or Image builder draw
// nothing. A cell takes the structure of its item, its Content, Image, Images
// and Overlay, as the item comes; the rest follows the items. Call Honeycomb
// within a bounded parent; the view takes its height from the space left to
// it, keeping at least two rows visible.
func Honeycomb(options HoneycombOptions) ui.Element {
	c := ui.Current()
	if options.Items == nil {
		options.Items = NewHoneycombItems()
	}
	if options.Selected == nil {
		options.Selected = ui.NewSignal("")
	}
	hc := &honeycomb{
		c: c, options: options, items: options.Items, selected: options.Selected,
		curvature: honeycombCurvature(options.Curvature),
		atX:       ui.NewAnimated(0, honeycombGlide), atY: ui.NewAnimated(0, honeycombGlide),
		hover: ui.NewSignal(""), grabbing: ui.NewSignal(false),
		rows: map[string]*ui.Memo[honeycombGeo]{},
	}
	hc.metrics = ui.NewMemo(func() honeycombMetrics { return honeycombMetricsFor(c.Theme(), options.Gap) })
	hc.ids = ui.NewMemoFunc(func() []string {
		items := hc.items.Get()
		ids := make([]string, len(items))
		for i, item := range items {
			ids[i] = item.ID
		}
		return ids
	}, slices.Equal)
	// Cells are laid out one DIP apart: the pan and the cells move together
	// when a new spacing, from the theme or the gap, scales the honeycomb.
	hc.cells = ui.NewMemoFunc(func() []honeycombPoint { return honeycombCells(len(hc.ids.Get()), 1) },
		slices.Equal)
	hc.selIndex = ui.NewMemo(func() int { return slices.Index(hc.ids.Get(), hc.selected.Get()) })
	hc.middle = ui.NewMemo(func() int { return hc.nearest(honeycombPoint{hc.atX.Get(), hc.atY.Get()}) })

	view := ui.Box().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Grow(1), s.Shrink(1), s.Overflow(s.Clip),
		themed(func(t *ui.Theme) s.Attr {
			m := honeycombMetricsFor(t, options.Gap)
			return s.Of(s.Height(m.height), s.MinHeight(m.minHeight))
		}),
		s.Dynamic(func() s.Attr {
			if hc.grabbing.Get() {
				return s.Cursor(s.CursorGrabbing)
			}
			return s.Of()
		}))
	hc.view, hc.size = view, view.Size()
	// The view's size is the last frame's layout, which the first frame lacks:
	// it hides the items rather than show them fading at a guessed edge. The
	// items hang from the middle of the view, so a resize keeps them centered;
	// their fading at its edge follows a frame later.
	view.Style(s.Invisible(func() bool { return hc.size.Get().Width == 0 }))
	hc.attachInput()
	view.Children(func() {
		ui.Show(func() bool { return hc.selIndex.Get() >= 0 }, hc.build)
	})
	return view
}

// build makes the items, once one is selected: they hang from the middle of
// the view, offset by OffsetY.
func (hc *honeycomb) build() {
	// The pan starts at the selection, and goes to it as it changes, unless
	// the pointer holds the honeycomb.
	first := true
	ui.Watch(func() honeycombPoint {
		cells, i := hc.cells.Get(), hc.selIndex.Get()
		if i < 0 || i >= len(cells) {
			return honeycombPoint{}
		}
		return cells[i]
	}, func(to, _ honeycombPoint) {
		switch {
		case first:
			first = false
			hc.atX.Jump(to.x)
			hc.atY.Jump(to.y)
		case !hc.pressed:
			hc.glide(to)
		}
	})
	ui.Box().Style(s.Position(s.Absolute), s.Left(s.Percent(50)), s.Top(s.Percent(50)), s.Width(0), s.Height(0)).Children(func() {
		ui.For(hc.ids, func(id string) string { return id }, hc.item)
	})
}

// honeycomb is the state of a Honeycomb. Its fields other than signals and
// memos belong to the main thread, where handlers and effects run.
type honeycomb struct {
	c         *ui.Context
	options   HoneycombOptions
	items     *ui.Signal[[]HoneycombItem]
	selected  *ui.Signal[string]
	curvature float32

	view ui.Element
	size ui.Reader[ui.Size]
	ids  *ui.Memo[[]string]
	// cells are the centers of the cells, in cells apart; atX and atY the cell
	// in the middle of the view.
	cells    *ui.Memo[[]honeycombPoint]
	metrics  *ui.Memo[honeycombMetrics]
	selIndex *ui.Memo[int]
	middle   *ui.Memo[int]
	atX, atY *ui.Animated
	// hover is the item under the pointer, and grabbing whether the pointer
	// drags the items.
	hover    *ui.Signal[string]
	grabbing *ui.Signal[bool]
	// rows tells where each item is drawn, for the pointer.
	rows map[string]*ui.Memo[honeycombGeo]

	// The pointer pressing the view.
	pressed        bool
	lastX, lastY   float32
	travel, vx, vy float32
	moved          time.Time
	cancelSettle   func()
	// at is the pointer's last place in the view, for the menu a secondary
	// click opens.
	atPointer ui.Point
	// focus is the item the keyboard last panned to.
	focus string
}

// honeycombGeo is where an item is drawn: its center from the middle of the
// view and its size, how opaque it is, and how far it turns on the ball.
type honeycombGeo struct {
	x, y, size, opacity float32
	// angle is the direction of the item's distance from the middle, in
	// degrees, and cos the squash along it.
	angle, cos float32
}

var honeycombGlide = ui.Animation{Duration: honeycombDuration, Ease: ui.EaseInOut}

// glide eases the pan to the cell to, unless it is going there already.
func (hc *honeycomb) glide(to honeycombPoint) {
	if hc.atX.Target() == to.x && hc.atY.Target() == to.y {
		return
	}
	hc.atX.Animate(to.x, honeycombGlide)
	hc.atY.Animate(to.y, honeycombGlide)
}

func (hc *honeycomb) at() honeycombPoint { return honeycombPoint{hc.atX.Peek(), hc.atY.Peek()} }

// nearest returns the index of the cell nearest to the point at.
func (hc *honeycomb) nearest(at honeycombPoint) int {
	best, far := 0, math.Inf(1)
	for i, c := range hc.cells.Get() {
		if d := math.Hypot(float64(c.x-at.x), float64(c.y-at.y)); d < far {
			best, far = i, d
		}
	}
	return best
}

// choose pans to the item with id and sets it as the selection, unless it is
// selected already; it pans back to it then.
func (hc *honeycomb) choose(id string) {
	i := slices.Index(hc.ids.Peek(), id)
	if i < 0 {
		return
	}
	hc.glide(hc.cells.Peek()[i])
	if id == hc.selected.Peek() {
		return
	}
	hc.selected.Set(id)
	hc.view.SetChanged()
}

// hit returns the ID of the round item drawn at x, y of the view, the nearest
// if several are.
func (hc *honeycomb) hit(x, y float32) string {
	size := hc.size.Peek()
	id, best := "", float32(math.Inf(1))
	for _, other := range hc.ids.Peek() {
		row := hc.rows[other]
		if row == nil {
			continue
		}
		g := row.Peek()
		if g.opacity <= .15 {
			continue
		}
		d := float32(math.Hypot(float64(x-size.Width/2-g.x), float64(y-size.Height/2-g.y)))
		if d <= g.size/2 && d < best {
			id, best = other, d
		}
	}
	return id
}

// pan moves the pan by dx, dy DIPs, less past the edge of the honeycomb.
func (hc *honeycomb) pan(dx, dy float32) {
	lo, hi := honeycombBounds(hc.cells.Peek())
	spacing := hc.metrics.Peek().spacing
	past := func(v, lo, hi, d float32) float32 {
		if (v < lo && d < 0) || (v > hi && d > 0) {
			return d * honeycombRubber
		}
		return d
	}
	at := hc.at()
	hc.atX.Jump(at.x + past(at.x, lo.x, hi.x, dx)/spacing)
	hc.atY.Jump(at.y + past(at.y, lo.y, hi.y, dy)/spacing)
}

// drag is how far the pan moves for each DIP the pointer travels, so the
// middle of the view, magnified by the curvature, follows the pointer.
func (hc *honeycomb) drag() float32 {
	return 1 / (1 + (honeycombLarge/float32(honeycombSmall)-1)*min(hc.curvature, 1))
}

// attachInput makes the view take the pointer: it pans and chooses. The items
// let the pointer through to it.
func (hc *honeycomb) attachInput() {
	hc.view.DragAxis(s.Horizontal, s.Vertical).OnPointer(func(ev ui.PointerEvent) {
		hc.atPointer = ui.Point{X: ev.X, Y: ev.Y}
		if ev.Button != 0 || len(hc.ids.Peek()) < 1 {
			return
		}
		now := hc.c.Now()
		switch ev.Kind {
		case ui.PointerPress:
			// A press catches a moving honeycomb.
			hc.pressed = true
			hc.atX.Stop()
			hc.atY.Stop()
			hc.lastX, hc.lastY, hc.travel, hc.vx, hc.vy, hc.moved = ev.X, ev.Y, 0, 0, 0, now
			if hc.options.OnPress != nil {
				hc.options.OnPress()
			}
		case ui.PointerMove:
			if !hc.pressed {
				return
			}
			dx, dy := ev.X-hc.lastX, ev.Y-hc.lastY
			hc.lastX, hc.lastY = ev.X, ev.Y
			hc.travel += float32(math.Hypot(float64(dx), float64(dy)))
			// The magnified middle follows the pointer.
			k := hc.drag()
			hc.pan(-dx*k, -dy*k)
			if dt := float32(now.Sub(hc.moved).Seconds()); dt > 0 {
				// The speed of the last moves, smoothed.
				hc.vx = .7*(-dx/dt) + .3*hc.vx
				hc.vy = .7*(-dy/dt) + .3*hc.vy
			}
			hc.moved = now
			hc.grabbing.Set(hc.travel >= honeycombTap)
		case ui.PointerRelease, ui.PointerCancel:
			if !hc.pressed {
				return
			}
			hc.pressed = false
			hc.grabbing.Set(false)
			canceled := ev.Kind == ui.PointerCancel
			if hc.travel < honeycombTap {
				if !canceled {
					if id := hc.hit(ev.X, ev.Y); id != "" {
						hc.choose(id)
					}
				}
				return
			}
			if canceled || now.Sub(hc.moved) > 80*time.Millisecond {
				// Held still before letting go, or the system took the press.
				hc.vx, hc.vy = 0, 0
			}
			// A drag let go goes on at its speed and eases to a stop on the item
			// nearest where it would come to rest.
			spacing := hc.metrics.Peek().spacing
			at := hc.at()
			i := hc.nearest(honeycombPoint{at.x + hc.vx*honeycombInertia/spacing, at.y + hc.vy*honeycombInertia/spacing})
			hc.choose(hc.ids.Peek()[i])
		}
	})
	hc.view.OnPointerMove(func(x, y float32) {
		hc.atPointer = ui.Point{X: x, Y: y}
		hc.hover.Set(hc.hit(x, y))
	})
	hc.view.OnHover(func(in bool) {
		if !in {
			hc.hover.Set("")
		}
	})
	hc.view.OnScroll(func(ev ui.ScrollEvent) bool {
		if len(hc.ids.Peek()) < 2 {
			return false
		}
		hc.atX.Stop()
		hc.atY.Stop()
		k := hc.drag()
		hc.pan(ev.DX*k, ev.DY*k)
		// Scrolling settles on the item nearest the middle once it has stopped.
		if hc.cancelSettle != nil {
			hc.cancelSettle()
		}
		hc.cancelSettle = hc.c.After(honeycombSettle, func() {
			if ids := hc.ids.Peek(); !hc.pressed && len(ids) > 0 {
				hc.choose(ids[hc.nearest(hc.at())])
			}
		})
		return true
	})
	// The menu of the item a secondary click is over; the keyboard opens the
	// menu of the item with the focus.
	hc.view.ContextMenu(func(m *ui.Menu) {
		id := hc.hit(hc.atPointer.X, hc.atPointer.Y)
		for _, item := range hc.items.Peek() {
			if item.ID == id && item.Menu != nil {
				item.Menu(m)
			}
		}
	})
}

// item makes the cell of the item with id, and its caption.
func (hc *honeycomb) item(id string) {
	// The item is looked up as it changes, and kept as it was while its cell
	// leaves.
	current := HoneycombItem{ID: id}
	item := ui.NewMemoFunc(func() HoneycombItem {
		for _, it := range hc.items.Get() {
			if it.ID == id {
				current = it
				break
			}
		}
		return current
	}, func(a, b HoneycombItem) bool { return false })
	first := item.Peek()
	position := 0
	ix := ui.NewMemo(func() int {
		if i := slices.Index(hc.ids.Get(), id); i >= 0 {
			position = i
		}
		return position
	})
	// The item slides to its cell when items before it come or go.
	cell := func(pick func(honeycombPoint) float32) *ui.Animated {
		return ui.AnimateTo(func() float32 {
			cells := hc.cells.Get()
			if len(cells) == 0 {
				return 0
			}
			return pick(cells[min(ix.Get(), len(cells)-1)])
		}, honeycombGlide)
	}
	cellX := cell(func(p honeycombPoint) float32 { return p.x })
	cellY := cell(func(p honeycombPoint) float32 { return p.y })

	geo := ui.NewMemo(func() honeycombGeo {
		m, curvature := hc.metrics.Get(), hc.curvature
		dx, dy := (cellX.Get()-hc.atX.Get())*m.spacing, (cellY.Get()-hc.atY.Get())*m.spacing
		d := float32(math.Hypot(float64(dx), float64(dy)))
		g := honeycombGeo{y: hc.options.OffsetY}
		if d > 0 {
			f := m.magnified(d, curvature) / d
			g.x, g.y = dx*f, g.y+dy*f
		}
		// How far into the inset along the edge, rounded at the corners as on a
		// watch face, from 0 inside it to 1 at the edge. Within the inset, a
		// cell's spacing, scaled by the curvature as items further round the
		// ball fall away sooner, items shrink and fade out; the inset is less in
		// a view too small for it, and none on a flat honeycomb.
		width, height := m.width, m.height
		if v := hc.size.Get(); v.Width > 0 {
			width, height = v.Width, v.Height
		}
		edge := min(m.edge*curvature, width/2, height/2)
		cx, cy := width/2+g.x, height/2+g.y
		ox, oy := max(edge-cx, cx-width+edge, 0), max(edge-cy, cy-height+edge, 0)
		out := min(float32(math.Hypot(float64(ox), float64(oy)))/max(edge, 1), 1)
		g.size = m.tiny + (m.size(d, curvature)-m.tiny)*(1-out)
		g.opacity = 1 - honeycombRamp(out, .35, .85)
		if tilt := m.tiltAt(d, curvature); tilt > 0 && d > 0 {
			g.angle = float32(math.Atan2(float64(dy), float64(dx)) * 180 / math.Pi)
			g.cos = float32(math.Cos(float64(tilt) * math.Pi / 180))
		}
		return g
	})
	hc.rows[id] = geo
	ui.OnCleanup(func() {
		if hc.rows[id] == geo {
			delete(hc.rows, id)
		}
	})
	// The ring passes from item to item as the honeycomb pans. It is painted
	// over the item rather than set as a border, which would take room within
	// the cell and push the item off center.
	ring := ui.AnimateTo(func() float32 {
		if hc.middle.Get() == ix.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: honeycombDuration / 2, Ease: ui.EaseInOut, NonMotion: true})
	focused := ui.NewSignal(false)

	// Every item keeps its button, faded out or not, so the keyboard reaches
	// each one and pans the honeycomb to it. Items fade in and out as they are
	// added and removed. Round cells, as on a watch face, but not clipped: a
	// rounded clip under the ball's transform would take a mask the GPU makes
	// anew every frame. Items draw their own circle instead. The view takes
	// the pointer, so a cell taking it would not drag.
	b := ui.ButtonBase().Style(
		s.Background(s.Transparent), s.Position(s.Absolute),
		s.Dynamic(func() s.Attr {
			g := geo.Get()
			attrs := s.Of(s.Left(g.x-g.size/2), s.Top(g.y-g.size/2), s.Width(g.size), s.Height(g.size))
			if g.cos == 0 {
				return attrs
			}
			// Turn the item on the ball's surface, so dragging pans over it: squash
			// it along the direction of its distance from the middle.
			return s.Of(attrs, ui.Transforms([]s.Transform{{Rotate: -g.angle}, {ScaleX: g.cos, ScaleY: 1}, {Rotate: g.angle}}))
		}),
		ui.LiveOpacity(func() float32 {
			o := geo.Get().opacity
			if id != hc.selected.Get() && (hc.hover.Get() == id || focused.Get()) {
				o = min(1, o+.25)
			}
			return o
		}),
		ui.Animate(&ui.Transition{Animation: honeycombGlide, Colors: true}),
		s.Enter(s.Opacity(0), s.Scale(.5)), s.Exit(s.Opacity(0), s.Scale(.5)))
	b.PassThrough(true)
	b.Label(func() string {
		if id == hc.selected.Get() && hc.options.SelectedLabel != "" {
			return hc.options.SelectedLabel
		}
		return item.Get().Label
	})
	b.OnClick(func() { hc.choose(id) })
	b.OnFocus(func(in bool) {
		focused.Set(in)
		cell := func() honeycombPoint { return hc.cells.Peek()[min(ix.Peek(), len(hc.cells.Peek())-1)] }
		switch {
		case in:
			hc.focus = id
			hc.glide(cell())
		case hc.focus == id:
			// Leaving the items pans back to the chosen one, unless another
			// item has taken focus already.
			hc.focus = ""
			if i := hc.selIndex.Peek(); i >= 0 {
				hc.glide(hc.cells.Peek()[i])
			}
		}
	})
	if first.Menu != nil {
		b.ContextMenu(func(m *ui.Menu) {
			if menu := item.Peek().Menu; menu != nil {
				menu(m)
			}
		})
	}

	// drawRing draws the ring round a circle of the cell, in a layer of its
	// own between the item and its overlay, so an overlay can sit on top of it.
	drawRing := func(place s.Attr) {
		layer := ui.Box().Style(s.Position(s.Absolute), place)
		layer.Draw(func(p *ui.Painter, r ui.Rect) {
			color := s.Palette.Accent
			if it := item.Peek(); it.Ring.A > 0 {
				color = it.Ring
			}
			if col := color.Alpha(ring.Peek() * honeycombRingOpacity); col.A > 0 {
				p.Border(r, col, hc.metrics.Peek().ring, r.W/2)
			}
		})
		ui.Effect(func() {
			ring.Get()
			layer.Repaint()
		})
	}
	ringAt := func(x, y, size float32) {
		drawRing(s.Of(s.Left(x), s.Top(y), s.Width(size), s.Height(size)))
	}
	content, image, images, overlay := first.Content, first.Image, first.Images, first.Overlay
	if len(images) == 1 {
		content, image, images = images[0].Content, images[0].Image, nil
	}
	b.Children(func() {
		switch {
		case len(images) > 1 || content != nil:
			// Content is built at the size of the cell, whole as the cell
			// resizes with a pan.
			ui.DynamicOn(func() float32 { return geo.Get().size }, func(size float32) {
				if len(images) > 1 {
					honeycombGroup(images, size, ringAt)
				} else {
					content(size)
					ringAt(0, 0, size)
				}
				if overlay != nil {
					overlay(size)
				}
			})
			return
		}
		Image(image).Fit(ui.Cover).Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Percent(100)), s.Height(s.Percent(100)),
			s.Dynamic(func() s.Attr { return s.Radius(geo.Get().size / 2) }))
		drawRing(s.Of(s.Left(0), s.Top(0), s.Width(s.Percent(100)), s.Height(s.Percent(100))))
		if overlay != nil {
			ui.DynamicOn(func() float32 { return geo.Get().size }, overlay)
		}
	})

	// The caption follows the items, so it lies over the items below its own;
	// the pointer passes through it to the items. It centers its label in a row
	// of the widest a label may be.
	ui.Show(func() bool { return item.Get().Caption != "" && ring.Get() > 0 }, func() {
		ui.Row().Style(
			s.Position(s.Absolute), s.Justify(s.Center), s.ZIndex(1),
			s.Dynamic(func() s.Attr {
				m, g := hc.metrics.Get(), geo.Get()
				return s.Of(s.Left(g.x-m.captionWidth/2), s.Top(g.y+g.size/2+m.captionGap), s.Width(m.captionWidth))
			}),
			ui.LiveOpacity(func() float32 { return ring.Get() * geo.Get().opacity })).PassThrough(true).Children(func() {
			ui.Row().Style(
				s.MinWidth(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text), s.FontWeight(500),
				themed(func(t *ui.Theme) s.Attr {
					return s.Of(s.Padding(t.Space(.5), t.Space(2)), s.Radius(t.Space(3)), s.FontSize(t.FontSize-1),
						s.Shadow(s.BoxShadow{Y: t.Space(.5), Blur: t.Space(2), Color: s.RGBA(0, 0, 0, .1)}))
				})).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)}).
				PassThrough(true).Children(func() {
				ui.Text(func() string { return item.Get().Caption }).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).Unselectable().PassThrough(true)
			})
		})
	})
}

// honeycombSpot is a circle of a cell's group of images: its center and
// radius in fractions of the cell's radius, from its middle.
type honeycombSpot struct{ x, y, r float32 }

// honeycombGroups lay out a group of images by how many a cell shows, from
// back to front: the last, the group's first image, is the largest. A fourth
// spot, smaller and over the front one's right edge, holds a fourth image or
// the badge counting the rest. They stay clear of the cell's edge.
var honeycombGroups = [][]honeycombSpot{
	2: {{-.3, -.26, .46}, {.24, .26, .54}},
	3: {{-.36, -.3, .4}, {.34, -.34, .38}, {-.02, .3, .5}},
	4: {{-.36, -.3, .4}, {.34, -.34, .38}, {-.02, .3, .5}, {.52, .3, .24}},
}

// honeycombGroup draws a cell's images overlapping in a cell of size, each
// edged in the theme's background and ringed by ring, so the edges part the
// images and the ring follows every one.
func honeycombGroup(images []HoneycombImage, size float32, ring func(x, y, size float32)) {
	n := len(images)
	spots := honeycombGroups[min(n, len(honeycombGroups)-1)]
	// The first image lies in front, so the others fill the spots behind it
	// in their order.
	order := append(slices.Clone(images[1:min(n, 3)]), images[0])
	if n == 4 {
		order = append(order, images[3])
	}

	edge := max(1, size*.03)
	for i, spot := range spots {
		d := size * spot.r
		x, y := size/2*(1+spot.x)-d/2, size/2*(1+spot.y)-d/2
		inner := d - 2*edge
		ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(d), s.Height(d), s.Radius(d/2), s.Background(s.Palette.Background), s.Padding(edge), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			switch {
			case i == len(order):
				// The badge's text takes whole sizes: the honeycomb resizes
				// cells every frame of a pan, and each fractional size would
				// load another font.
				ui.Box().Style(s.Width(inner), s.Height(inner), s.Radius(inner/2), s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					Text("+"+strconv.Itoa(n-3)).Style(s.SingleLine(true), s.FontSize(float32(math.Round(float64(inner*.5)))),
						s.FontWeight(600), s.TextColor(s.Palette.AccentText)).Unselectable()
				})
			case order[i].Content != nil:
				order[i].Content(inner)
			default:
				Image(order[i].Image).Fit(ui.Cover).Style(s.Width(inner), s.Height(inner), s.Radius(inner/2))
			}
		})
		ring(x, y, d)
	}
}

// honeycombPoint is a point of the honeycomb, from its first cell.
type honeycombPoint struct{ x, y float32 }

// honeycombCells returns the centers of n cells of a honeycomb with rows of
// cells, filling outwards from the first in a circle.
func honeycombCells(n int, spacing float32) []honeycombPoint {
	type cell struct {
		p           honeycombPoint
		dist, angle float64
	}
	var cells []cell
	for rings := 1; len(cells) < n; rings *= 2 {
		cells = cells[:0]
		for row := -rings; row <= rings; row++ {
			for col := -rings - 1; col <= rings+1; col++ {
				// Every other row is offset by half a cell.
				x := (float64(col) + float64(row&1)/2) * float64(spacing)
				y := float64(row) * float64(spacing) * math.Sqrt(3) / 2
				angle := math.Atan2(y, x)
				if angle < 0 {
					angle += 2 * math.Pi
				}
				cells = append(cells, cell{honeycombPoint{float32(x), float32(y)}, math.Hypot(x, y), angle})
			}
		}
		// Only cells nearer than the nearest beyond the rings are sure to be
		// among the nearest.
		reach := float64(rings) * float64(spacing) * math.Sqrt(3) / 2
		cells = slices.DeleteFunc(cells, func(c cell) bool { return c.dist > reach })
	}
	slices.SortStableFunc(cells, func(a, b cell) int {
		if d := a.dist - b.dist; math.Abs(d) > 1e-6 {
			return int(math.Copysign(1, d))
		}
		if a.angle < b.angle {
			return -1
		}
		if a.angle > b.angle {
			return 1
		}
		return 0
	})
	points := make([]honeycombPoint, n)
	for i := range points {
		points[i] = cells[i].p
	}
	return points
}

// honeycombBounds returns the corners of the rectangle around the cells'
// centers, within which the pan stays.
func honeycombBounds(cells []honeycombPoint) (lo, hi honeycombPoint) {
	for i, p := range cells {
		if i == 0 {
			lo, hi = p, p
		}
		lo = honeycombPoint{min(lo.x, p.x), min(lo.y, p.y)}
		hi = honeycombPoint{max(hi.x, p.x), max(hi.y, p.y)}
	}
	return lo, hi
}

// size is the size of an item d from the middle of the view, unmagnified, as
// the lens of a honeycomb of the given curvature magnifies it.
func (m honeycombMetrics) size(d, curvature float32) float32 {
	return m.lens(curvature, m.small, func(fall float32) float32 {
		return m.tiny + (m.large-m.tiny)*float32(math.Exp(float64(-d/fall)))
	})
}

// tiltAt is how far, in degrees, an item d from the middle of the view turns
// away from the viewer: it faces the viewer in the middle and turns up to
// honeycombTilt, scaled by curvature, as it nears the edge, as the surface of
// a ball does.
func (m honeycombMetrics) tiltAt(d, curvature float32) float32 {
	return min(honeycombTilt*curvature*(1-float32(math.Exp(float64(-d/m.tiltFall)))), honeycombTiltMax)
}

// honeycombCurvature resolves HoneycombOptions.Curvature: zero is 1, negative
// is flat and the rest is at most honeycombCurvatureMax.
func honeycombCurvature(v float32) float32 {
	switch {
	case v == 0:
		return 1
	case v < 0 || math.IsNaN(float64(v)):
		return 0
	}
	return min(v, honeycombCurvatureMax)
}

// honeycombGapFor resolves HoneycombOptions.Gap: zero is honeycombGap,
// negative is none and the rest is at most honeycombGapMax.
func honeycombGapFor(v float32) float32 {
	switch {
	case v == 0:
		return honeycombGap
	case v < 0 || math.IsNaN(float64(v)):
		return 0
	}
	return min(v, honeycombGapMax)
}

// magnified is how far from the middle of the view a point d from it,
// unmagnified, is drawn: the space up to it, magnified as the items there.
func (m honeycombMetrics) magnified(d, curvature float32) float32 {
	return m.lens(curvature, d, func(fall float32) float32 {
		e := float32(math.Exp(float64(-d / fall)))
		return (m.tiny*d + (m.large-m.tiny)*fall*(1-e)) / m.small
	})
}

// lens applies the curvature to a measure of the lens, given as a function of
// its fall: below 1 the lens weakens towards flat, the measure unmagnified,
// and above 1 it falls off sooner.
func (m honeycombMetrics) lens(curvature, flat float32, measure func(fall float32) float32) float32 {
	if curvature >= 1 {
		return measure(m.fall / curvature)
	}
	return flat + (measure(m.fall)-flat)*curvature
}

// honeycombRamp goes from 0 at from to 1 at to, smoothly.
func honeycombRamp(v, from, to float32) float32 {
	t := min(max((v-from)/(to-from), 0), 1)
	return t * t * (3 - 2*t)
}
