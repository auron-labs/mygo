package ui

import (
	"slices"

	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/internal/text"
	"github.com/auron-labs/mygo/style"
)

// autofills is the window's marked text inputs (TextInputElement.Autofill),
// which it tells a phone's surface about after each frame, so that the
// system's password managers can see and fill a whole sign-in form. It is
// made the first time an input is marked, and an engine field, so apps
// without a marked input link none of it.
type autofills struct {
	e      *engine
	inputs []*autofillInput
	nextID uint64
	placed []platform.AutofillField
}

// autofillInput is a marked input in a window.
type autofillInput struct {
	id   uint64
	node nodeID
	gen  uint32
	ed   *textEdit
	// seq is the last sequence number the host sent with an edit, echoed
	// back so a snapshot built before the edit cannot undo it; show counts
	// taps asking the host to bring the keyboard back; opacity is how
	// opaque the frame left its hole.
	seq     uint64
	show    uint32
	opacity float64
	client  *autofillClient
}

// autofillClient is the host's side of a marked input.
type autofillClient struct {
	a  *autofills
	in *autofillInput
}

func (c *autofillClient) SetText(text string, seq uint64) string {
	var out string
	e := c.a.e
	e.handle(func() {
		in := c.in
		if int(in.node) >= len(e.nodes) || !e.alive(in.node, in.gen) || in.ed == nil {
			out = text
			return
		}
		ed := in.ed
		if seq > in.seq {
			in.seq = seq
			e.mark(in.node, dirtyPaint)
		}
		if ed.readOnly || e.disabledIn(in.node, 0) {
			out = ed.whole()
			return
		}
		// As a user's edit: limits, OnChange, buffers and undo apply.
		ed.replaceAll(text)
		out = ed.whole()
	})
	return out
}

func (c *autofillClient) Focus() {
	e := c.a.e
	e.handle(func() {
		in := c.in
		if int(in.node) >= len(e.nodes) || !e.alive(in.node, in.gen) || in.ed == nil || in.ed.readOnly || e.disabledIn(in.node, 0) {
			return
		}
		e.setFocus(in.node, false)
	})
}

// autofills returns the window's registry, making it the first time.
func (e *engine) autofills() *autofills {
	if a, ok := e.autofill.(*autofills); ok {
		return a
	}
	a := &autofills{e: e, nextID: 2}
	e.autofill = a
	e.autofillPlace = a.place
	// A press on a field the host draws comes as WebViewPress, which leaves
	// the focus where it is and still closes what a press outside closes.
	// Web views' handler does that too, once the window has one.
	if e.events == nil || e.events[platform.WebViewPress] == nil {
		e.on(platform.WebViewPress, a.press)
	}
	return a
}

func (a *autofills) press(ev platform.SurfaceEvent) bool {
	e := a.e
	p := evPoint(ev)
	e.pointer, e.pointerIn = p, true
	e.setHover(e.hit(p))
	e.pressOutside(p)
	return false
}

// markedAutofill reports whether k marks an input for the form's autofill
// snapshot. Other kinds, and one-time codes, stay on the focused input's
// path.
func markedAutofill(k platform.AutofillKind) bool {
	switch k {
	case platform.AutofillUsername, platform.AutofillEmail, platform.AutofillPassword, platform.AutofillNewPassword:
		return true
	}
	return false
}

// markAutofill registers ed, or forgets it when k is not a kind that marks
// an input. Re-marking with another kind keeps its ID.
func (ed *textEdit) markAutofill(k platform.AutofillKind) {
	if ed.multi || !markedAutofill(k) {
		if ed.autofillID == 0 {
			return
		}
		ed.e.autofill.(*autofills).unregister(ed)
		return
	}
	a := ed.e.autofills()
	if ed.autofillID != 0 {
		// Already registered, now another kind: its host traits changed.
		ed.e.mark(ed.id, dirtyPaint)
		return
	}
	in := &autofillInput{id: a.nextID, node: ed.id, gen: ed.e.n(ed.id).gen, ed: ed, opacity: 1}
	a.nextID++
	in.client = &autofillClient{a: a, in: in}
	a.inputs = append(a.inputs, in)
	ed.autofillID = in.id
	if s := a.surface(); s != nil && s.NativeAutofill() {
		ed.autofillNative = true
		id := in
		ed.autofillHole = func(p *Painter, r Rect) {
			_, fade, ok := a.e.hole(p, id.node, r)
			if !ok {
				return
			}
			if !p.copying {
				id.opacity = float64(fade)
			}
		}
		ed.autofillShow = func() { id.show++ }
	}
	ed.e.x(ed.id).gone = func() { a.remove(ed) }
	ed.e.mark(ed.id, dirtyPaint|dirtyAccess)
}

