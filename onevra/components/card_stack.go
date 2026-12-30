package components

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CardDecision is the side a card of a CardStack is sent to.
type CardDecision int

const (
	// CardLeft passes on a card, by its left action.
	CardLeft CardDecision = iota + 1
	// CardRight keeps it, by its right, primary action.
	CardRight
)

// CardStackItem is one card of a CardStack.
type CardStackItem struct {
	// ID identifies the card in CardStackState.Decisions. Keep IDs stable and
	// unique.
	ID string
	// Label is a short name for the card, such as "Lisbon", in its accessible
	// name and announcements.
	Label string
	// Content builds the card's face, which fills it. The stack takes the
	// pointer over the top card for its drag, so the content is presentation.
	// The card does not clip it: a clip that moves and turns with a drag
	// would take a mask rasterized anew every frame. Content reaching the
	// card's edges rounds its own corners to radius, the card's.
	Content func(radius float32)
}

// CardStackDecision is a card decided, by its ID.
type CardStackDecision struct {
	ID       string
	Decision CardDecision
}

// CardStackState is the application-owned progress of a CardStack.
type CardStackState struct {
	// Decisions are the cards decided so far, in order; the next card on top
	// is Items[len(Decisions)]. Appending, removing or clearing them, here or
	// by the stack's own input, throws cards off or brings them back. Made by
	// CardStack when nil; NewCardStackState makes a state with decisions.
	Decisions *ui.Signal[[]CardStackDecision]
}

// CardStackOptions configure a CardStack.
type CardStackOptions struct {
	Items []CardStackItem
	// LeftLabel and RightLabel name the actions on the buttons and on the
	// stamps a dragged card shows: "Pass" and "Keep" from Onevra's catalog
	// when empty.
	LeftLabel, RightLabel string
	// LeftOutcome and RightOutcome, the past tense of each action, such as
	// "skipped" and "shortlisted", phrase announcements; without them they
	// name the action.
	LeftOutcome, RightOutcome string
	// Label is the accessible name of the stack: "Cards" when empty.
	Label string
	// Empty, if set, builds what shows once every card is decided, given a
	// function that brings all cards back, in place of the default title and
	// Start over button.
	Empty func(reset func())
	// OnEvent, if set, runs with the change the stack's own input made to the
	// state: the card decided, undone or all cards brought back. Changes the
	// application makes to the decisions are not reported.
	OnEvent func(CardStackEvent)
}

// CardStackAction is what the stack's own input did.
type CardStackAction int

const (
	CardStackNone CardStackAction = iota
	// CardStackDecided decided the card ID.
	CardStackDecided
	// CardStackUndone brought the card ID back with its Decision undone.
	CardStackUndone
	// CardStackReset brought every card back.
	CardStackReset
)

// CardStackEvent reports a change the stack's input made to its state.
type CardStackEvent struct {
	Action   CardStackAction
	ID       string
	Decision CardDecision
}

const (
	// cardStackVisible cards are built in the stack; the last waits invisibly
	// one step behind and fades in as it rises.
	cardStackVisible = 4
	// Each card behind peeks cardStackPeek out below the one in front and is
	// cardStackShrink smaller.
	cardStackPeek   = 12
	cardStackShrink = .05
	// The cards behind rise cardStackLift stack steps while the top card is
	// dragged away, fully once it travelled cardStackLiftDistance.
	cardStackLift         = .4
	cardStackLiftDistance = 160
	// cardStackRotate is the degrees of turn per DIP of horizontal travel.
	cardStackRotate = .065
	// A release faster than cardStackFlick DIP/s throws the card even when it
	// moved only a little.
	cardStackFlick = 500
	// Vertical travel is no decision: past a small free zone it resists as a
	// rubber band.
	cardStackFreeY    = 48
	cardStackStretchY = 140
	// Stamps fade in between these distances of horizontal travel.
	cardStackStampFrom = 16
	cardStackStampTo   = 96
	// The stage is cardStackWidth wide at most and holds a card
	// cardStackHeight tall plus the edges peeking below it.
	cardStackWidth     = 320
	cardStackHeight    = 304
	cardStackPeekSpace = 24
	// cardStackStagger staggers cards dealt back by a reset.
	cardStackStagger = 60 * time.Millisecond
)

