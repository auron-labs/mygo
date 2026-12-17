package components

import (
	"math"
	"strconv"
	"strings"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// NumberInputControl exposes layout on Element and editing on the text field.
// Keep this handle to call OnChange after applying Element layout methods.
type NumberInputControl struct {
	ui.Element
	input                    *TextBoxControl
	increase, decrease, grip ui.Element
	onChange                 func()
	words                    localization
}

// OnChange runs fn after the user changes the value, not for initial
// clamping or the application's own writes.
func (n *NumberInputControl) OnChange(fn func()) *NumberInputControl {
	n.onChange = fn
	return n
}

// Label names the text field and any optional drag handle and step buttons.
func (n *NumberInputControl) Label(label string) *NumberInputControl {
	n.input.Label(label)
	for _, part := range []struct {
		e      ui.Element
		action string
	}{{n.grip, "adjust"}, {n.increase, "increase"}, {n.decrease, "decrease"}} {
		if part.e.Valid() {
			part.e.Label(n.words.numberAction(part.action, label))
		}
	}
	return n
}

// AutoFocus focuses the editable text field.
func (n *NumberInputControl) AutoFocus() *NumberInputControl {
	n.input.AutoFocus()
	return n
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
	// Suffix is a unit written after the number in the text, such as "%", " px"
	// or " s", shown while idle and while editing. Typed text may include it,
	// with or without the space, and is read with it removed. It is part of the
	// field's text, so it is not muted or protected from deletion.
	Suffix string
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
func NumberInput(value *ui.Signal[float64], lo, hi, step float64, options ...NumberInputOptions) *NumberInputControl {
	if len(options) > 1 {
		panic("components.NumberInput: at most one options value required")
	}
	var opts NumberInputOptions
	if len(options) == 1 {
		opts = options[0]
	}
	return numberInput(value, lo, hi, step, opts, nil, step, step)
}

func numberFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// numberPrecision is the number of decimals v is written with.
func numberPrecision(v float64) int {
	text := strconv.FormatFloat(v, 'f', -1, 64)
	if i := strings.IndexByte(text, '.'); i >= 0 {
		return len(text) - i - 1
	}
	return 0
}

// The custom editor preserves color-specific draft validation and percent
// notation while sharing layout, accessibility, stepping and pointer scrubbing.
func numberInput(value *ui.Signal[float64], lo, hi, step float64, opts NumberInputOptions, editor func() *TextBoxControl, dragScale, dragStep float64) *NumberInputControl {
	if value == nil || !numberFinite(value.Peek()) || !numberFinite(lo) || !numberFinite(hi) || hi < lo || !numberFinite(step) || step <= 0 {
		panic("components.NumberInput: finite value and ordered bounds, and positive finite step required")
	}
	clamp := func(v float64) float64 { return max(lo, min(hi, v)) }
	format := func() string { return strconv.FormatFloat(value.Peek(), 'f', -1, 64) + opts.Suffix }
	unit := strings.TrimSpace(opts.Suffix)
	n := &NumberInputControl{words: localized()}
	text := ui.NewSignal(strconv.FormatFloat(clamp(value.Peek()), 'f', -1, 64) + opts.Suffix)
	// shown is the value the text was made from, or that typing set; held
	// says a scrub is under way from scrub.
	var (
		shown, scrub float64
		held         bool
	)
	set := func(v float64) {
		v = clamp(v)
		if value.Peek() != v {
			shown = v
			value.Set(v)
			if n.onChange != nil {
				n.onChange()
			}
		}
	}
	advance := func(delta float64) {
		// Decimal arithmetic through shortest decimal representations avoids
		// accumulating binary tails for ordinary fractional steps.
		v := value.Peek() + delta
		p := math.Pow10(max(numberPrecision(value.Peek()), numberPrecision(step)))
		if numberFinite(v*p) && numberFinite(p) {
			v = math.Round(v*p) / p
		}
		set(v)
		text.Set(format())
	}
	// An application's value, clamped, replaces the text, even a focused draft.
	shown = clamp(value.Peek())
	ui.Watch(value.Get, func(v, _ float64) {
		if v != clamp(v) {
			value.Set(clamp(v))
			return
		}
		if v != shown {
			shown, held = v, false
			text.Set(format())
		}
	})

	n.Element = ui.Row().Style(s.Align(s.Stretch), themed(func(t *ui.Theme) s.Attr { return s.Width(t.Space(32)) })).Role(ui.RoleGroup)
	leading := TextBoxOptions{LeadingText: opts.LeadingText, LeadingIcon: opts.LeadingIcon}
	n.Element.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			if editor != nil {
				n.input = editor()
			} else {
				n.input = TextBox(text, leading)
				n.input.Style(s.Width(s.Fill), s.MinWidth(0))
				n.input.OnChange(func() {
					if v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text.Peek()), unit)), 64); err == nil && numberFinite(v) && v >= lo && v <= hi {
						set(v)
					}
				})
				n.input.OnSubmit(func() { text.Set(format()) })
				n.input.OnFocus(func(in bool) {
					if !in {
						text.Set(format())
					}
				})
				n.input.OnShortcut(0, ui.KeyUp, func() { advance(step) })
				n.input.OnShortcut(0, ui.KeyDown, func() { advance(-step) })
			}
			// The editor takes the number field's own keyboard traits,
			// whatever editor built it, as the color fields' does.
			n.input.keyboard(keyboardOptions{
				Keyboard:    numberKeyboard(opts.Keyboard, lo, hi, step),
				ReturnKey:   opts.ReturnKey,
				Capitalize:  opts.Capitalize,
				Autofill:    opts.Autofill,
				Autocorrect: opts.Autocorrect,
			})
			if !opts.HideStepper {
				n.input.Style(themed(func(t *ui.Theme) s.Attr {
					return s.Padding(t.Space(1.5), t.Space(6)+1, t.Space(1.5), textBoxInset(t, leading))
				}))
			}
			if opts.LeadingText != "" || opts.LeadingIcon != nil {
				n.grip = numberGrip(value, lo, hi, step, dragScale, dragStep, leading, set, advance, func() { text.Set(format()) }, &scrub, &held)
			}
		})
		// Overlay the stepper inside the editor's border. The editor owns the
		// shared surface, focus border and intrinsic height.
		if !opts.HideStepper {
			n.increase, n.decrease = numberStepper(value, lo, hi, step, advance)
		}
		n.input.Range(lo, hi, value).Step(step)
	})
	n.Label("")
	return n
}