// unregister takes a marked input out of the snapshot while its element
// lives, as marking it with another kind does.
func (a *autofills) unregister(ed *textEdit) {
	if a.drop(ed) {
		a.e.mark(ed.id, dirtyPaint|dirtyAccess)
	}
}

// remove takes a marked input out as its element goes.
func (a *autofills) remove(ed *textEdit) {
	a.drop(ed)
}

func (a *autofills) drop(ed *textEdit) bool {
	found := false
	for i, in := range a.inputs {
		if in.ed == ed {
			a.inputs = slices.Delete(a.inputs, i, i+1)
			found = true
			break
		}
	}
	if ed.autofillID != 0 {
		ed.autofillID = 0
		ed.autofillNative = false
		ed.autofillHole = nil
		ed.autofillShow = nil
		if int(ed.id) < len(a.e.ext) && a.e.ext[ed.id] != nil {
			a.e.ext[ed.id].gone = nil
		}
		found = true
	}
	return found
}

// surface returns the window's autofill surface, nil where it has none, as
// a Tester or a desktop.
func (a *autofills) surface() platform.AutofillSurface {
	h, ok := a.e.host.(interface {
		autofillSurface() platform.AutofillSurface
	})
	if !ok {
		return nil
	}
	return h.autofillSurface()
}

// place gives the surface the fields all marked inputs of the window show,
// in the order they paint, if that changed since the last frame.
func (a *autofills) place() {
	e := a.e
	s := a.surface()
	if s == nil {
		return
	}
	entries := slices.Clone(a.inputs)
	slices.SortStableFunc(entries, func(x, y *autofillInput) int {
		switch {
		case x.node == y.node:
			return 0
		case e.paintsBefore(x.node, y.node):
			return -1
		}
		return 1
	})
	var list []platform.AutofillField
	for _, in := range entries {
		if !e.alive(in.node, in.gen) || in.ed == nil || !e.shown(in.node) {
			continue
		}
		ed := in.ed
		if ed.readOnly {
			continue
		}
		focused := e.focused == in.node
		if e.paintStyle(in.node).Invisible {
			continue
		}
		pb, ok := e.placeBox(in.node)
		if !ok {
			continue
		}
		if !e.n(in.node).painted && !focused {
			continue
		}
		clip := pb.clip
		visible := pb.visible && visibleWithCovers(clip, pb.covers)
		if !visible {
			if !focused {
				continue
			}
			// The focused input stays in the snapshot, clipped away, or
			// the host would drop the keyboard's first responder as it
			// scrolls out of view mid-edit.
			clip = Rect{}
		}
		f := e.autofillField(in, clip, pb, visible)
		list = append(list, f)
	}
	if e.zoomed() {
		z := float64(e.zoom.z)
		for i := range list {
			f := &list[i]
			f.Frame = e.toWindow(f.Frame)
			f.Clip = e.toWindow(f.Clip)
			for j := range f.Covers {
				f.Covers[j] = e.toWindow(f.Covers[j])
			}
			f.FontSize *= z
		}
	}
	if slices.EqualFunc(list, a.placed, sameAutofill) {
		return
	}
	a.placed = list
	if h, ok := e.host.(interface {
		placeAutofill([]platform.AutofillField)
	}); ok {
		h.placeAutofill(list)
	}
}

// visibleWithCovers reports whether any part of r is outside covers.
func visibleWithCovers(r Rect, covers []platform.RectF) bool {
	if r.Empty() {
		return false
	}
	rects := []Rect{r}
	for _, cf := range covers {
		c := Rect{X: float32(cf.X), Y: float32(cf.Y), W: float32(cf.W), H: float32(cf.H)}
		var next []Rect
		for _, q := range rects {
			x0, y0 := max(c.X, q.X), max(c.Y, q.Y)
			x1, y1 := min(c.X+c.W, q.X+q.W), min(c.Y+c.H, q.Y+q.H)
			if x1 <= x0 || y1 <= y0 {
				next = append(next, q)
				continue
			}
			add := func(p Rect) {
				if p.W > 0 && p.H > 0 {
					next = append(next, p)
				}
			}
			if q.X < x0 {
				add(Rect{q.X, q.Y, x0 - q.X, q.H})
			}
			if x1 < q.X+q.W {
				add(Rect{x1, q.Y, q.X + q.W - x1, q.H})
			}
			if q.Y < y0 {
				add(Rect{x0, q.Y, x1 - x0, y0 - q.Y})
			}
			if y1 < q.Y+q.H {
				add(Rect{x0, y1, x1 - x0, q.Y + q.H - y1})
			}
		}
		rects = next
		if len(rects) == 0 {
			return false
		}
	}
	return len(rects) > 0
}

