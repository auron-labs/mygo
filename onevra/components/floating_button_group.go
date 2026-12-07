package components

import (
	"strconv"
	"time"

	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// FloatingButtonGroupVariant selects the tray of a FloatingButtonGroup.
type FloatingButtonGroupVariant int

const (
	// FloatingButtonGroupMuted sits quietly on a page or panel, on a
	// translucent tint of the text color. This is the default.
	FloatingButtonGroupMuted FloatingButtonGroupVariant = iota
	// FloatingButtonGroupRaised lifts the tray on the raised surface with a
	// hairline edge and a floating shadow, for toolbars over content such as
	// a canvas or a text selection.
	FloatingButtonGroupRaised
)

// FloatingButtonGroupItem is a button, or a separator, of a
// FloatingButtonGroup.
type FloatingButtonGroupItem struct {
	// ID identifies the button as its other fields change, and is what OnClick
	// reports. A button keeps its Icon presence, IconOnly, Toggle and
	// ReserveLabels from when its ID first appears.
	ID string
	// Label is the visible text and the accessible name; IconOnly moves it
	// into a tooltip.
	Label string
	Icon  func() *ui.SVG
	// IconOnly shows only Icon, when there is one.
	IconOnly bool
	Disabled bool
	// Toggle marks an action that switches a mode, such as Present, whose
	// state On holds: assistive technology sees a toggle button, and a
	// quiet tint marks it while on.
	Toggle, On bool
	// Shortcut is a key hint, such as "⌘Z", shown in the tooltip after
	// Label. The group does not bind the key.
	Shortcut string
	// ReserveLabels lists the other labels the button can switch to, such
	// as "Copied" for "Share". The button keeps the widest one's width, so
	// a label change never moves anything.
	ReserveLabels []string
	// Separator makes the item a short rule between clusters of buttons;
	// its other fields are ignored.
	Separator bool
}

// FloatingButtonGroupControl is the tray of a FloatingButtonGroup.
type FloatingButtonGroupControl struct {
	ui.Element
	onClick []func(id string)
}

// OnClick runs fn with the ID of the button the user activates.
func (g *FloatingButtonGroupControl) OnClick(fn func(id string)) *FloatingButtonGroupControl {
	g.onClick = append(g.onClick, fn)
	return g
}

// floatingGroupItems is what a FloatingButtonGroup takes as its items: a
// slice, or a function, signal or memo giving one, which the group follows.
type floatingGroupItems interface {
	[]FloatingButtonGroupItem | func() []FloatingButtonGroupItem | *ui.Signal[[]FloatingButtonGroupItem] | *ui.Memo[[]FloatingButtonGroupItem]
}

func floatingGroupItemsOf[V floatingGroupItems](items V) func() []FloatingButtonGroupItem {
	switch x := any(items).(type) {
	case func() []FloatingButtonGroupItem:
		return x
	case *ui.Signal[[]FloatingButtonGroupItem]:
		return x.Get
	case *ui.Memo[[]FloatingButtonGroupItem]:
		return x.Get
	}
	list := any(items).([]FloatingButtonGroupItem)
	return func() []FloatingButtonGroupItem { return list }
}

// floatingEntry is an item with the key of its row: its ID, or for a
// separator, its place among the separators.
type floatingEntry struct {
	key  string
	item FloatingButtonGroupItem
}

func floatingEntries(items []FloatingButtonGroupItem) []floatingEntry {
	entries := make([]floatingEntry, len(items))
	separators := 0
	for i, item := range items {
		entries[i] = floatingEntry{key: item.ID, item: item}
		if item.Separator {
			entries[i].key = "\x00separator" + strconv.Itoa(separators)
			separators++
		}
	}
	return entries
}

var (
	floatingGroupMorph  = ui.Animation{Spring: ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.12}}
	floatingGroupSnappy = ui.Animation{Spring: ui.SpringOptions{Duration: 250 * time.Millisecond, Bounce: 0.15}}
	floatingGroupFade   = ui.Animation{Duration: 140 * time.Millisecond}
)

// floatingHighlight is the shared highlight's animated geometry, in the
// tray's coordinates.
type floatingHighlight struct {
	x, y, w, h, scale, opacity *ui.Animated
	color                      *ui.AnimatedColor
	// shown tells that the highlight is on a button, so moving travels
	// rather than appearing in place.
	shown bool
}