var (
	cardStackSmooth = ui.Animation{Spring: ui.SpringOptions{Duration: 480 * time.Millisecond}}
	cardStackMorph  = ui.Animation{Spring: ui.SpringOptions{Duration: 504 * time.Millisecond, Bounce: .16}}
	cardStackThrow  = ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond}}
	cardStackFade   = ui.Animation{Duration: 220 * time.Millisecond, Delay: 120 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)}
	cardStackEnter  = ui.CubicBezier(.16, 1, .3, 1)
)

type cardPoint struct{ x, y float32 }

// cardExit is where a thrown card left the screen, and its tilt.
type cardExit struct {
	x, y, tilt float32
}

// cardReturn brings a card back from its exit after delay.
type cardReturn struct {
	exit  cardExit
	delay time.Duration
}

type cardSample struct {
	t    time.Time
	x, y float32
}

// cardDrag is the pointer dragging the top card.
type cardDrag struct {
	id      string
	ox, oy  float32
	x, y    float32
	samples []cardSample
}

// cardRow is what the stack keeps of a card built in it.
type cardRow struct {
	x, y, opacity *ui.Animated
	// tilt is 1 when a drag tips the card the way the hand moves, and -1 the
	// other way.
	tilt *ui.Signal[float32]
}

// cardStack is the state of a CardStack. Its fields other than signals belong
// to the main thread, where handlers and effects run.
type cardStack struct {
	c       *ui.Context
	m       l10n.Messages
	state   *CardStackState
	options CardStackOptions
	items   []CardStackItem
	// left and right name the actions.
	left, right string

	stage ui.Element
	size  ui.Reader[ui.Size]
	// order lists the cards built, deepest first and then those in flight,
	// and flying those thrown whose flight has not ended.
	order, flying *ui.Signal[[]string]
	pos           *ui.Memo[int]
	// lift is how far the cards behind have risen, as the top card leaves.
	lift   *ui.Signal[float32]
	dragID *ui.Signal[string]

	rows      map[string]*cardRow
	returning map[string]cardReturn
	exits     map[string]cardExit
	flings    map[string]cardPoint
	drag      *cardDrag
	// touch is the raw finger dragging, where a touchscreen sends touches
	// instead of pointer drags.
	touch uint64
}

// NewCardStackState returns the state of a stack whose first cards are
// decided already.
func NewCardStackState(decisions ...CardStackDecision) *CardStackState {
	return &CardStackState{Decisions: ui.NewSignalFunc(decisions, slices.Equal)}
}