// autofillField builds the snapshot entry of in at clip.
func (e *engine) autofillField(in *autofillInput, clip Rect, pb placedBox, visible bool) platform.AutofillField {
	ed := in.ed
	id := in.node
	x := e.x(id)
	th := e.themeOf(id)
	ts := e.textStyleOf(id)
	textColor := th.Resolve(ts.color)
	placeholder := style.Palette.TextMuted
	if ts.placeholder.IsSet() {
		placeholder = ts.placeholder
	}
	placeholder = th.Resolve(placeholder)
	caret := style.Palette.Text
	if ts.caret.IsSet() {
		caret = ts.caret
	}
	caret = th.Resolve(caret)
	label := x.label
	if label == "" {
		label = ed.placeholder
	}
	covers := pb.covers
	if !visible {
		covers = nil
	}
	return platform.AutofillField{
		ID:               in.id,
		Node:             uint64(id),
		Traits:           ed.textTraits(),
		Value:            ed.whole(),
		Placeholder:      ed.placeholder,
		Label:            label,
		Disabled:         e.disabledIn(id, 0),
		Focused:          e.focused == id,
		Show:             in.show,
		Seq:              in.seq,
		Frame:            rectF(pb.frame),
		Clip:             rectF(clip),
		Covers:           covers,
		Opacity:          in.opacity,
		TextColor:        platform.Color{R: textColor.R, G: textColor.G, B: textColor.B, A: textColor.A},
		PlaceholderColor: platform.Color{R: placeholder.R, G: placeholder.G, B: placeholder.B, A: placeholder.A},
		CaretColor:       platform.Color{R: caret.R, G: caret.G, B: caret.B, A: caret.A},
		Background:       e.autofillBackground(id),
		FontSize:         float64(ts.ts.Size),
		FontWeight:       int(ts.ts.Weight),
		Align:            autofillAlign(ts.align, e.rtlAt(id)),
		Client:           in.client,
	}
}

// autofillBackground composites the flat backgrounds of id's ancestors and
// id, the color behind the text in a field the host draws. A gradient
// cannot be reproduced behind the text; its flat color, if any, is used.
func (e *engine) autofillBackground(id nodeID) platform.Color {
	var chain []nodeID
	for p := id; p != 0; p = e.n(p).parent {
		chain = append(chain, p)
	}
	var bg style.Color
	for i := len(chain) - 1; i >= 0; i-- {
		p := chain[i]
		if e.n(p).kind == kindGroup {
			continue
		}
		c := e.themeOf(p).Resolve(e.style(p).Background)
		if c.A == 0 {
			continue
		}
		if bg.A == 0 {
			bg = c
		} else {
			bg = c.Over(bg)
		}
	}
	return platform.Color{R: bg.R, G: bg.G, B: bg.B, A: bg.A}
}

func autofillAlign(a style.Alignment, rtl bool) platform.AutofillAlign {
	switch textAlign(a, rtl) {
	case text.Center:
		return platform.AutofillAlignCenter
	case text.End, text.Right:
		return platform.AutofillAlignRight
	}
	return platform.AutofillAlignLeft
}

func sameAutofill(a, b platform.AutofillField) bool {
	return a.ID == b.ID && a.Node == b.Node && a.Traits == b.Traits &&
		a.Value == b.Value && a.Placeholder == b.Placeholder && a.Label == b.Label &&
		a.Disabled == b.Disabled && a.Focused == b.Focused && a.Show == b.Show && a.Seq == b.Seq &&
		a.Frame == b.Frame && a.Clip == b.Clip && slices.Equal(a.Covers, b.Covers) &&
		a.Opacity == b.Opacity &&
		a.TextColor == b.TextColor && a.PlaceholderColor == b.PlaceholderColor &&
		a.CaretColor == b.CaretColor && a.Background == b.Background &&
		a.FontSize == b.FontSize && a.FontWeight == b.FontWeight && a.Align == b.Align &&
		a.Client == b.Client
}

func (h *windowHost) autofillSurface() platform.AutofillSurface {
	s, _ := h.conn.Surface.(platform.AutofillSurface)
	return s
}

func (h *windowHost) placeAutofill(fields []platform.AutofillField) {
	if s := h.autofillSurface(); s != nil {
		s.PlaceAutofill(fields)
	}
}
