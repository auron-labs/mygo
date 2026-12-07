package components

import (
	"time"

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
	// ID identifies the button across frames, so its label can change, and
	// is what Clicked reports.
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
	clicked string
}

// Clicked returns the ID of the button activated in this frame, or "".
func (g *FloatingButtonGroupControl) Clicked() string { return g.clicked }

// floatingGroupState is what a FloatingButtonGroup keeps between frames.
type floatingGroupState struct {
	// hover is the button the pointer was last over, kept while it crosses
	// gaps and separators, until it leaves the tray.
	hover string
	// focus is the button with keyboard focus; keyboard tells that it took
	// the highlight from the pointer, until the pointer moves again.
	focus    string
	keyboard bool
	px, py   float32
	// shown tells that the highlight is on a button, so moving travels
	// rather than appearing in place.
	shown bool
	// What the last build pass painted, for paint-only passes.
	highlight ui.Rect
	scale     float32
	color     s.Color
	tints     []ui.Rect
}

var (
	floatingGroupMorph  = ui.Animation{Spring: ui.SpringOptions{Duration: 380 * time.Millisecond, Bounce: 0.12}}
	floatingGroupSnappy = ui.Animation{Spring: ui.SpringOptions{Duration: 250 * time.Millisecond, Bounce: 0.15}}
	floatingGroupFade   = ui.Animation{Duration: 140 * time.Millisecond}
)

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
// show a tooltip, above a row and beside a column. A column's buttons share
// the width of its widest one. Applications own the
// labels, the state of toggles and the actions; ask Clicked for the
// activated button.
func FloatingButtonGroup(label string, variant FloatingButtonGroupVariant, orientation ui.Orientation, items []FloatingButtonGroupItem) *FloatingButtonGroupControl {
	c := ui.Current()
	t := c.Theme()
	vertical := orientation == ui.Vertical
	size, pad := max(32, t.Rem(2.25)), t.Space(1)
	radius := max(0, t.Radius-2)
	var tray ui.Element
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if vertical {
		tray = ui.Column().Style(s.Align(s.Stretch))
	} else {
		tray = ui.Row().Style(s.Align(s.Center))
	}
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
	tray.Shrink(0).AlignSelf(s.Start).Padding(pad).Gap(t.Space(1)).Radius(radius + pad + 1).
		Role(ui.RoleToolbar).Label(label).FocusGroup(orientation)
	tint, edge := s.Palette.Text.Alpha(.045), s.Palette.Text.Alpha(.03)
	if t.Dark {
		tint, edge = s.Palette.Text.Alpha(.06), s.Palette.Text.Alpha(.05)
	}
	if variant == FloatingButtonGroupRaised {
		face, _, _, shadow := toolbarFace(t)
		tint, edge = face, s.Palette.Border
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
		tray.Shadow(0, t.Space(2), t.Space(6), 0, shadow.Alpha(.85))
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	tray.Background(tint).Border(1, edge)

	g := &FloatingButtonGroupControl{Element: tray}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(tray, "floating-button-group", func() floatingGroupState { return floatingGroupState{scale: 1} })
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	px, py, in := tray.PointerPosition()
	if in && (px != st.px || py != st.py) {
		st.keyboard = false
	}
	st.px, st.py = px, py

	type built struct {
		item                      FloatingButtonGroupItem
		button                    ui.Element
		iconOnly, focus, disabled bool
	}
	var buttons []built
	over, focus, pressed := "", "", ""
	tray.Children(func() {
		// Buttons come first, without content, so the highlight's button is
		// known before any of them takes its colors.
		for _, item := range items {
			if item.Separator {
				// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				rule := ui.Box().Style(s.NoShrink(true), s.AlignSelf(s.Center), s.Background(s.Palette.Text.Alpha(.12)), s.Radius(.5))
				if vertical {
					// TODO(mygo 1.0): .MarginY is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Size is an attribute now: put s.Width(…), s.Height(…) in the element's Style, given a signal or a function of the state
					rule.Size(size*.5, 1).MarginY(t.Space(.5))
				} else {
					// TODO(mygo 1.0): .MarginX is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Size is an attribute now: put s.Width(…), s.Height(…) in the element's Style, given a signal or a function of the state
					rule.Size(1, size*.5).MarginX(t.Space(.5))
				}
				continue
			}
			// TODO(mygo 1.0): .Height(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MinWidth(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := ui.ButtonBase().Key(item.ID).Label(item.Label).Disabled(item.Disabled).
				Style(s.Height(size), s.MinWidth(size), s.NoShrink(true), s.Radius(radius), s.Gap(t.Space(1.5))).FocusRing(false)
			if item.Toggle {
				b.Role(ui.RoleToggleButton).Checked(item.On)
			}
			// TODO(mygo 1.0): this handler changes g.clicked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				g.clicked = item.ID
			})
			if _, _, ok := b.PointerPosition(); ok {
				over = item.ID
			}
			// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
			it := built{item: item, button: b, iconOnly: item.IconOnly && item.Icon != nil, focus: b.FocusVisible(), disabled: b.IsDisabled()}
			if it.focus {
				focus = item.ID
			}
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			if b.Pressed() {
				pressed = item.ID
			}
			buttons = append(buttons, it)
		}
	})

	switch {
	case !in:
		st.hover = ""
	case over != "":
		st.hover = over
	}
	if focus != "" && focus != st.focus {
		st.keyboard = true
	}
	st.focus = focus
	active := ""
	for _, it := range buttons {
		if it.item.ID == st.hover && !it.disabled && !st.keyboard {
			active = it.item.ID
		}
	}
	if active == "" {
		active = focus
	}

	var target ui.Element
	var on []ui.Element
	for _, it := range buttons {
		item, b := it.item, it.button
		if item.ID == active {
			target = b
		}
		if item.Toggle && item.On {
			on = append(on, b)
		}
		fg := s.Palette.TextMuted
		if item.ID == active || item.Toggle && item.On {
			fg = s.Palette.Text
		}
		b.TextColor(fg).FontWeight(500)
		switch {
		case it.iconOnly:
			// A column's buttons share its width, so the highlight keeps one
			// width down the rail.
			b.Padding(0)
			if !vertical {
				b.Width(size)
			}
		case item.Icon != nil:
			b.Padding(0, t.Space(3), 0, t.Space(2.5))
		default:
			b.Padding(0, t.Space(3))
		}
		if vertical && !it.iconOnly {
			b.Justify(s.Start)
		}
		if it.focus {
			b.DrawOver(func(p *ui.Painter, r ui.Rect) {
				// TODO(mygo 1.0): p.FocusRing takes one radius in 1.0, not four: p.FocusRing(r, radius) (was [4]float32{radius, radius, radius, radius})
				p.FocusRing(r, [4]float32{radius, radius, radius, radius})
			})
		}
		b.Children(func() { floatingButtonBody(item, it.iconOnly, vertical) })
		dimmed(b)
		if it.iconOnly || item.Shortcut != "" {
			floatingButtonTip(b, item, vertical)
		}
	}

	press := active != "" && active == pressed
	tray.Draw(func(p *ui.Painter, r ui.Rect) {
		if tray.Valid() {
			placeHighlight(tray, st, r, target, on, press)
		}
		for _, tint := range st.tints {
			p.Fill(ui.Rect{X: r.X + tint.X, Y: r.Y + tint.Y, W: tint.W, H: tint.H}, s.Palette.Accent.Alpha(.14), radius)
		}
		if h := st.highlight; st.color.A > 0 && h.W > 0 {
			w, hh := h.W*st.scale, h.H*st.scale
			rect := ui.Rect{X: r.X + h.X + (h.W-w)/2, Y: r.Y + h.Y + (h.H-hh)/2, W: w, H: hh}
			p.Fill(rect, st.color, radius*st.scale)
		}
	})
	return g
}

