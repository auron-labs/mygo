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
			for y := range 120 {
				for x := range 300 {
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
				for y := range 120 {
					for x := range 300 {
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

func TestTextBoxClearable(t *testing.T) {
	for _, multiline := range []bool{false, true} {
		for _, buffered := range []bool{false, true} {
			value := ui.NewSignal("")
			var buffer *ui.TextBuffer
			if buffered {
				buffer = ui.NewTextBuffer("")
			}
			text := func() string {
				if buffered {
					return buffer.String()
				}
				return value.Peek()
			}
			changes := 0
			options := ui.NewSignal(TextBoxOptions{Multiline: multiline, Clearable: true})
			tt := textBoxTester(false, 300, 120, value, buffer, options, func(in *TextBoxControl) {
				in.Label("Query").OnChange(func() { changes++ }).Trailing(func() { ui.Text("hint") }).Style(s.Width(240))
			})
			if tt.HasText("Clear") || !tt.HasText("hint") {
				t.Fatal("empty field must show the trailing content, not the clear button")
			}
			tt.ClickAt(ui.Point{X: 20, Y: 15})
			tt.Type("abc")
			if !tt.HasText("Clear") || tt.HasText("hint") {
				t.Fatal("clear button must replace the trailing content while there is text")
			}
			changes = 0
			tt.SetFocused(true)
			if err := tt.Click("Clear"); err != nil {
				t.Fatal(err)
			}
			if text() != "" || changes != 1 {
				t.Fatalf("clear left %q after %d changes", text(), changes)
			}
			if !tt.Focused("Query") {
				t.Fatal("clearing lost the focus")
			}
			if tt.HasText("Clear") || !tt.HasText("hint") {
				t.Fatal("trailing content must return once empty")
			}
			tt.Type("xy")
			if text() != "xy" {
				t.Fatalf("typing after clear: %q", text())
			}
			changes = 0
			tt.Key(0, ui.KeyEscape)
			if text() != "" || changes != 1 {
				t.Fatalf("escape left %q after %d changes", text(), changes)
			}
			if got := tt.Untracked(); len(got) != 0 {
				t.Fatalf("untracked reads: %v", got)
			}
		}
	}
}

func TestTextBoxClearableEscapeWhenEmptyGoesOn(t *testing.T) {
	value := ui.NewSignal("")
	escaped := false
	tt := ui.NewTester(func() {
		ui.Box().Children(func() {
			TextBox(value, TextBoxOptions{Clearable: true}).Label("Query").Style(s.Width(240))
		}).OnKey(func(k ui.KeyEvent) bool { escaped = k.Key == ui.KeyEscape; return escaped })
	}, 300, 60)
	tt.ClickAt(ui.Point{X: 20, Y: 15})
	tt.Key(0, ui.KeyEscape)
	if !escaped {
		t.Fatal("escape in an empty field must reach what holds it")
	}
	escaped = false
	tt.Type("a")
	tt.Key(0, ui.KeyEscape)
	if escaped || value.Peek() != "" {
		t.Fatalf("escape in a filled field must only clear it: escaped=%v value=%q", escaped, value.Peek())
	}
}

func TestTextBoxPassword(t *testing.T) {
	for _, form := range []string{"function", "signal"} {
		t.Run(form, func(t *testing.T) {
			value := ui.NewSignal("secret")
			reveal := ui.NewSignal(false)
			hidden := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Current().SetTheme(theme.LightPalette())
				box := TextBox(value, TextBoxOptions{}).Label("Password")
				if form == "function" {
					box.Password(func() bool { return !reveal.Get() })
				} else {
					box.Password(hidden)
				}
			}, 300, 100)
			field := func() ui.AccessInfo {
				info, ok := tt.AccessNamed("Password")
				if !ok {
					t.Fatal("password field is missing from the access tree")
				}
				return info
			}
			toggle := func() {
				if form == "function" {
					reveal.Set(!reveal.Get())
				} else {
					hidden.Set(!hidden.Get())
				}
				tt.Frame()
			}
			if info := field(); !info.Password || info.Value != "" || value.Peek() != "secret" {
				t.Fatalf("masked field reads %+v, value %q", info, value.Peek())
			}
			toggle()
			if info := field(); info.Password || info.Value != "secret" || value.Peek() != "secret" {
				t.Fatalf("revealed field reads %+v, value %q", info, value.Peek())
			}
			toggle()
			if info := field(); !info.Password || info.Value != "" || value.Peek() != "secret" {
				t.Fatalf("masked again field reads %+v, value %q", info, value.Peek())
			}
		})
	}
}

func TestTextBoxPasswordConstantAndMultiline(t *testing.T) {
	value := ui.NewSignal("secret")
	tt := ui.NewTester(func() {
		TextBox(value, TextBoxOptions{}).Label("Password").Password(true)
		TextBox(value, TextBoxOptions{Multiline: true}).Label("Notes").Password(true)
	}, 300, 200)
	if info, ok := tt.AccessNamed("Password"); !ok || !info.Password || info.Value != "" {
		t.Fatalf("constant true password field reads %+v", info)
	}
	if info, ok := tt.AccessNamed("Notes"); !ok || info.Password || info.Value != "secret" {
		t.Fatalf("multiline field reads %+v", info)
	}
}

func TestTextBoxClearableNotWhenReadOnly(t *testing.T) {
	value := ui.NewSignal("kept")
	tt := ui.NewTester(func() {
		TextBox(value, TextBoxOptions{Clearable: true, ReadOnly: true}).Label("Query").Style(s.Width(240))
	}, 300, 60)
	if tt.HasText("Clear") {
		t.Fatal("a read-only field shows no clear button")
	}
}
