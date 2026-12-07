package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// TextBoxOptions configures TextBox and TextBoxBuffer editing behavior and appearance.
)

type TextBoxOptions struct {
	// Multiline accepts line breaks; the default is a single-line input.
	Multiline bool
	// ReadOnly allows focus, selection and copying, but not editing. It uses
	// a muted background and neutral border even when focused.
	ReadOnly bool
	// LeadingIcon is an optional decorative SVG, for example lucide.Search().
	// It reserves space on the left and aligns with the first line in multiline
	// mode. Supply the accessible name with Label. Nil leaves no icon or gap.
	LeadingIcon *ui.SVG
	// LeadingText is a non-editable, theme-font prefix inside the field, such as
	// "R", "#" or "$". It follows LeadingIcon when both are set, reserves measured
	// space and does not become part of the value, selection or copied text.
	// Keep it short and single-line; supply the accessible name with Label.
	LeadingText string
	// Keyboard, ReturnKey, Capitalize and Autofill describe the field to the
	// on-screen keyboards of phones and tablets, as MyGo's same-named editor
	// methods do; zero values keep the keyboard's defaults. Autocorrect turns
	// the keyboard's corrections and suggestions on or off; nil leaves them to
	// the keyboard.
	Keyboard    ui.KeyboardKind
	ReturnKey   ui.ReturnKeyKind
	Capitalize  ui.CapitalizeKind
	Autofill    ui.AutofillKind
	Autocorrect *bool
}

// TextBox creates a text input editing *value. Configure mode and read-only
// state through options, not the returned Element's ReadOnly method, so styling
// matches behavior. Other MyGo input properties can be chained normally, such as
// Label, Placeholder, Password (single-line only) and Lines (multiline only).
// For stable identity, key a parent container rather than this element:
// interaction styling is resolved during construction.
func TextBox(value *string, options TextBoxOptions) ui.Element {
	var e ui.Element
	if options.Multiline {
		e = ui.TextAreaBase(value)
	} else {
		e = ui.TextInputBase(value)
	}
	return styleTextBox(e, options)
}

// TextBoxBuffer creates a text input editing an application-owned buffer.
// Keep the non-nil buffer across builds; ordinary editing does not materialize
// the whole document as a string. Options and chained input properties follow
// TextBox, including its parent-key requirement for stable identity.
func TextBoxBuffer(value *ui.TextBuffer, options TextBoxOptions) ui.Element {
	var e ui.Element
	if options.Multiline {
		e = ui.TextAreaBufferBase(value)
	} else {
		e = ui.TextInputBufferBase(value)
	}
	return styleTextBox(e, options)
}

func styleTextBox(e ui.Element, options TextBoxOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	if options.Multiline {
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		e.MinHeight(t.Space(20))
	}
	e.ReadOnly(options.ReadOnly)
	applyKeyboard(e, keyboardOptions{
		Keyboard:    options.Keyboard,
		ReturnKey:   options.ReturnKey,
		Capitalize:  options.Capitalize,
		Autofill:    options.Autofill,
		Autocorrect: options.Autocorrect,
	})
	background, border := s.Palette.Surface, s.Palette.Border
	if options.ReadOnly {
		background = background.Mix(t.Text, 0.04)
	}
	// Let host surfaces and native sidebar materials show through the field.
	background = background.Alpha(0.5)
	// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
	if !e.IsDisabled() {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case e.Focused() && !options.ReadOnly:
			border = s.Palette.Accent
		case e.Focused() || e.Hovered():
			border = t.Border.Mix(t.Text, 0.25)
		}
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	e.Padding(t.Space(1.5), t.Space(2.5)).Radius(t.Radius).Background(background).Border(1, border)
	if options.LeadingIcon != nil || options.LeadingText != "" {
		span := ui.Span{Text: options.LeadingText, Style: s.TextColor(s.Palette.TextMuted)}
		// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
		width, height := c.MeasureText(0, span)
		left := t.Space(2.5)
		if options.LeadingIcon != nil {
			left = t.Space(8)
		}
		inset := left
		if options.LeadingText != "" {
			inset += width + t.Space(2)
		}
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		e.Padding(t.Space(1.5), t.Space(2.5), t.Space(1.5), inset)
		e.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if icon := options.LeadingIcon; icon != nil {
				size := t.Space(4)
				y := r.Y + (r.H-size)/2
				if options.Multiline {
					y = r.Y + 1 + t.Space(1.5)
				}
				p.Icon(icon, ui.Rect{X: r.X + t.Space(2.5), Y: y, W: size, H: size}, s.Palette.TextMuted)
			}
			if options.LeadingText != "" {
				y := r.Y + (r.H-height)/2
				if options.Multiline {
					y = r.Y + 1 + t.Space(1.5)
				}
				p.Clip(r, t.Radius, func() {
					// TODO(mygo 1.0): RichText reads ui.Current() itself in 1.0, where this call gave it a context taken elsewhere: call it while that window's view, handlers or effects run, or keep the context in a parameter of another type
					p.RichText(y, 0, span)
				})
			}
		})
	}
	return dimmed(e)
}

// keyboardOptions collects what a text field tells the on-screen keyboards
// of phones and tablets, as MyGo's same-named editor methods set it. Zero
// values keep the keyboard's defaults; a nil Autocorrect leaves the
// keyboard's own corrections and suggestions.
type keyboardOptions struct {
	Keyboard    ui.KeyboardKind
	ReturnKey   ui.ReturnKeyKind
	Capitalize  ui.CapitalizeKind
	Autofill    ui.AutofillKind
	Autocorrect *bool
}

// applyKeyboard sets the keyboard traits k describes on the editor e, in the
// frames that call it, as the options an application gave resolve during
// construction.
func applyKeyboard(e ui.Element, k keyboardOptions) {
	e.Keyboard(k.Keyboard).ReturnKey(k.ReturnKey).Capitalize(k.Capitalize).Autofill(k.Autofill)
	if k.Autocorrect != nil {
		e.Autocorrect(*k.Autocorrect)
	}
}