// placeHighlight moves the shared highlight of tray, whose rectangle is r,
// to target, or fades it without one, and notes the toggled buttons' tints.
// It runs while painting the build pass, once layout is known.
func placeHighlight(tray ui.Element, st *floatingGroupState, r ui.Rect, target ui.Element, on []ui.Element, press bool) {
	c := ui.Current()
	t := c.Theme()
	st.tints = st.tints[:0]
	for _, b := range on {
		bounds := b.LayoutBounds()
		st.tints = append(st.tints, ui.Rect{X: bounds.X - r.X, Y: bounds.Y - r.Y, W: bounds.W, H: bounds.H})
	}
	show := float32(0)
	if target.Valid() {
		show = 1
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	opacity := tray.AnimateTo("highlight-opacity", show, floatingGroupFade)
	if target.Valid() {
		bounds := target.LayoutBounds()
		to := ui.Rect{X: bounds.X - r.X, Y: bounds.Y - r.Y, W: bounds.W, H: bounds.H}
		if !st.shown && opacity < .15 {
			// Appearing from nothing lands in place and grows in, rather
			// than sliding from wherever the highlight last was.
			// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
			tray.Jump("highlight-x", to.X)
			tray.Jump("highlight-y", to.Y)
			tray.Jump("highlight-w", to.W)
			tray.Jump("highlight-h", to.H)
			if !c.Preferences().ReduceMotion {
				tray.Jump("highlight-scale", .94)
			}
		}
		st.shown = true
		st.highlight = ui.Rect{
			X: tray.AnimateTo("highlight-x", to.X, floatingGroupMorph),
			Y: tray.AnimateTo("highlight-y", to.Y, floatingGroupMorph),
			W: tray.AnimateTo("highlight-w", to.W, floatingGroupMorph),
			H: tray.AnimateTo("highlight-h", to.H, floatingGroupMorph),
		}
	} else {
		st.shown = false
	}
	scale := float32(1)
	face := s.Palette.Text.Alpha(.07)
	if t.Dark {
		face = s.Palette.Text.Alpha(.09)
	}
	if press && target.Valid() {
		scale = .965
		face = s.Palette.Text.Alpha(.12)
		if t.Dark {
			face = s.Palette.Text.Alpha(.15)
		}
	}
	st.scale = tray.AnimateTo("highlight-scale", scale, floatingGroupSnappy)
	// TODO(mygo 1.0): .Alpha is not in 1.0: see docs/ui/migration.md
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	st.color = tray.AnimateColor("highlight-color", face, ui.Animation{Duration: 100 * time.Millisecond}).Alpha(opacity)
}

// floatingButtonBody builds a button's icon and label. Every label the
// button can show is laid out invisibly in the label's place, so it keeps
// the widest one's width.
func floatingButtonBody(item FloatingButtonGroupItem, iconOnly, vertical bool) {
	c := ui.Current()
	t := c.Theme()
	if item.Icon != nil {
		// TODO(mygo 1.0): .Size(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		Icon(item.Icon).Style(s.Width(t.Rem(1)), s.Height(t.Rem(1)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	}
	if iconOnly {
		return
	}
	slot := ui.Column().Style(s.Align(s.Center))
	if vertical {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
		slot.AlignItems(s.Start)
	}
	slot.Children(func() {
		Text(item.Label).SingleLine().ContentTransition(ui.ContentTransition{})
		for _, reserve := range item.ReserveLabels {
			if reserve != item.Label {
				Text(reserve).SingleLine().Height(0).Invisible()
			}
		}
	})
}

// floatingButtonTip attaches a button's tooltip: its label, when only its
// icon shows, and its shortcut. A column's tips open beside it, so they do
// not cover the neighbouring buttons.
func floatingButtonTip(b ui.Element, item FloatingButtonGroupItem, vertical bool) {
	c := ui.Current()
	t := c.Theme()
	if item.Shortcut != "" {
		b.Description(item.Shortcut)
	}
	// TODO(mygo 1.0): ui.TooltipBase takes the tip's text in 1.0, which also names the anchor for assistive technology: ui.TooltipBase(anchor, text, fn)
	ui.TooltipBase(b, func(tip ui.Element) {
		if vertical {
			// TODO(mygo 1.0): .MarginStart is an attribute now: put s.MarginStart(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
			tip.AttachTo(b, s.AnchorEnd, s.AnchorStart).MarginStart(t.Space(2.5))
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		styleTip(tip).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
			Text(item.Label).SingleLine()
			if item.Shortcut != "" {
				Text(item.Shortcut).SingleLine().TextColor(t.Background.Mix(t.Text, .42))
			}
		})
	})
}
