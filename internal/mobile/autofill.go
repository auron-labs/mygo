package mobile

import (
	"runtime"
	"slices"

	"github.com/auron-labs/mygo/internal/mobile/wire"
	"github.com/auron-labs/mygo/internal/platform"
)

// AutofillSurface is what the content gives the host for the text inputs
// marked for autofill, so that a password manager can see and fill a whole
// sign-in form. iOS draws a real text field for each marked input, through
// the snapshot; Android draws them itself and reports them to Autofill.
func (s *surface) NativeAutofill() bool { return runtime.GOOS == "ios" }

// PlaceAutofill keeps the fields and encodes them for the host
// (encodeAutofillFields): for each field, in order, its ID and node ID;
// its traits (multiline, secure, keyboard, return key, capitalize,
// autocorrect, autofill); value, placeholder and label; disabled and
// focused; show and seq; opacity; frame and clip; covers; text,
// placeholder, caret and background colors; font size and weight; and
// alignment. Colors are four integers, red, green, blue and alpha.
func (s *surface) PlaceAutofill(fields []platform.AutofillField) {
	s.autofill = slices.Clone(fields)
	var w wire.Writer
	for _, f := range fields {
		w.Int(int(f.ID))
		w.Int(int(f.Node))
		w.Bool(f.Traits.Multiline)
		w.Bool(f.Traits.Secure)
		w.String(traitName(keyboardNames[:], int(f.Traits.Keyboard)))
		w.String(traitName(returnNames[:], int(f.Traits.ReturnKey)))
		w.String(traitName(capitalizeNames[:], int(f.Traits.Capitalize)))
		w.String(traitName(autocorrectNames[:], int(f.Traits.Autocorrect)))
		w.String(traitName(autofillNames[:], int(f.Traits.Autofill)))
		w.String(f.Value)
		w.String(f.Placeholder)
		w.String(f.Label)
		w.Bool(f.Disabled)
		w.Bool(f.Focused)
		w.Int(int(f.Show))
		w.Int(int(f.Seq))
		w.Float(f.Opacity)
		w.Float(f.Frame.X)
		w.Float(f.Frame.Y)
		w.Float(f.Frame.W)
		w.Float(f.Frame.H)
		w.Float(f.Clip.X)
		w.Float(f.Clip.Y)
		w.Float(f.Clip.W)
		w.Float(f.Clip.H)
		w.Int(len(f.Covers))
		for _, r := range f.Covers {
			w.Float(r.X)
			w.Float(r.Y)
			w.Float(r.W)
			w.Float(r.H)
		}
		writeAutofillColor(&w, f.TextColor)
		writeAutofillColor(&w, f.PlaceholderColor)
		writeAutofillColor(&w, f.CaretColor)
		writeAutofillColor(&w, f.Background)
		w.Float(f.FontSize)
		w.Int(f.FontWeight)
		w.Int(int(f.Align))
	}
	s.w.b.call(&wire.SetAutofillFields{ID: s.w.id, Fields: w.Buf}, nil)
}

func traitName(names []string, i int) string {
	if i >= 0 && i < len(names) {
		return names[i]
	}
	return ""
}

func writeAutofillColor(w *wire.Writer, c platform.Color) {
	w.Int(int(c.R))
	w.Int(int(c.G))
	w.Int(int(c.B))
	w.Int(int(c.A))
}

// autofillClient returns the client of a field of the last snapshot.
func (s *surface) autofillClient(field int) platform.AutofillClient {
	for _, f := range s.autofill {
		if int(f.ID) == field {
			return f.Client
		}
	}
	return nil
}

func (s *surface) autofillEdited(e *wire.AutofillEditedEvent) string {
	if c := s.autofillClient(e.Field); c != nil {
		return c.SetText(e.Text, uint64(e.Seq))
	}
	return e.Text
}

func (s *surface) autofillFocused(field int) {
	if c := s.autofillClient(field); c != nil {
		c.Focus()
	}
}