// FloatingButtonGroup creates a toolbar of separate soft buttons in a quiet
// tray, laid out along orientation, ui.Horizontal or ui.Vertical; label
// names it for assistive technology. Use it for actions; for a choice that
// stays selected use Tabs or a toggle.
//
// One shared highlight marks the button under the pointer, or with keyboard
// focus, and springs between buttons in position and size. It stays put as
// the pointer crosses a gap or separator and fades as it leaves the tray.
// Appearing, it grows in place; a press darkens it and settles it slightly
// smaller, while the buttons themselves never move. A changed label or icon
// crossfades in place. Reduced Motion moves the highlight at once.
//
// The tray is one Tab stop; the arrows of its orientation move among the
// enabled buttons, wrapping at the ends, Home and End go to the ends, and
// Enter or Space activates. Icon-only buttons and buttons with a Shortcut
// show a tooltip above them. A column's buttons share the width of its
// widest one. Give it a signal or a function as its items to change them.
// Applications own the labels, the state of toggles and the actions; ask
// OnClick for the activated button.
func FloatingButtonGroup[V floatingGroupItems](label string, variant FloatingButtonGroupVariant, orientation ui.Orientation, items V) *FloatingButtonGroupControl {
	list := floatingGroupItemsOf(items)
	vertical := orientation == ui.Vertical
	sizeOf := func(t *ui.Theme) float32 { return max(32, t.Rem(2.25)) }
	radiusOf := func(t *ui.Theme) float32 { return max(0, t.Radius-2) }
	var tray ui.Element
	if vertical {
		tray = ui.Column().Style(s.Align(s.Stretch))
	} else {
		tray = ui.Row().Style(s.Align(s.Center))
	}
	tray.Style(s.NoShrink(true), s.AlignSelf(s.Start), s.BorderWidth(1),
		themed(func(t *ui.Theme) s.Attr {
			pad := t.Space(1)
			tint, edge := t.Text.Alpha(.045), t.Text.Alpha(.03)
			if t.Dark {
				tint, edge = t.Text.Alpha(.06), t.Text.Alpha(.05)
			}
			attrs := s.Of(s.Padding(pad), s.Gap(t.Space(1)), s.Radius(radiusOf(t)+pad+1))
			if variant == FloatingButtonGroupRaised {
				face, _, _, shadow := toolbarFace(t)
				tint, edge = face, t.Border
				attrs = s.Of(attrs, s.Shadow(s.BoxShadow{Y: t.Space(2), Blur: t.Space(6), Color: shadow.Alpha(.85)}))
			}
			return s.Of(attrs, s.Background(tint), s.BorderColor(edge))
		})).
		Role(ui.RoleToolbar).Label(label).FocusGroup(orientation)
	g := &FloatingButtonGroupControl{Element: tray}

	// hover is the button the pointer was last over, kept while it crosses
	// gaps and separators, until it leaves the tray. focus is the button with
	// keyboard focus; keyboard tells that it took the highlight from the
	// pointer, until the pointer moves again.
	hover, focus, pressed := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	keyboard := ui.NewSignal(false)
	itemByID := func(id string) (FloatingButtonGroupItem, bool) {
		for _, item := range list() {
			if item.ID == id && !item.Separator {
				return item, true
			}
		}
		return FloatingButtonGroupItem{}, false
	}
	active := ui.NewMemo(func() string {
		if id := hover.Get(); id != "" && !keyboard.Get() {
			if item, ok := itemByID(id); ok && !item.Disabled {
				return id
			}
		}
		return focus.Get()
	})
	press := ui.NewMemo(func() bool { return active.Get() != "" && active.Get() == pressed.Get() })
	tray.OnHover(func(in bool) {
		if !in {
			hover.Set("")
		}
	})
	tray.OnPointerMove(func(_, _ float32) { keyboard.Set(false) })

	buttons := map[string]ui.Element{}
	hl := newFloatingHighlight(ui.Current(), press)
	ui.Watch(active.Get, func(id, _ string) { hl.move(tray, buttons[id], press.Peek()) })
	ui.Watch(press.Get, func(on, _ bool) { hl.scale.Set(floatingPressScale(on)) })

	tray.Children(func() {
		ui.ForStore(func() []floatingEntry { return floatingEntries(list()) }, func(e floatingEntry) string { return e.key }, func(entry *ui.Store[floatingEntry]) {
			item := entry.Peek().item
			if item.Separator {
				ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Center), s.Background(s.Palette.Text.Alpha(.12)), s.Radius(.5),
					themed(func(t *ui.Theme) s.Attr {
						size := sizeOf(t)
						if vertical {
							return s.Of(s.Width(size*.5), s.Height(1), s.Margin(t.Space(.5), 0))
						}
						return s.Of(s.Width(1), s.Height(size*.5), s.Margin(0, t.Space(.5)))
					}))
				return
			}
			floatingButton(g, entry, buttons, floatingButtonState{
				vertical: vertical, sizeOf: sizeOf, radiusOf: radiusOf,
				hover: hover, focus: focus, pressed: pressed, keyboard: keyboard, active: active,
			})
		})
	})

	tray.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Current().Theme()
		radius := radiusOf(t)
		for _, item := range list() {
			if b, ok := buttons[item.ID]; ok && item.Toggle && item.On {
				bounds := b.LayoutBounds()
				p.Fill(ui.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: bounds.H}, s.Palette.Accent.Alpha(.14), radius)
			}
		}
		if opacity := hl.opacity.Peek(); opacity > 0 && hl.w.Peek() > 0 {
			scale := hl.scale.Peek()
			w, h := hl.w.Peek()*scale, hl.h.Peek()*scale
			rect := ui.Rect{X: r.X + hl.x.Peek() + (hl.w.Peek()-w)/2, Y: r.Y + hl.y.Peek() + (hl.h.Peek()-h)/2, W: w, H: h}
			p.Fill(rect, hl.color.Peek().Alpha(opacity), radius*scale)
		}
	})
	ui.Effect(func() {
		list()
		for _, v := range []*ui.Animated{hl.x, hl.y, hl.w, hl.h, hl.scale, hl.opacity} {
			v.Get()
		}
		hl.color.Get()
		tray.Repaint()
	})
	return g
}

