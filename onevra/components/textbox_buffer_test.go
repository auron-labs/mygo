package components

import (
	"bytes"
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestTextBoxBufferEditing(t *testing.T) {
	for _, dark := range []bool{false, true} {
		buffer := ui.NewTextBuffer("")
		options := ui.NewSignal(TextBoxOptions{LeadingIcon: lucide.Search()})
		tt := textBoxTester(dark, 300, 120, nil, buffer, options, func(in *TextBoxControl) {
			in.Label("Buffer").Style(s.Width(240), s.Height(100))
		})
		// A new input has not the focus: click it, and put the caret at the end.
		edit := func(o TextBoxOptions) {
			options.Set(o)
			tt.Frame()
			tt.ClickAt(ui.Point{X: 18, Y: 15})
			tt.Key(ui.Ctrl, ui.KeyEnd) // the text's end on every platform, as Cmd+Down is on macOS
		}
		tt.ClickAt(ui.Point{X: 18, Y: 15})
		tt.Type("Hello 世界")
		tt.Key(0, ui.KeyEnter)
		if got := buffer.String(); got != "Hello 世界" {
			t.Fatalf("single-line editing: %q", got)
		}
		edit(TextBoxOptions{LeadingIcon: lucide.Search(), Multiline: true})
		tt.Key(0, ui.KeyEnter)
		tt.Type("Second line")
		if got := buffer.String(); got != "Hello 世界\nSecond line" {
			t.Fatalf("multiline editing: %q", got)
		}
		edit(TextBoxOptions{LeadingIcon: lucide.Search(), Multiline: true, ReadOnly: true})
		tt.Type("ignored")
		tt.Key(0, ui.KeyBackspace)
		if got := buffer.String(); got != "Hello 世界\nSecond line" {
			t.Fatalf("read-only editing: %q", got)
		}
		edit(TextBoxOptions{LeadingIcon: lucide.Search()})
		tt.Key(0, ui.KeyEnter)
		tt.Type("!")
		if got := buffer.String(); got != "Hello 世界\nSecond line!" {
			t.Fatalf("restored single-line editing: %q", got)
		}
	}
}

func TestTextBoxBufferAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, multiline := range []bool{false, true} {
			for _, readOnly := range []bool{false, true} {
				for _, icon := range []*ui.SVG{nil, lucide.Search()} {
					text := "Hello 世界"
					options := ui.NewSignal(TextBoxOptions{Multiline: multiline, ReadOnly: readOnly, LeadingIcon: icon})
					configure := func(in *TextBoxControl) { in.Label("Input").Style(s.Width(240), s.Height(100)) }
					plain := textBoxTester(dark, 300, 120, ui.NewSignal(text), nil, options, configure)
					buffered := textBoxTester(dark, 300, 120, nil, ui.NewTextBuffer(text), options, configure)
					if !bytes.Equal(plain.Image().Pix, buffered.Image().Pix) {
						t.Fatal("buffer appearance differs from TextBox")
					}
					if err := plain.Click("Input"); err != nil {
						t.Fatal(err)
					}
					if err := buffered.Click("Input"); err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(plain.Image().Pix, buffered.Image().Pix) {
						t.Fatal("focused buffer appearance differs from TextBox")
					}
				}
			}
		}
	}
}

func TestTextBoxBufferExternalEditsAndSelection(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		buffer := ui.NewTextBuffer("Initial")
		var input *TextBoxControl
		tt := ui.NewTester(func() {
			input = TextBoxBuffer(buffer, TextBoxOptions{Multiline: multiline, ReadOnly: true}).Label("Buffer")
		}, 300, 120)
		before := append([]byte(nil), tt.Image().Pix...)
		buffer.Set("你好 world")
		tt.Frame()
		if bytes.Equal(before, tt.Image().Pix) {
			t.Fatal("external update not displayed")
		}
		if err := tt.Click("Buffer"); err != nil {
			t.Fatal(err)
		}
		input.SetTextSelection(0, 2)
		tt.Frame()
		if start, end := input.TextSelection(); !tt.Focused("Buffer") || start != 0 || end != 2 {
			t.Fatalf("read-only focus/selection: %d:%d", start, end)
		}
		tt.Type("ignored")
		if got := buffer.String(); got != "你好 world" {
			t.Fatalf("read-only selection changed buffer: %q", got)
		}
	}
}
