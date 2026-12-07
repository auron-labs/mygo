package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TextBoxOptions configures TextBox and TextBoxBuffer editing behavior and appearance.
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

// TextBoxControl exposes layout on Element and editing on the input, a
// single-line text input or a multiline text area. Keep this handle to call
// Placeholder, OnChange, OnSubmit and the other editing methods after applying
// Element methods, which return ui.Element.
type TextBoxControl struct {
	ui.Element
	input *ui.TextInputElement
	area  *ui.TextAreaElement
}

// Label supplies the accessible name of the input.
func (t *TextBoxControl) Label(label string) *TextBoxControl {
	t.Element.Label(label)
	return t
}

// AutoFocus focuses the input as it first shows.
func (t *TextBoxControl) AutoFocus() *TextBoxControl {
	t.Element.AutoFocus()
	return t
}

// Placeholder shows text while the input is empty.
func (t *TextBoxControl) Placeholder(text string) *TextBoxControl {
	if t.area != nil {
		t.area.Placeholder(text)
	} else {
		t.input.Placeholder(text)
	}
	return t
}

// OnChange runs fn after the user edits the text.
func (t *TextBoxControl) OnChange(fn func()) *TextBoxControl {
	if t.area != nil {
		t.area.OnChange(fn)
	} else {
		t.input.OnChange(fn)
	}
	return t
}

// OnSubmit runs fn when Enter is pressed in a single-line input, or Cmd+Enter
// in a multiline one.
func (t *TextBoxControl) OnSubmit(fn func()) *TextBoxControl {
	if t.area != nil {
		t.area.OnSubmit(fn)
	} else {
		t.input.OnSubmit(fn)
	}
	return t
}

// Password hides the text of a single-line input while on is true. It does
// nothing for a multiline input.
func (t *TextBoxControl) Password(on bool) *TextBoxControl {
	if t.input != nil {
		t.input.Password(on)
	}
	return t
}

// Lines sets how many lines a multiline input shows at least and at most. It
// does nothing for a single-line input.
func (t *TextBoxControl) Lines(min, max int) *TextBoxControl {
	if t.area != nil {
		t.area.Lines(min, max)
	}
	return t
}

// TextSelection returns the selection as runes of the text, the caret where
// start and end are equal.
func (t *TextBoxControl) TextSelection() (start, end int) {
	if t.area != nil {
		return t.area.TextSelection()
	}
	return t.input.TextSelection()
}

// SetTextSelection selects the runes from start to end, or puts the caret at
// start when they are equal.
func (t *TextBoxControl) SetTextSelection(start, end int) *TextBoxControl {
	if t.area != nil {
		t.area.SetTextSelection(start, end)
	} else {
		t.input.SetTextSelection(start, end)
	}
	return t
}

// TextBox creates a text input editing value. Configure mode and read-only
// state through options so styling matches behavior. Other input properties
// are methods of the returned control, such as Label, Placeholder, Password
// (single-line only) and Lines (multiline only); layout is the Element's.
func TextBox(value *ui.Signal[string], options TextBoxOptions) *TextBoxControl {
	t := &TextBoxControl{}
	if options.Multiline {
		t.area = ui.TextAreaBase(value)
		t.Element = t.area.Element
	} else {
		t.input = ui.TextInputBase(value)
		t.Element = t.input.Element
	}
	return styleTextBox(t, options)
}

// TextBoxBuffer creates a text input editing an application-owned buffer.
// Keep the non-nil buffer across builds; ordinary editing does not materialize
// the whole document as a string. Options and methods follow TextBox.
func TextBoxBuffer(value *ui.TextBuffer, options TextBoxOptions) *TextBoxControl {
	t := &TextBoxControl{}
	if options.Multiline {
		t.area = ui.TextAreaBufferBase(value)
		t.Element = t.area.Element
	} else {
		t.input = ui.TextInputBufferBase(value)
		t.Element = t.input.Element
	}
	return styleTextBox(t, options)
}