// CardStack shows a deck reviewed one card at a time: drag or flick the top
// card left or right, or use the buttons or the arrow keys, to decide it. The
// card follows the pointer with a tilt and a stamp naming the action, and a
// throw carries it off with the pointer's velocity while the cards behind
// rise. Undo, by its button, Backspace or Command/Ctrl+Z, flies the last card
// back from where it left; once all are decided, Start over deals them back.
//
// state holds the decisions, which applications own and may change;
// CardStackOptions.OnEvent reports the change the stack's own input made.
// Applications supply the cards' stable IDs, localized labels and content, and
// act on decisions. Items are read once, when the stack is built. Reduced
// Motion moves cards at once.
func CardStack(state *CardStackState, options CardStackOptions) ui.Element {
	c := ui.Current()
	m := l10n.In(c.Locale())
	if state.Decisions == nil {
		state.Decisions = ui.NewSignalFunc[[]CardStackDecision](nil, slices.Equal)
	}
	st := &cardStack{
		c: c, m: m, state: state, options: options, items: options.Items,
		left: options.LeftLabel, right: options.RightLabel,
		order: ui.NewSignalFunc[[]string](nil, slices.Equal), flying: ui.NewSignalFunc[[]string](nil, slices.Equal),
		lift: ui.NewSignal(float32(0)), dragID: ui.NewSignal(""),
		rows: map[string]*cardRow{}, returning: map[string]cardReturn{}, exits: map[string]cardExit{}, flings: map[string]cardPoint{},
	}
	if st.left == "" {
		st.left = m.Text("cardStackPass")
	}
	if st.right == "" {
		st.right = m.Text("cardStackKeep")
	}
	label := options.Label
	if label == "" {
		label = m.Text("cardStack")
	}
	st.pos = ui.NewMemo(func() int { return min(len(state.Decisions.Get()), len(st.items)) })
	st.refresh()
	known := []CardStackDecision(nil)
	ui.WatchFunc(state.Decisions.Get, func(decisions, _ []CardStackDecision) {
		st.reconcile(known, decisions)
		known = slices.Clone(decisions)
	}, slices.Equal)

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center),
		themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(5)) }))
	root.Children(func() {
		st.stage = ui.Box().Style(s.Width(s.Fill), themed(func(t *ui.Theme) s.Attr {
			unit := t.Space(.25)
			return s.Of(s.MaxWidth(cardStackWidth*unit), s.Height((cardStackHeight+cardStackPeekSpace)*unit))
		})).
			Focusable().FocusRing(false).Role(ui.RoleGroup).Label(label).
			Description(m.Format("cardStackHint", map[string]any{"left": strings.ToLower(st.left), "right": strings.ToLower(st.right)}))
		st.size = st.stage.Size()
		st.attachInput()
		st.stage.Style(s.Dynamic(func() s.Attr {
			if st.dragID.Get() != "" {
				return s.Cursor(s.CursorGrabbing)
			}
			return s.Of()
		}))
		st.stage.Children(func() {
			ui.For(st.order, func(id string) string { return id }, st.card)
			empty := ui.NewMemo(func() bool { return st.pos.Get() >= len(st.items) && len(st.flying.Get()) == 0 })
			ui.Show(empty, st.emptyPanel)
		})

		ui.Row().Style(s.Wrap(true), s.Justify(s.Center), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(2)) })).Children(func() {
			none := func() bool { return st.pos.Get() >= len(st.items) }
			cardStackButton(lucide.X, st.left, ButtonOutline, none).OnClick(func() { st.decide(CardLeft) })
			cardStackButton(lucide.RotateCcw, m.Text("cardStackUndo"), ButtonGhost, func() bool { return len(state.Decisions.Get()) == 0 }).OnClick(st.undo)
			cardStackButton(lucide.Check, st.right, ButtonPrimary, none).OnClick(func() { st.decide(CardRight) })
		})
	})
	return root
}

// unit is one design DIP scaled to the theme's spacing.
func (st *cardStack) unit() float32 { return st.c.Theme().Space(.25) }

func (st *cardStack) find(id string) int {
	return slices.IndexFunc(st.items, func(it CardStackItem) bool { return it.ID == id })
}

func (st *cardStack) emit(e CardStackEvent) {
	if st.options.OnEvent != nil {
		st.options.OnEvent(e)
	}
}

func (st *cardStack) decide(d CardDecision) {
	decisions := st.state.Decisions.Peek()
	p := min(len(decisions), len(st.items))
	if p >= len(st.items) {
		return
	}
	top := st.items[p]
	st.state.Decisions.Set(append(slices.Clone(decisions), CardStackDecision{top.ID, d}))
	st.emit(CardStackEvent{CardStackDecided, top.ID, d})
	action, outcome := st.left, st.options.LeftOutcome
	if d == CardRight {
		action, outcome = st.right, st.options.RightOutcome
	}
	text := st.m.Format("cardStackDecided", map[string]any{"label": top.Label, "action": action})
	if outcome != "" {
		text = st.m.Format("cardStackOutcome", map[string]any{"label": top.Label, "outcome": outcome})
	}
	st.c.Announce(text + " " + st.m.Format("cardStackRemaining", map[string]any{"count": len(st.items) - p - 1}))
}

func (st *cardStack) undo() {
	decisions := st.state.Decisions.Peek()
	n := len(decisions)
	if n == 0 {
		return
	}
	last := decisions[n-1]
	st.state.Decisions.Set(slices.Clone(decisions[:n-1]))
	st.emit(CardStackEvent{CardStackUndone, last.ID, last.Decision})
	if i := st.find(last.ID); i >= 0 {
		st.c.Announce(st.m.Format("cardStackRestored", map[string]any{"label": st.items[i].Label}))
	}
}

func (st *cardStack) reset() {
	if len(st.state.Decisions.Peek()) == 0 {
		return
	}
	st.state.Decisions.Set(nil)
	st.emit(CardStackEvent{Action: CardStackReset})
	st.c.Announce(st.m.Text("cardStackRestoredAll"))
}