// numberGrip is the drag handle over the editor's leading icon and text:
// dragging, a finger or the arrow keys change the value.
func numberGrip(value *ui.Signal[float64], lo, hi, step, dragScale, dragStep float64, leading TextBoxOptions, set func(float64), advance func(float64), restore func(), scrub *float64, held *bool) ui.Element {
	grip := ui.Box().Focusable().Role(ui.RoleSlider).Style(
		s.Position(s.Absolute), s.Left(1), s.Top(1), s.Bottom(1), s.Cursor(s.CursorResizeEW),
		themed(func(t *ui.Theme) s.Attr { return s.Width(textBoxInset(t, leading)) }))
	// drag moves the scrub by dx DIPs and sets the value it reaches.
	drag := func(dx float32) {
		if !*held {
			*scrub, *held = value.Peek(), true
		}
		unit := float64(ui.Current().Theme().Space(.25))
		*scrub = max(lo, min(hi, *scrub+float64(dx)/unit*dragScale))
		v := *scrub
		// Dividing by the reciprocal avoids binary tails for ordinary
		// decimal steps. Extreme finite steps can overflow the quotient;
		// retain the bounded value.
		p := 1 / dragStep
		if numberFinite(p) && p > 0 && numberFinite(v*p) {
			v = math.Round(v*p) / p
		}
		set(v)
		restore()
	}
	var last float32
	grip.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			*held, last = false, ev.Window.X
			grip.Focus()
		case ui.PointerMove:
			dx := ev.Window.X - last
			last = ev.Window.X
			if dx != 0 {
				drag(dx)
			}
		case ui.PointerRelease, ui.PointerCancel:
			*held = false
		}
	})
	// A touchscreen sends a finger drag as raw touches beside the scrolling
	// it makes of it.
	var fingers fingerTrack
	fingers.attach(grip, fingerHorizontal, func() bool { return true }, func(dx, _ float32) { drag(dx) })
	grip.OnShortcut(0, ui.KeyRight, func() { advance(step) })
	grip.OnShortcut(0, ui.KeyUp, func() { advance(step) })
	grip.OnShortcut(0, ui.KeyLeft, func() { advance(-step) })
	grip.OnShortcut(0, ui.KeyDown, func() { advance(-step) })
	grip.OnShortcut(0, ui.KeyHome, func() { set(lo); restore() })
	grip.OnShortcut(0, ui.KeyEnd, func() { set(hi); restore() })
	grip.Range(lo, hi, value).Step(step)
	return grip
}

// numberStepper makes the up and down buttons over the editor's right edge.
func numberStepper(value *ui.Signal[float64], lo, hi, step float64, advance func(float64)) (increase, decrease ui.Element) {
	ui.Row().Style(
		s.Position(s.Absolute), s.Top(1), s.Bottom(1), s.Right(1), s.Align(s.Stretch),
		themed(func(t *ui.Theme) s.Attr { return s.Width(t.Space(3.5) + 1) })).Children(func() {
		ui.Box().Style(s.Width(1), s.NoShrink(true), s.Background(s.Palette.Border))
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			button := func(up bool) ui.Element {
				b := ui.ButtonBase().Style(
					s.Width(s.Fill), s.Height(0), s.Grow(1), s.Padding(0),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
					// Only the outer corners are rounded; interaction backgrounds
					// meet the central separator with square corners.
					themed(func(t *ui.Theme) s.Attr {
						radius := max(float32(0), t.Radius-1)
						if up {
							return s.Radius(0, radius, 0, 0)
						}
						return s.Radius(0, 0, radius, 0)
					}))
				b.Disabled(func() bool {
					v := value.Get()
					return up && v >= hi || !up && v <= lo
				})
				b.DrawOver(func(p *ui.Painter, r ui.Rect) {
					icon := lucide.ChevronDown()
					if up {
						icon = lucide.ChevronUp()
					}
					size := p.Theme().Space(2.5)
					p.Icon(icon, ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, s.Palette.Text)
				})
				return dimmed(b)
			}
			increase = button(true)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			decrease = button(false)
			increase.OnClick(func() { advance(step) })
			decrease.OnClick(func() { advance(-step) })
		})
	})
	return increase, decrease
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
