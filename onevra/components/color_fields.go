package components

import (
	"strconv"
	"strings"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

type colorFieldState struct {
	start, end int
}

func colorField(st *colorViewState, value *s.Color, i int, label string, set func(s.Color, colorFormat)) {
	words := localized()
	weight := float32(1)
	if i == 3 {
		weight = 2
	}
	box := ui.Box().Style(s.MinWidth(0), s.Grow(weight), s.Width(0))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	edit := ui.Local(box, "color-field", func() colorFieldState { return colorFieldState{} })
	box.Children(func() {
		names := [5]string{words.Red, words.Green, words.Blue, words.HexColor, words.OpacityPercent}
		if st.format == colorHSBA {
			names[0], names[1], names[2] = words.HueDegrees, words.SaturationPercent, words.BrightnessPercent
		}
		if st.format == colorHSLA {
			names[0], names[1], names[2] = words.HueDegrees, words.SaturationPercent, words.LightnessPercent
		}
		editor := func() ui.Element {
			previous := st.fields[i]
			in := TextBox(&st.fields[i], TextBoxOptions{LeadingText: label}).Label(names[i]).Style(s.MinWidth(0), s.Width(s.Fill))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
			if in.Changed() && !in.IsDisabled() {
				draft := st.fields[i]
				if !st.acceptDraft(i, draft, *value) {
					st.fields[i] = previous
					in.SetTextSelection(edit.start, edit.end)
				} else {
					if i == 3 {
						if next, ok := parseColorHex(draft, value.A); ok {
							set(next, colorRGBA)
							st.fields[i] = draft
						}
					} else if n, err := strconv.ParseFloat(strings.TrimSuffix(draft, "%"), 64); err == nil {
						next, source := st.setChannel(i, n, *value)
						set(next, source)
						st.fields[i] = draft
					}
				}
			}
			// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
			if !in.Focused() || in.Submitted() {
				old := st.fields
				st.sync(*value)
				canonical := st.fields[i]
				st.fields = old
				st.fields[i] = canonical
			}
			edit.start, edit.end = in.TextSelection()

			return in
		}
		// Hex is text notation, not an adjustable packed integer.
		if i == 3 {
			editor()
			return
		}
		current, hi := st.channel(i, *value)
		precision := 1.0
		if i == 4 || st.format != colorRGBA {
			precision = .1
		}
		n := numberInput(&current, 0, hi, 1, NumberInputOptions{LeadingText: label, HideStepper: true}, editor, 1, precision)
		n.Label(names[i]).FillWidth().MinWidth(0)
		if n.Changed() {
			next, source := st.setChannel(i, current, *value)
			set(next, source)
		}
	})
}