// refresh lists the cards to build: the deepest of the visible ones first, the
// top card over it, and cards in flight over everything in the order they were
// thrown.
func (st *cardStack) refresh() {
	pos := min(len(st.state.Decisions.Peek()), len(st.items))
	end := min(pos+cardStackVisible, len(st.items))
	var ids []string
	for i := end - 1; i >= pos; i-- {
		ids = append(ids, st.items[i].ID)
	}
	for _, id := range st.flying.Peek() {
		if st.find(id) >= 0 && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	st.order.Set(ids)
}

// attachInput makes the stage take keys, the pointer and fingers.
func (st *cardStack) attachInput() {
	// Keys decide the top card or undo while the stage has the focus.
	st.stage.OnShortcut(0, ui.KeyLeft, func() { st.decide(CardLeft) })
	st.stage.OnShortcut(0, ui.KeyRight, func() { st.decide(CardRight) })
	st.stage.OnShortcut(0, ui.KeyBackspace, st.undo)
	st.stage.OnShortcut(ui.Cmd, ui.KeyZ, st.undo)
	st.stage.DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			st.down(ev.X, ev.Y)
		case ui.PointerMove:
			st.move(ev.X, ev.Y)
		case ui.PointerRelease:
			st.up(false)
		case ui.PointerCancel:
			st.up(true)
		}
	})
	// Linux and Windows report a finger's touches beside the scrolling they
	// make of it, where phones raise pointer drags: follow the touches, and
	// hold the page still meanwhile.
	st.stage.OnTouch(func(t ui.Touch) {
		switch t.Phase {
		case ui.TouchBegan:
			if st.touch == 0 && st.drag == nil {
				st.touch = t.ID
				st.down(t.StartX, t.StartY)
			}
		case ui.TouchMoved:
			if t.ID == st.touch {
				st.move(t.X, t.Y)
			}
		case ui.TouchEnded, ui.TouchCanceled:
			if t.ID == st.touch {
				st.up(t.Phase == ui.TouchCanceled)
				st.touch = 0
			}
		}
	})
	st.stage.OnScroll(func(ui.ScrollEvent) bool { return st.drag != nil })
}

// topCard is the card on top, which the pointer can drag.
func (st *cardStack) topCard() (id string, row *cardRow) {
	pos := st.pos.Peek()
	if pos >= len(st.items) {
		return "", nil
	}
	id = st.items[pos].ID
	return id, st.rows[id]
}

// down takes the pointer pressing the top card.
func (st *cardStack) down(px, py float32) {
	id, row := st.topCard()
	if row == nil {
		return
	}
	unit := st.unit()
	x, y := row.x.Peek(), row.y.Peek()
	height := cardStackHeight * unit
	if !(ui.Rect{X: x, Y: y, W: st.size.Peek().Width, H: height}).Contains(ui.Point{X: px, Y: py}) {
		return
	}
	st.drag = &cardDrag{
		id: id, ox: px - x, oy: py - cardUnresist(y, unit), x: x, y: y,
		samples: []cardSample{{st.c.Now(), px, py}},
	}
	st.dragID.Set(id)
	// Grabbing the top half tips the card the way the hand moves; the bottom
	// half tips it the other way.
	if cardAbs(x) < 2 {
		tilt := float32(1)
		if py >= y+height/2 {
			tilt = -1
		}
		row.tilt.Set(tilt)
	}
}

// move takes the pointer dragging the top card.
func (st *cardStack) move(px, py float32) {
	d := st.drag
	if d == nil {
		return
	}
	unit := st.unit()
	d.x, d.y = px-d.ox, cardResist(py-d.oy, unit)
	d.samples = append(d.samples, cardSample{st.c.Now(), px, py})
	if len(d.samples) > 12 {
		d.samples = d.samples[1:]
	}
	if row := st.rows[d.id]; row != nil {
		row.x.Jump(d.x)
		row.y.Jump(d.y)
	}
}