func floatingPressScale(press bool) float32 {
	if press {
		return .965
	}
	return 1
}

// newFloatingHighlight makes the highlight's animated values; its color
// follows the theme and whether the active button is pressed.
func newFloatingHighlight(c *ui.Context, press *ui.Memo[bool]) *floatingHighlight {
	return &floatingHighlight{
		x: ui.NewAnimated(0, floatingGroupMorph), y: ui.NewAnimated(0, floatingGroupMorph),
		w: ui.NewAnimated(0, floatingGroupMorph), h: ui.NewAnimated(0, floatingGroupMorph),
		scale:   ui.NewAnimated(1, floatingGroupSnappy),
		opacity: ui.NewAnimated(0, floatingGroupFade),
		color: ui.AnimateColorTo(func() s.Color {
			t := c.Theme()
			switch {
			case press.Get() && t.Dark:
				return t.Text.Alpha(.15)
			case press.Get():
				return t.Text.Alpha(.12)
			case t.Dark:
				return t.Text.Alpha(.09)
			}
			return t.Text.Alpha(.07)
		}, ui.Animation{Duration: 100 * time.Millisecond}),
	}
}

// move sends the highlight to target, in tray's coordinates, or fades it
// without one.
func (hl *floatingHighlight) move(tray, target ui.Element, press bool) {
	if !target.Valid() {
		hl.opacity.Set(0)
		hl.shown = false
		return
	}
	r, bounds := tray.LayoutBounds(), target.LayoutBounds()
	if !hl.shown && hl.opacity.Peek() < .15 {
		// Appearing from nothing lands in place and grows in, rather than
		// sliding from wherever the highlight last was.
		hl.x.Jump(bounds.X - r.X)
		hl.y.Jump(bounds.Y - r.Y)
		hl.w.Jump(bounds.W)
		hl.h.Jump(bounds.H)
		if !ui.Current().Preferences().ReduceMotion {
			hl.scale.Jump(.94)
		}
	}
	hl.shown = true
	hl.x.Set(bounds.X - r.X)
	hl.y.Set(bounds.Y - r.Y)
	hl.w.Set(bounds.W)
	hl.h.Set(bounds.H)
	hl.scale.Set(floatingPressScale(press))
	hl.opacity.Set(1)
}

// floatingButtonState is what a button of the tray shares with the others.
type floatingButtonState struct {
	vertical              bool
	sizeOf, radiusOf      func(*ui.Theme) float32
	hover, focus, pressed *ui.Signal[string]
	keyboard              *ui.Signal[bool]
	active                *ui.Memo[string]
}

