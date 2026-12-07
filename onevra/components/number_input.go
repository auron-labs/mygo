package components

import (
	"math"
	"strconv"
	"strings"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// NumberInputControl exposes layout on Element and editing on the text field.
// Keep this handle to query Changed after applying Element layout methods.
type NumberInputControl struct {
	ui.Element
	input, increase, decrease, grip ui.Element
	changed                         bool
	words                           localization
}

// Changed reports an input-driven value change, not initial clamping.
func (n *NumberInputControl) Changed() bool { return n.changed }

// Label names the text field and any optional drag handle and step buttons.
func (n *NumberInputControl) Label(label string) *NumberInputControl {
	n.input.Label(label)
	n.grip.Label(n.words.numberAction("adjust", label))
	n.increase.Label(n.words.numberAction("increase", label))
	n.decrease.Label(n.words.numberAction("decrease", label))
	return n
}

// AutoFocus focuses the editable text field.
func (n *NumberInputControl) AutoFocus() *NumberInputControl {
	n.input.AutoFocus()
	return n
}

type numberInputState struct {
	text  string
	value float64
	held  bool
	scrub float64
}

// NumberInputOptions configures optional controls around the editor.
type NumberInputOptions struct {
	// LeadingText and LeadingIcon provide a horizontal drag handle inside the field.
	// Dragging changes the value by step per theme-scaled DIP. Arrow keys change
	// it by step; Home/End select the bounds. Omit both for an ordinary text field.
	LeadingText string
	LeadingIcon *ui.SVG
	// HideStepper hides the right-hand up/down buttons, which are shown by default.
	HideStepper bool
	// Keyboard, ReturnKey, Capitalize and Autofill describe the field to the
	// on-screen keyboards of phones and tablets, as TextBox's same-named
	// options do; zero values keep the defaults, except that Keyboard picks a
	// numeric pad, or a decimal one when the bounds or the step allow
	// fractions. Autocorrect turns the keyboard's corrections and
	// suggestions on or off; nil leaves them to the keyboard.
	Keyboard    ui.KeyboardKind
	ReturnKey   ui.ReturnKeyKind
	Capitalize  ui.CapitalizeKind
	Autofill    ui.AutofillKind
	Autocorrect *bool
}

// NumberInput creates a numeric text field with optional prefix scrubbing and
// an optional vertical stepper. Bounds and value must be finite, hi >= lo,
// and step finite and positive.
// Valid in-range text updates value immediately without snapping to step. Partial
// or invalid text is retained while editing and restored on Enter or focus loss.
// Up/Down and the buttons add/subtract step and clamp to the bounds. Application
// changes replace even a focused draft. Disable a parent to disable the control.
// Key a parent for stable identity; construction resolves interaction state.
func NumberInput(value *float64, lo, hi, step float64, options ...NumberInputOptions) *NumberInputControl {
	if len(options) > 1 {
		panic("components.NumberInput: at most one options value required")
	}
	var opts NumberInputOptions
	if len(options) == 1 {
		opts = options[0]
	}
	return numberInput(value, lo, hi, step, opts, nil, step, step)
}

// The custom editor preserves color-specific draft validation and percent
// notation while sharing layout, accessibility, stepping and pointer scrubbing.
func numberInput(value *float64, lo, hi, step float64, opts NumberInputOptions, editor func() ui.Element, dragScale, dragStep float64) *NumberInputControl {
	c := ui.Current()
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if value == nil || !finite(*value) || !finite(lo) || !finite(hi) || hi < lo || !finite(step) || step <= 0 {
		panic("components.NumberInput: finite value and ordered bounds, and positive finite step required")
	}
	*value = max(lo, min(hi, *value))
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(32)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	n := &NumberInputControl{words: localized(), Element: ui.Row().Style(style.Align(style.Stretch), style.Width(t.Space(32))).Role(ui.RoleGroup)}
	format := func() string { return strconv.FormatFloat(*value, 'f', -1, 64) }
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	state := ui.Local(n.Element, "number-input", func() numberInputState {
		return numberInputState{text: format(), value: *value}
	})
	if state.value != *value {
		state.text = format()
		state.held = false
	}
	set := func(v float64) {
		v = max(lo, min(hi, v))
		if *value != v {
			*value = v
			n.changed = true
		}
	}
	advance := func(delta float64) {
		// Decimal arithmetic through shortest decimal representations avoids
		// accumulating binary tails for ordinary fractional steps.
		v := *value + delta
		precision := func(x float64) int {
			s := strconv.FormatFloat(x, 'f', -1, 64)
			if i := strings.IndexByte(s, '.'); i >= 0 {
				return len(s) - i - 1
			}
			return 0
		}
		p := math.Pow10(max(precision(*value), precision(step)))
		if finite(v*p) && finite(p) {
			v = math.Round(v*p) / p
		}
		set(v)
		state.text = format()
	}
	n.Element.Children(func() {
		ui.Box().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			if editor != nil {
				n.input = editor()
			} else {
				n.input = TextBox(&state.text, TextBoxOptions{LeadingText: opts.LeadingText, LeadingIcon: opts.LeadingIcon}).Style(style.Width(style.Fill), style.MinWidth(0))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if n.input.Changed() {
					if v, err := strconv.ParseFloat(strings.TrimSpace(state.text), 64); err == nil && finite(v) && v >= lo && v <= hi {
						set(v)
					}
				}
				// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
				if n.input.Shortcut(0, ui.KeyUp) {
					advance(step)
				}
				if n.input.Shortcut(0, ui.KeyDown) {
					advance(-step)
				}
				// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
				if !n.input.Focused() || n.input.Submitted() {
					state.text = format()
				}
			}
			// The editor takes the number field's own keyboard traits,
			// whatever editor built it, as the color fields' does.
			applyKeyboard(n.input, keyboardOptions{
				Keyboard:    numberKeyboard(opts.Keyboard, lo, hi, step),
				ReturnKey:   opts.ReturnKey,
				Capitalize:  opts.Capitalize,
				Autofill:    opts.Autofill,
				Autocorrect: opts.Autocorrect,
			})
			// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
			width, _ := c.MeasureText(0, ui.Span{Text: opts.LeadingText})
			width += t.Space(2.5)
			if opts.LeadingText != "" {
				width += t.Space(2)
			}
			if opts.LeadingIcon != nil {
				width += t.Space(5.5)
			}
			if !opts.HideStepper {
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				n.input.Padding(t.Space(1.5), t.Space(6)+1, t.Space(1.5), width)
			}
			if opts.LeadingText != "" || opts.LeadingIcon != nil {
				// TODO(mygo 1.0): .Width(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				n.grip = ui.Box().Style(style.Position(style.Absolute), style.Left(1), style.Top(1), style.Bottom(1), style.Width(width), style.Cursor(style.CursorResizeEW)).Focusable().Role(ui.RoleSlider)
				// A touchscreen sends a finger drag as raw touches beside
				// the scrolling it makes of it.
				// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
				enabled := !n.grip.IsDisabled()
				fingers := ui.Local(n.grip, "number-input-fingers", func() fingerTrack { return fingerTrack{} })
				if !enabled {
					*fingers = fingerTrack{}
				}
				fingers.follow(n.grip, fingerHorizontal, func(dx, _ float32) {
					if !enabled {
						return
					}
					if !state.held {
						state.scrub = *value
					}
					state.scrub = max(lo, min(hi, state.scrub+float64(dx/t.Space(.25))*dragScale))
					v := state.scrub
					// Dividing by the reciprocal avoids binary tails for
					// ordinary decimal steps. Extreme finite steps can
					// overflow the quotient; retain the bounded value.
					p := 1 / dragStep
					if finite(p) && p > 0 && finite(v*p) {
						v = math.Round(v*p) / p
					}
					set(v)
					state.text = format()
				})
				// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
				n.grip.HandleInput(func(ev ui.InputEvent) bool { return enabled && fingers.takesScroll(ev) })
				// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
				dx, _, held := n.grip.Dragged()
				if !n.grip.IsDisabled() {
					if held {
						// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
						n.grip.Focus()
						if !state.held {
							state.scrub = *value
						}
						state.scrub = max(lo, min(hi, state.scrub+float64(dx/t.Space(.25))*dragScale))
						if dx != 0 {
							v := state.scrub
							// Dividing by the reciprocal avoids binary tails for
							// ordinary decimal steps. Extreme finite steps can
							// overflow the quotient; retain the bounded value.
							p := 1 / dragStep
							if finite(p) && p > 0 && finite(v*p) {
								v = math.Round(v*p) / p
							}
							set(v)
							state.text = format()
						}
					}
					switch {
					case n.grip.Shortcut(0, ui.KeyRight), n.grip.Shortcut(0, ui.KeyUp):
						advance(step)
					case n.grip.Shortcut(0, ui.KeyLeft), n.grip.Shortcut(0, ui.KeyDown):
						advance(-step)
					case n.grip.Shortcut(0, ui.KeyHome):
						set(lo)
						state.text = format()
					case n.grip.Shortcut(0, ui.KeyEnd):
						set(hi)
						state.text = format()
					}
				}
				state.held = held && !n.grip.IsDisabled()
				n.grip.Range(lo, hi, *value).Step(step)
			}
		})
		// Overlay the stepper inside the editor's border. The editor owns the
		// shared surface, focus border and intrinsic height.
		if !opts.HideStepper {
			// TODO(mygo 1.0): .Width(t.Space(3.5) + 1) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Position(style.Absolute), style.Top(1), style.Bottom(1), style.Right(1), style.Width(t.Space(3.5)+1), style.Align(style.Stretch)).Children(func() {
				ui.Box().Style(style.Width(1), style.NoShrink(true), style.Background(style.Palette.Border))
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					button := func(up bool) ui.Element {
						b := ui.ButtonBase().Style(style.Width(style.Fill), style.Height(0), style.Grow(1), style.Padding(0))
						// Only the outer corners are rounded; interaction backgrounds
						// meet the central separator with square corners.
						radius := max(float32(0), t.Radius-1)
						if up {
							// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
							b.Radius(0, radius, 0, 0)
						} else {
							// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
							b.Radius(0, 0, radius, 0)
						}
						b.Disabled((up && *value >= hi) || (!up && *value <= lo))
						if !b.IsDisabled() {
							// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							if b.Pressed() {
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								b.Background(style.Palette.SurfacePressed)
							} else if b.Hovered() {
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								b.Background(style.Palette.SurfaceHover)
							}
						}
						b.DrawOver(func(p *ui.Painter, r ui.Rect) {
							icon := lucide.ChevronDown()
							if up {
								icon = lucide.ChevronUp()
							}
							size := t.Space(2.5)
							p.Icon(icon, ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, style.Palette.Text)
						})
						return dimmed(b)
					}
					n.increase = button(true)
					ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(style.Palette.Border))
					n.decrease = button(false)
					n.increase.OnClick(func() {
						advance(step)
					})
					n.decrease.OnClick(func() {
						advance(-step)
					})
				})
			})
		}
		n.input.Range(lo, hi, *value).Step(step)
	})
	state.value = *value
	n.Label("")
	return n
}

// numberKeyboard resolves a number field's on-screen keyboard: the choice
// the options give, or a numeric pad, a decimal one when the bounds or the
// step allow fractions. MyGo's kinds carry no signed variant, so bounds
// below zero change nothing.
func numberKeyboard(configured ui.KeyboardKind, lo, hi, step float64) ui.KeyboardKind {
	if configured != ui.KeyboardDefault {
		return configured
	}
	if lo != math.Trunc(lo) || hi != math.Trunc(hi) || step != math.Trunc(step) {
		return ui.KeyboardDecimal
	}
	return ui.KeyboardNumber
}
