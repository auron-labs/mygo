package components

import (
	"bytes"
	"image/color"
	"runtime"
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// textShortcutModifier is the key that makes a text shortcut: Cmd on macOS,
// Ctrl elsewhere.
func textShortcutModifier() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Cmd
	}
	return ui.Ctrl
}

// textBoxTester shows a TextBox that is made anew whenever its options change,
// as options are fixed once a TextBox is made. The new input has not the
// focus: tests give it by clicking.
func textBoxTester(dark bool, width, height float32, value *ui.Signal[string], buffer *ui.TextBuffer, options *ui.Signal[TextBoxOptions], configure func(*TextBoxControl)) *ui.Tester {
	return ui.NewTester(func() {
		ui.Current().SetTheme(theme.Palette(dark))
		ui.Dynamic(func() {
			var input *TextBoxControl
			if buffer != nil {
				input = TextBoxBuffer(buffer, options.Get())
			} else {
				input = TextBox(value, options.Get())
			}
			configure(input)
		})
	}, width, height)
}

func TestTextBoxLeadingIcon(t *testing.T) {
	for _, mode := range []bool{false, true} {
		for _, multiline := range []bool{false, true} {
			value := ui.NewSignal("")
			options := ui.NewSignal(TextBoxOptions{Multiline: multiline})
			tt := textBoxTester(mode, 300, 120, value, nil, options, func(in *TextBoxControl) {
				in.Label("Search").Style(s.Width(240), s.Height(100))
			})
			plain := append([]byte(nil), tt.Image().Pix...)
			options.Set(TextBoxOptions{Multiline: multiline, LeadingIcon: lucide.Search()})
			tt.Frame()
			img := tt.Image()
			changed := 0
			for y := 0; y < 120; y++ {
				for x := 0; x < 300; x++ {
					i := img.PixOffset(x, y)
					if !bytes.Equal(plain[i:i+4], img.Pix[i:i+4]) {
						changed++
						if x < 10 || x >= 26 || (multiline && y >= 24) || (!multiline && (y < 42 || y >= 58)) {
							t.Fatalf("icon outside leading inset: %d,%d", x, y)
						}
					}
				}
			}
			if changed == 0 {
				t.Fatal("leading icon not rendered")
			}
			options.Set(TextBoxOptions{Multiline: multiline})
			tt.Frame()
			if !bytes.Equal(plain, tt.Image().Pix) {
				t.Fatal("nil icon did not restore plain input")
			}
			options.Set(TextBoxOptions{Multiline: multiline, LeadingIcon: lucide.Search()})
			tt.Frame()
			tt.ClickAt(ui.Point{X: 18, Y: 15})
			tt.Type("query")
			if got := value.Peek(); got != "query" {
				t.Fatalf("leading inset did not focus input: %q", got)
			}
		}
	}
}

func TestTextBoxLeadingText(t *testing.T) {
	for _, mode := range []bool{false, true} {
		for _, multiline := range []bool{false, true} {
			for _, buffered := range []bool{false, true} {
				value := ui.NewSignal("")
				var buffer *ui.TextBuffer
				if buffered {
					buffer = ui.NewTextBuffer("")
				}
				base := TextBoxOptions{Multiline: multiline, LeadingIcon: lucide.Search()}
				options := ui.NewSignal(base)
				tt := textBoxTester(mode, 300, 120, value, buffer, options, func(in *TextBoxControl) {
					in.Label("Amount").Style(s.Width(240), s.Height(100))
				})
				text := func() string {
					if buffered {
						return buffer.String()
					}
					return value.Peek()
				}
				plain := append([]byte(nil), tt.Image().Pix...)
				with := func(edit func(*TextBoxOptions)) {
					o := base
					edit(&o)
					options.Set(o)
					tt.Frame()
				}
				with(func(o *TextBoxOptions) { o.LeadingText = "USD" })
				img := tt.Image()
				changed := 0
				for y := 0; y < 120; y++ {
					for x := 0; x < 300; x++ {
						i := img.PixOffset(x, y)
						if !bytes.Equal(plain[i:i+4], img.Pix[i:i+4]) {
							changed++
							if x < 32 || x > 70 {
								t.Fatalf("prefix displaced icon or escaped inset: %d,%d", x, y)
							}
						}
					}
				}
				if changed == 0 {
					t.Fatal("prefix missing")
				}
				// The prefix remains in the input's hit region but outside its buffer.
				tt.ClickAt(ui.Point{X: 40, Y: 15})
				tt.Type("123")
				if got := text(); got != "123" {
					t.Fatalf("prefix became editable: %q", got)
				}
				with(func(o *TextBoxOptions) { o.LeadingText, o.ReadOnly = "USD", true })
				tt.ClickAt(ui.Point{X: 40, Y: 15})
				tt.Type("4")
				if got := text(); got != "123" {
					t.Fatal("read-only prefix input changed")
				}
				with(func(o *TextBoxOptions) {})
				tt.ClickAt(ui.Point{X: 40, Y: 15})
				tt.Key(textShortcutModifier(), ui.KeyA)
				tt.Type("9")
				if got := text(); got != "9" {
					t.Fatal("removing prefix broke editing")
				}
			}
		}
	}
}