// floatingButton makes the button of an item, which follows the item as it
// changes and reports its ID as the tray's click.
func floatingButton(g *FloatingButtonGroupControl, entry *ui.Store[floatingEntry], buttons map[string]ui.Element, st floatingButtonState) {
	item := entry.Peek().item
	id := item.ID
	label := entry.Select(func(e *floatingEntry) string { return e.item.Label })
	disabled := entry.Select(func(e *floatingEntry) bool { return e.item.Disabled })
	on := entry.Select(func(e *floatingEntry) bool { return e.item.Toggle && e.item.On })
	iconOnly := item.IconOnly && item.Icon != nil
	b := ui.ButtonBase().Label(label).Disabled(disabled).FocusRing(false).Style(
		s.NoShrink(true), s.FontWeight(500),
		s.TextColor(func() s.Color {
			if st.active.Get() == id || on.Get() {
				return s.Palette.Text
			}
			return s.Palette.TextMuted
		}),
		themed(func(t *ui.Theme) s.Attr {
			size := st.sizeOf(t)
			attrs := s.Of(s.Height(size), s.MinWidth(size), s.Radius(st.radiusOf(t)), s.Gap(t.Space(1.5)))
			switch {
			case iconOnly && !st.vertical:
				return s.Of(attrs, s.Padding(0), s.Width(size))
			case iconOnly:
				// A column's buttons share its width, so the highlight keeps one
				// width down the rail.
				return s.Of(attrs, s.Padding(0))
			case item.Icon != nil:
				return s.Of(attrs, s.Padding(0, t.Space(3), 0, t.Space(2.5)))
			}
			return s.Of(attrs, s.Padding(0, t.Space(3)))
		}))
	if st.vertical && !iconOnly {
		b.Style(s.Justify(s.Start))
	}
	dimmed(b)
	if item.Toggle {
		b.Role(ui.RoleToggleButton).Checked(on)
	}
	buttons[id] = b
	ui.OnCleanup(func() { delete(buttons, id) })
	b.OnClick(func() {
		for _, fn := range g.onClick {
			fn(id)
		}
	}).OnHover(func(in bool) {
		if in {
			st.hover.Set(id)
		}
	}).OnPress(func(down bool) {
		if down {
			st.pressed.Set(id)
		} else if st.pressed.Peek() == id {
			st.pressed.Set("")
		}
	}).OnFocus(func(in bool) {
		switch {
		case in && b.FocusVisible():
			st.focus.Set(id)
			st.keyboard.Set(true)
		case !in && st.focus.Peek() == id:
			st.focus.Set("")
		}
	})
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if b.FocusVisible() {
			p.FocusRing(r, st.radiusOf(ui.Current().Theme()))
		}
	})
	b.Children(func() { floatingButtonBody(entry, label, item, iconOnly, st.vertical) })
	if iconOnly || item.Shortcut != "" {
		floatingButtonTip(b, label, item.Shortcut)
	}
}

// floatingButtonBody builds a button's icon and label. Every label the
// button can show is laid out invisibly in the label's place, so it keeps
// the widest one's width.
func floatingButtonBody(entry *ui.Store[floatingEntry], label *ui.Memo[string], item FloatingButtonGroupItem, iconOnly, vertical bool) {
	if item.Icon != nil {
		icon := entry.SelectFunc(func(e *floatingEntry) *ui.SVG {
			if e.item.Icon == nil {
				return nil
			}
			return e.item.Icon()
		}, nil)
		ui.Icon(icon.Get).Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1)), s.Height(t.Rem(1))) })).
			ContentTransition(ui.ContentTransition{})
	}
	if iconOnly {
		return
	}
	slot := ui.Column().Style(s.Align(s.Center))
	if vertical {
		slot.Style(s.Align(s.Start))
	}
	slot.Children(func() {
		ui.Text(label).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		for _, reserve := range item.ReserveLabels {
			ui.Text(reserve).Style(s.SingleLine(true), s.Height(0), s.Invisible(true))
		}
	})
}

// floatingButtonTip attaches a button's tooltip: its label and its shortcut.
func floatingButtonTip(b ui.Element, label *ui.Memo[string], shortcut string) {
	if shortcut != "" {
		b.Description(shortcut)
	}
	ui.TooltipBase(b, label, func(tip ui.Element) {
		// TODO(mygo 1.0): needs a tooltip placement: a column's tips opened beside the button, not above it
		tip.Style(s.Direction(s.Horizontal), s.Align(s.Center), s.TextColor(s.Palette.Background),
			themed(func(t *ui.Theme) s.Attr {
				return s.Of(s.MaxWidth(t.Space(80)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius), s.FontSize(t.FontSize-1), s.Gap(t.Space(2)),
					s.Shadow(s.BoxShadow{Y: t.Space(.5), Blur: t.Space(2), Color: s.RGBA(0, 0, 0, .14)}))
			})).Material(glass.Glass{Style: glass.Clear, Tint: s.Palette.Text})
		ui.Text(label).Style(s.SingleLine(true))
		if shortcut != "" {
			ui.Text(shortcut).Style(s.SingleLine(true), themed(func(t *ui.Theme) s.Attr { return s.TextColor(t.Background.Mix(t.Text, .42)) }))
		}
	})
}