// up takes the pointer letting go of the card. A drag let go throws the card
// when it went far or was flicked, and otherwise, as when the system took the
// press, springs it home with its velocity.
func (st *cardStack) up(canceled bool) {
	d := st.drag
	if d == nil {
		return
	}
	st.drag = nil
	st.dragID.Set("")
	id, row := st.topCard()
	if row == nil || id != d.id {
		return
	}
	unit := st.unit()
	v := cardVelocity(d.samples, st.c.Now())
	dir := cardSign(d.x)
	width := st.size.Peek().Width
	flick := cardAbs(v.x) > cardStackFlick*unit && cardSign(v.x) == dir && cardAbs(d.x) > 12*unit
	far := cardAbs(d.x) > min(width*.35, 140*unit) && !(cardSign(v.x) == -dir && cardAbs(v.x) > 300*unit)
	if dir != 0 && !canceled && (flick || far) {
		st.flings[id] = v
		if dir > 0 {
			st.decide(CardRight)
		} else {
			st.decide(CardLeft)
		}
		return
	}
	row.back(v)
}

// reconcile follows changes to the decisions, by the stack or the
// application: cards newly decided are thrown, and cards whose decisions went
// away come back from where they left.
func (st *cardStack) reconcile(known, decisions []CardStackDecision) {
	p := 0
	for p < len(known) && p < len(decisions) && known[p] == decisions[p] {
		p++
	}
	removed, added := known[p:], decisions[p:]
	if len(removed) == 0 && len(added) == 0 {
		return
	}
	st.lift.Set(0)
	clear(st.returning)
	position := min(len(decisions), len(st.items))
	flying := slices.Clone(st.flying.Peek())
	for _, d := range added {
		if st.drag != nil && st.drag.id == d.ID {
			// A key or button decided the card mid-drag; the throw takes over.
			st.drag = nil
			st.dragID.Set("")
		}
		if row := st.rows[d.ID]; row != nil {
			if !slices.Contains(flying, d.ID) {
				flying = append(flying, d.ID)
			}
			st.throw(row, d.ID, d.Decision)
		}
	}
	// The deck deals itself back: the card that will sit deepest returns
	// first and the top card last.
	count := min(cardStackVisible, len(removed), len(st.items)-position)
	for _, d := range removed {
		flying = slices.DeleteFunc(flying, func(id string) bool { return id == d.ID })
		depth := st.find(d.ID) - position
		exit, ok := st.exits[d.ID]
		if !ok || depth < 0 || depth >= cardStackVisible {
			continue
		}
		var delay time.Duration
		if len(removed) > 1 {
			delay = time.Duration(max(count-1-depth, 0)) * cardStackStagger
		}
		if row := st.rows[d.ID]; row != nil {
			// Undone in flight: it turns around from where it is.
			st.home(row, delay)
			continue
		}
		st.returning[d.ID] = cardReturn{exit, delay}
	}
	st.flying.Set(flying)
	st.refresh()
}

// endFlight takes a card whose flight ended out of the stack.
func (st *cardStack) endFlight(id string) {
	st.flying.Set(slices.DeleteFunc(slices.Clone(st.flying.Peek()), func(other string) bool { return other == id }))
	st.refresh()
}

// throw sends a card off toward the side d: along the flick when it heads
// that way, otherwise along the drag, otherwise straight out.
func (st *cardStack) throw(row *cardRow, id string, d CardDecision) {
	unit := st.unit()
	dir := float32(-1)
	if d == CardRight {
		dir = 1
	}
	// Buttons and keys throw with a default flick; a drag keeps the pointer's
	// velocity.
	v, ok := st.flings[id]
	delete(st.flings, id)
	if !ok {
		v = cardPoint{dir * 900 * unit, -120 * unit}
	}
	cx, cy := row.x.Peek(), row.y.Peek()
	ux, uy := v.x, v.y
	if float32(math.Hypot(float64(ux), float64(uy))) < 200*unit || cardSign(ux) != dir {
		if cardAbs(cx) > 8*unit {
			ux, uy = cx, cy*.5
		} else {
			ux, uy = dir, -.12
		}
	}
	length := float32(math.Hypot(float64(ux), float64(uy)))
	if length == 0 {
		length = 1
	}
	ux, uy = ux/length, uy/length
	if cardAbs(ux) < .45 {
		ux = dir * .45
		uy = cardSign(uy) * float32(math.Sqrt(1-.45*.45))
		if uy == 0 {
			uy = -float32(math.Sqrt(1 - .45*.45))
		}
	}
	// Far enough to clear a typical column; the fade ends before the spring.
	width := st.size.Peek().Width
	if width == 0 {
		width = cardStackWidth * unit
	}
	reach := width * 1.6
	exit := cardExit{cx + ux*reach, cy + uy*reach, row.tilt.Peek()}
	st.exits[id] = exit
	throw := cardStackThrow
	throw.Spring.Velocity = v.x
	row.x.Animate(exit.x, throw)
	throw.Spring.Velocity = v.y
	row.y.Animate(exit.y, throw)
	row.opacity.Animate(0, cardStackFade)
}