func styleTextBox(t *TextBoxControl, options TextBoxOptions) *TextBoxControl {
	if t.area != nil {
		t.area.ReadOnly(options.ReadOnly)
	} else {
		t.input.ReadOnly(options.ReadOnly)
	}
	t.keyboard(keyboardOptions{
		Keyboard:    options.Keyboard,
		ReturnKey:   options.ReturnKey,
		Capitalize:  options.Capitalize,
		Autofill:    options.Autofill,
		Autocorrect: options.Autocorrect,
	})
	t.Element.Style(themed(func(t *ui.Theme) s.Attr { return textBoxFace(t, options) }))
	if options.LeadingIcon != nil || options.LeadingText != "" {
		t.Element.DrawOver(func(p *ui.Painter, r ui.Rect) { drawTextBoxLeading(p, r, options) })
	}
	dimmed(t.Element)
	return t
}

// textBoxFace is the field's surface, border and padding, which reserves
// room on the left for a leading icon and text.
func textBoxFace(t *ui.Theme, options TextBoxOptions) s.Attr {
	// Let host surfaces and native sidebar materials show through the field.
	background := s.Palette.Surface.Alpha(0.5)
	if options.ReadOnly {
		background = t.Surface.Mix(t.Text, 0.04).Alpha(0.5)
	}
	neutral := t.Border.Mix(t.Text, 0.25)
	focused := s.Palette.Accent
	if options.ReadOnly {
		focused = neutral
	}
	inset := textBoxInset(t, options)
	face := s.Of(
		s.Padding(t.Space(1.5), t.Space(2.5), t.Space(1.5), inset), s.Radius(t.Radius), s.Background(background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.BorderColor(neutral)), s.Focused(s.BorderColor(focused)))
	if options.Multiline {
		return s.Of(face, s.MinHeight(t.Space(20)))
	}
	return face
}

// textBoxInset is the left padding: the icon's room, then the prefix's.
func textBoxInset(t *ui.Theme, options TextBoxOptions) float32 {
	inset := t.Space(2.5)
	if options.LeadingIcon != nil {
		inset = t.Space(8)
	}
	if options.LeadingText != "" {
		inset += ui.ShapeText(options.LeadingText, s.Of(), 0).Width + t.Space(2)
	}
	return inset
}

func drawTextBoxLeading(p *ui.Painter, r ui.Rect, options TextBoxOptions) {
	t := p.Theme()
	// A multiline field aligns them with its first line.
	centered := func(size float32) float32 {
		if options.Multiline {
			return r.Y + 1 + t.Space(1.5)
		}
		return r.Y + (r.H-size)/2
	}
	left := t.Space(2.5)
	if icon := options.LeadingIcon; icon != nil {
		size := t.Space(4)
		p.Icon(icon, ui.Rect{X: r.X + t.Space(2.5), Y: centered(size), W: size, H: size}, s.Palette.TextMuted)
		left = t.Space(8)
	}
	if options.LeadingText != "" {
		l := p.ShapeText(options.LeadingText, s.Of(), 0)
		p.Clip(r, t.Radius, func() { p.Text(l, r.X+1+left, centered(l.Height), s.Palette.TextMuted) })
	}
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

// keyboard sets the keyboard traits k describes on the editor.
func (t *TextBoxControl) keyboard(k keyboardOptions) {
	if t.area != nil {
		t.area.Keyboard(k.Keyboard).ReturnKey(k.ReturnKey).Capitalize(k.Capitalize).Autofill(k.Autofill)
		if k.Autocorrect != nil {
			t.area.Autocorrect(*k.Autocorrect)
		}
		return
	}
	t.input.Keyboard(k.Keyboard).ReturnKey(k.ReturnKey).Capitalize(k.Capitalize).Autofill(k.Autofill)
	if k.Autocorrect != nil {
		t.input.Autocorrect(*k.Autocorrect)
	}
}