func TestTextBoxType(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := ui.NewSignal("")
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(theme.Palette(dark))
			TextBox(value, TextBoxOptions{}).Label("Name").Placeholder("Ada").AutoFocus()
		}, 300, 100)
		tt.Type("Ada")
		if got := value.Peek(); got != "Ada" {
			t.Errorf("dark=%v: typed %q", dark, got)
		}
	}
}

func TestTextBoxReadOnly(t *testing.T) {
	for _, mode := range []bool{false, true} {
		for _, multiline := range []bool{false, true} {
			value := ui.NewSignal("Selectable text")
			options := ui.NewSignal(TextBoxOptions{Multiline: multiline, ReadOnly: true})
			var input *TextBoxControl
			tt := textBoxTester(mode, 300, 120, value, nil, options, func(in *TextBoxControl) {
				input = in.Label("Input")
				in.Style(s.Width(240), s.Height(100))
			})
			if err := tt.Click("Input"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Input") {
				t.Fatal("read-only input cannot be focused")
			}
			tt.Type("Changed")
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyBackspace)
			if got := value.Peek(); got != "Selectable text" {
				t.Fatalf("read-only input changed: %q", got)
			}
			input.SetTextSelection(0, 10)
			if start, end := input.TextSelection(); start != 0 || end != 10 {
				t.Fatalf("read-only selection: %d:%d", start, end)
			}
			options.Set(TextBoxOptions{Multiline: multiline})
			tt.Frame()
			if err := tt.Click("Input"); err != nil {
				t.Fatal(err)
			}
			tt.Type("Updated")
			if value.Peek() == "Selectable text" {
				t.Fatal("input did not become editable")
			}
		}
	}
}

func TestTextBoxReadOnlyAppearance(t *testing.T) {
	for _, mode := range []bool{false, true} {
		for _, multiline := range []bool{false, true} {
			var backgrounds, borders [2]color.RGBA
			th := theme.Palette(mode)
			neutral := th.Border.Mix(th.Text, 0.25)
			for i, readOnly := range []bool{false, true} {
				value := ui.NewSignal("")
				tt := ui.NewTester(func() {
					ui.Current().SetTheme(th)
					TextBox(value, TextBoxOptions{Multiline: multiline, ReadOnly: readOnly}).
						Label("Input").Style(s.Width(240), s.Height(100))
				}, 300, 120)
				if err := tt.Click("Input"); err != nil {
					t.Fatal(err)
				}
				img := tt.Image()
				backgrounds[i], borders[i] = img.RGBAAt(120, 50), img.RGBAAt(120, 0)
			}
			if backgrounds[0] == backgrounds[1] || borders[0] == borders[1] {
				t.Fatalf("mode=%v multiline=%v: read-only appearance is not distinct", mode, multiline)
			}
			b := borders[1]
			if b != (color.RGBA{R: neutral.R, G: neutral.G, B: neutral.B, A: neutral.A}) {
				t.Fatalf("read-only focus border is not neutral: %v", b)
			}
		}
	}
}

func TestTextBoxModeSwitch(t *testing.T) {
	value := ui.NewSignal("")
	options := ui.NewSignal(TextBoxOptions{})
	tt := textBoxTester(false, 300, 120, value, nil, options, func(in *TextBoxControl) { in.AutoFocus() })
	tt.Type("one")
	tt.Key(0, ui.KeyEnter)
	if got := value.Peek(); got != "one" {
		t.Fatalf("single-line accepted newline: %q", got)
	}
	options.Set(TextBoxOptions{Multiline: true})
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Type("two")
	if got := value.Peek(); got != "one\ntwo" {
		t.Fatalf("switch to multiline lost content or newline: %q", got)
	}
	options.Set(TextBoxOptions{})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if got := value.Peek(); got != "one\ntwo" {
		t.Fatalf("switch to single-line accepted newline: %q", got)
	}
}

func TestTextBoxMultilineType(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.DarkPalette())
		TextBox(value, TextBoxOptions{Multiline: true}).Label("Notes").AutoFocus()
	}, 300, 120)
	tt.Type("line one")
	tt.Key(0, ui.KeyEnter)
	tt.Type("line two")
	if got := value.Peek(); got != "line one\nline two" {
		t.Errorf("typed %q", got)
	}
}