// home brings a card back to its place after delay.
func (st *cardStack) home(row *cardRow, delay time.Duration) {
	move := cardStackSmooth
	move.Delay = delay
	row.x.Animate(0, move)
	row.y.Animate(0, move)
	row.opacity.Animate(1, ui.Animation{Duration: 160 * time.Millisecond, Ease: cardStackEnter, Delay: delay})
}

// back springs a card let go short of a decision to its place, going on at
// the velocity v of the pointer.
func (row *cardRow) back(v cardPoint) {
	move := cardStackMorph
	move.Spring.Velocity = v.x
	row.x.Animate(0, move)
	move.Spring.Velocity = v.y
	row.y.Animate(0, move)
}

// card builds one card: a slot that sinks and shrinks with its depth, and the
// card in it, which moves and turns as it is dragged and thrown.
func (st *cardStack) card(id string) {
	item := st.items[st.find(id)]
	index := st.find(id)
	decision := ui.NewMemo(func() CardDecision {
		for _, d := range st.state.Decisions.Get() {
			if d.ID == id {
				return d.Decision
			}
		}
		return 0
	})
	// depth is how many cards sit in front of this one; a card decided sits on
	// top, where it left.
	depthIndex := ui.NewMemo(func() int {
		if decision.Get() != 0 {
			return 0
		}
		return index - st.pos.Get()
	})
	interactive := ui.NewMemo(func() bool { return decision.Get() == 0 && depthIndex.Get() == 0 })
	row := &cardRow{
		x: ui.NewAnimated(0, cardStackSmooth), y: ui.NewAnimated(0, cardStackSmooth),
		opacity: ui.NewAnimated(1, cardStackFade), tilt: ui.NewSignal(float32(1)).OwnedWrite(),
	}
	st.rows[id] = row
	ui.OnCleanup(func() {
		if st.rows[id] == row {
			delete(st.rows, id)
		}
	})
	if ret, ok := st.returning[id]; ok {
		// Brought back by undo or a reset after it was gone: it comes back from
		// where it left.
		delete(st.returning, id)
		row.x.Jump(ret.exit.x)
		row.y.Jump(ret.exit.y)
		row.opacity.Jump(0)
		row.tilt.Set(ret.exit.tilt)
		st.home(row, ret.delay)
	}

	// The card leaves the stack once it has faded out.
	gone := ui.NewMemo(func() bool { return decision.Get() != 0 && row.opacity.Get() <= 0 && row.opacity.Settled() })
	ui.Watch(gone.Get, func(on, _ bool) {
		if on {
			st.endFlight(id)
		}
	})
	// The cards behind rise as the top card is dragged away or springs home.
	ui.Watch(func() float32 { return cardLift(row.x.Get(), row.y.Get(), st.unit()) }, func(lift, _ float32) {
		if interactive.Peek() {
			st.lift.Set(lift)
		}
	})

	// The slot springs toward its depth; while the top card is dragged away
	// the cards behind already start to rise.
	depth := ui.AnimateTo(func() float32 {
		target := float32(depthIndex.Get())
		if target > 0 {
			target -= st.lift.Get() * cardStackLift
		}
		return target
	}, cardStackSmooth)
	// Resting cards sit flat on their borders; a card in the hand or in flight
	// floats and casts a shadow.
	shadow := ui.AnimateTo(func() float32 {
		if st.dragID.Get() == id || decision.Get() != 0 {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1), NonMotion: true})

	slot := ui.Box().Key(id).Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Origin(.5, 1),
		themed(func(t *ui.Theme) s.Attr { return s.Height(cardStackHeight * t.Space(.25)) }),
		ui.LivePose(func() s.Transform {
			d := depth.Get()
			return s.Transform{Y: d * cardStackPeek * st.unit(), Scale: 1 - d*cardStackShrink}
		}),
		ui.LiveOpacity(func() float32 { return 1 - cardClamp(depth.Get()-(cardStackVisible-2)) }))
	slot.PassThrough(func() bool { return !interactive.Get() })

	radius := ui.Untrack(func() float32 { return ui.Current().Theme().Radius * 2 })
	slot.Children(func() {
		card := ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Radius(radius),
			ui.LiveOpacity(row.opacity),
			ui.LivePose(func() s.Transform {
				x := row.x.Get()
				return s.Transform{X: x, Y: row.y.Get(), Rotate: x / st.unit() * cardStackRotate * row.tilt.Get()}
			}),
			s.Dynamic(func() s.Attr {
				switch {
				case !interactive.Get():
					return s.Of()
				case st.dragID.Get() == id:
					return s.Cursor(s.CursorGrabbing)
				}
				return s.Cursor(s.CursorGrab)
			}))
		card.Role(ui.RoleGroup).Label(func() string {
			if !interactive.Get() {
				return ""
			}
			return st.m.Format("cardStackCard", map[string]any{"label": item.Label, "index": index + 1, "count": len(st.items)})
		})
		card.Children(func() {
			face := ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Radius(radius),
				s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
				s.Dynamic(func() s.Attr {
					if k := shadow.Get(); k > 0 {
						unit := st.unit()
						return s.Shadow(s.BoxShadow{Y: 12 * unit, Blur: 32 * unit, Color: s.RGBA(0, 0, 0, .16*k)})
					}
					return s.Of()
				}))
			face.Children(func() {
				if item.Content != nil {
					item.Content(radius)
				}
				// The cards behind darken a little with their depth.
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Radius(radius),
					s.Dynamic(func() s.Attr {
						a := float32(.035)
						if st.c.Theme().Dark {
							a = .22
						}
						return s.Background(s.RGBA(0, 0, 0, a*cardClamp(depth.Get()/2)))
					})).PassThrough(true)
				// The border goes over content reaching the edges.
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Radius(radius),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border)).PassThrough(true)
			})
			// Cards returning to the back of the stack carry no verdict.
			stamped := func(x float32) float32 {
				unit := st.unit()
				return cardClamp((x - cardStackStampFrom*unit) / ((cardStackStampTo - cardStackStampFrom) * unit))
			}
			verdict := func(dir float32) func() bool {
				return func() bool { return (interactive.Get() || decision.Get() != 0) && stamped(dir*row.x.Get()) > 0 }
			}
			ui.Show(verdict(1), func() {
				cardStamp(lucide.Check, st.right, s.Palette.Success, true, func() float32 { return stamped(row.x.Get()) })
			})
			ui.Show(verdict(-1), func() {
				cardStamp(lucide.X, st.left, s.Palette.TextMuted, false, func() float32 { return stamped(-row.x.Get()) })
			})
			// Keyboard focus on the stack outlines its top card.
			ui.Show(func() bool { return st.stage.FocusVisible() && interactive.Get() }, func() {
				ui.Box().Style(s.Position(s.Absolute), s.BorderWidth(2), s.BorderColor(s.Palette.Focus),
					themed(func(t *ui.Theme) s.Attr {
						o := 3*t.Space(.25) + 2
						return s.Of(s.Left(-o), s.Right(-o), s.Top(-o), s.Bottom(-o), s.Radius(radius+o))
					})).PassThrough(true)
			})
		})
	})
}

