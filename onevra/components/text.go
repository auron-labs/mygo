package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	// TextOptions selects editing behavior without adding input decoration.
)

type TextOptions struct {
	// Editable binds single-line editing to application-owned text. Nil keeps
	// display text; otherwise *Editable supplies the text instead of value.
	// Edits update the binding immediately, not on Enter or blur.
	Editable *string
}

// TextControl exposes the layout element. Keep this handle to query Changed or
// Submitted after applying Element methods, which return ui.Element.
type TextControl struct {
	ui.Element
	input    ui.Element
	editable bool
}

// Changed reports a user edit to the bound value.
func (t *TextControl) Changed() bool {
	// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
	return t.editable && t.input.Changed()
}

// Submitted reports Enter in editable text.
func (t *TextControl) Submitted() bool {
	// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
	return t.editable && t.input.Submitted()
}

// Label supplies the accessible name of the text or its editor.
func (t *TextControl) Label(label string) *TextControl {
	t.Element.Label(label)
	if t.editable {
		t.input.Label(label)
	}
	return t
}

// AutoFocus focuses the editor when editing is enabled.
func (t *TextControl) AutoFocus() *TextControl {
	if t.editable {
		t.input.AutoFocus()
	} else {
		t.Element.AutoFocus()
	}
	return t
}

// Text creates text inheriting the frame theme and parent font, size and color.
// With no Editable binding it is MyGo's text primitive, including wrapping and
// RichText composition. Editable text is single-line, like an inline name, and
// adds only the native editor's caret and selection, not a background, border,
// padding or focus ring. MyGo owns input, shaping and rendering.
//
//	text := Text(c, name, TextOptions{Editable: &name})
//	text.Label("Name").Bold()
//	if text.Changed() { /* use name */ }
//
// Apply layout and typography to the returned Element as usual. When editing,
// call Label and AutoFocus on TextControl before Element styling methods. Key a
// parent container for stable identity across reordering, not this element.
func Text(value string, options ...TextOptions) *TextControl {
	if len(options) > 1 {
		panic("components.Text: at most one options value")
	}
	var binding *string
	if len(options) == 1 {
		binding = options[0].Editable
	}
	if binding == nil {
		return &TextControl{Element: ui.Text(value)}
	}
	t := &TextControl{Element: ui.Box().Style(s.MinWidth(0)), editable: true}
	t.Element.Children(func() {
		// The text primitive owns intrinsic sizing, including inherited styles.
		// The unstyled editor follows that rectangle instead of using its fixed
		// intrinsic width. One extra DIP holds the caret without shifting text;
		// it takes no layout space. Empty text still has a hit area.
		ui.Text(*binding).Style(s.SingleLine(true), s.MinWidth(1), s.Opacity(0)).Unselectable().Role(ui.RoleNone)
		t.input = ui.TextInputBase(binding).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(-1), s.MinWidth(0)).FocusRing(false)
	})
	return t
}
