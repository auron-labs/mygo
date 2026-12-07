package components

import (
	"strconv"
	"strings"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// colorField makes field i of a ColorView: R, G and B (or H, S and B or L)
// with a scrubbable prefix, Hex as plain text, and opacity. The numeric
// fields' bounds follow the format the view shows when the field is made.
func colorField(st *colorViewState, value *ui.Signal[s.Color], i int, label string, set func(s.Color, colorFormat)) {
	words := localized()
	format := st.format.Peek()
	weight := float32(1)
	if i == 3 {
		weight = 2
	}
	box := ui.Box().Style(s.MinWidth(0), s.Grow(weight), s.Width(0))
	box.Children(func() {
		names := [5]string{words.Red, words.Green, words.Blue, words.HexColor, words.OpacityPercent}
		switch format {
		case colorHSBA:
			names[0], names[1], names[2] = words.HueDegrees, words.SaturationPercent, words.BrightnessPercent
		case colorHSLA:
			names[0], names[1], names[2] = words.HueDegrees, words.SaturationPercent, words.LightnessPercent
		}
		editor := func() *TextBoxControl {
			in := TextBox(st.fields[i], TextBoxOptions{LeadingText: label}).Label(names[i])
			in.Style(s.MinWidth(0), s.Width(s.Fill))
			var start, end int
			in.OnChange(func() {
				draft := st.fields[i].Peek()
				if !st.acceptDraft(i, draft, value.Peek()) {
					st.setField(i, st.accepted[i])
					if start == 0 && end == 0 {
						start, end = len(st.accepted[i]), len(st.accepted[i])
					}
					in.SetTextSelection(start, end)
					return
				}
				st.editing = i
				defer func() { st.editing = -1 }()
				if i == 3 {
					if next, ok := parseColorHex(draft, value.Peek().A); ok {
						set(next, colorRGBA)
					}
				} else if n, err := strconv.ParseFloat(strings.TrimSuffix(draft, "%"), 64); err == nil {
					next, source := st.setChannel(i, n, value.Peek())
					set(next, source)
				}
				st.accepted[i] = draft
				start, end = in.TextSelection()
			})
			// A draft lasts while the field has the focus: blur and Enter
			// replace it with the color's own text.
			canonical := func() { st.setField(i, st.texts(value.Peek())[i]) }
			in.OnFocus(func(on bool) {
				if !on {
					canonical()
				}
			})
			in.OnSubmit(canonical)
			return in
		}
		// Hex is text notation, not an adjustable packed integer.
		if i == 3 {
			editor()
			return
		}
		_, hi := st.channel(i, value.Peek())
		precision := 1.0
		if i == 4 || format != colorRGBA {
			precision = .1
		}
		n := numberInput(st.channels[i], 0, hi, 1, NumberInputOptions{LeadingText: label, HideStepper: true}, editor, 1, precision)
		n.Label(names[i]).Style(s.Width(s.Fill), s.MinWidth(0))
		n.OnChange(func() {
			next, source := st.setChannel(i, st.channels[i].Peek(), value.Peek())
			set(next, source)
		})
	})
}