// emptyPanel is what shows once every card is decided.
func (st *cardStack) emptyPanel() {
	rise := ui.Untrack(func() float32 { return 8 * st.unit() })
	empty := ui.Column().Key("empty").Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Height(cardStackHeight*t.Space(.25)), s.Gap(t.Space(3)), s.Padding(t.Space(6)), s.Radius(t.Radius*2))
		}),
		s.Dynamic(func() s.Attr {
			if st.stage.FocusVisible() {
				return s.Of(s.BorderWidth(2), s.BorderColor(s.Palette.Focus))
			}
			return s.Of()
		}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: cardStackEnter}}),
		s.Enter(s.Y(rise)))
	empty.Children(func() {
		if st.options.Empty != nil {
			st.options.Empty(st.reset)
			return
		}
		Text(st.m.Text("cardStackReviewed")).Style(s.FontWeight(500), s.TextAlign(s.Center))
		cardStackButton(lucide.RotateCcw, st.m.Text("cardStackStartOver"), ButtonOutline, nil).OnClick(st.reset)
	})
}

// cardStackButton is a labeled action with a leading icon. disabled may be
// nil.
func cardStackButton(icon func() *ui.SVG, label string, variant ButtonVariant, disabled func() bool) ui.Element {
	b := Button("", variant).Label(label)
	if disabled != nil {
		b.Disabled(disabled)
	}
	b.Style(themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(1.5)) }))
	b.Children(func() {
		Icon(icon).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1)), s.Height(t.Rem(1))) }))
		Text(label).Style(s.SingleLine(true))
	})
	return b
}

// cardStamp is the pill naming the action a card dragged that way takes, as
// opaque as opacity says.
func cardStamp(icon func() *ui.SVG, label string, tint s.Color, keep bool, opacity func() float32) ui.Element {
	stamp := ui.Row().Style(
		s.Position(s.Absolute), s.Align(s.Center), s.BorderWidth(1), s.TextColor(s.Palette.Text),
		ui.LiveOpacity(opacity),
		themed(func(t *ui.Theme) s.Attr {
			unit := t.Space(.25)
			border, bg := s.Palette.Border, s.Palette.Surface
			side := s.Right(16 * unit)
			if keep {
				border, bg = t.Border.Mix(tint, .32), t.Surface.Mix(tint, .09)
				side = s.Left(16 * unit)
			}
			return s.Of(s.Top(16*unit), s.Height(32*unit), s.Gap(6*unit), s.Padding(0, 12*unit, 0, 10*unit), s.Radius(16*unit),
				s.BorderColor(border), s.Background(bg), side)
		})).PassThrough(true)
	stamp.Children(func() {
		Icon(icon).Style(s.TextColor(tint), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(16*t.Space(.25)), s.Height(16*t.Space(.25))) }))
		Text(label).Style(s.SingleLine(true), s.FontWeight(500), themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.875)) }))
	})
	return stamp
}

// cardLift is how far the cards behind have risen, from 0 to 1, for the top
// card at x, y.
func cardLift(x, y, s float32) float32 {
	return min(float32(math.Hypot(float64(x), float64(y*.5)))/(cardStackLiftDistance*s), 1)
}

// cardResist holds vertical travel past a small free zone as a rubber band.
func cardResist(raw, s float32) float32 {
	free, stretch := cardStackFreeY*s, cardStackStretchY*s
	d := cardAbs(raw)
	if d <= free {
		return raw
	}
	return cardSign(raw) * (free + (1-1/((d-free)*.55/stretch+1))*stretch)
}

// cardUnresist is cardResist's inverse, for a drag catching a card in place.
func cardUnresist(shown, s float32) float32 {
	free, stretch := cardStackFreeY*s, cardStackStretchY*s
	d := cardAbs(shown)
	if d <= free {
		return shown
	}
	over := min(d-free, stretch-1)
	return cardSign(shown) * (free + (1/(1-over/stretch)-1)*stretch/.55)
}

// cardVelocity is the pointer's velocity over its last 80 ms, zero when it
// held still for 60 ms before letting go.
func cardVelocity(samples []cardSample, now time.Time) cardPoint {
	var recent []cardSample
	for _, sample := range samples {
		if now.Sub(sample.t) <= 80*time.Millisecond {
			recent = append(recent, sample)
		}
	}
	if len(recent) < 2 || now.Sub(recent[len(recent)-1].t) > 60*time.Millisecond {
		return cardPoint{}
	}
	first, last := recent[0], recent[len(recent)-1]
	seconds := float32(last.t.Sub(first.t).Seconds())
	if seconds <= 0 {
		return cardPoint{}
	}
	return cardPoint{(last.x - first.x) / seconds, (last.y - first.y) / seconds}
}

func cardSign(v float32) float32 {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func cardAbs(v float32) float32 { return float32(math.Abs(float64(v))) }

func cardClamp(v float32) float32 { return min(max(v, 0), 1) }
