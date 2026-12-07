package components

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestTextMatchesPrimitive(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []float32{140, 480} {
			t.Run(fmt.Sprintf("%v/%v", dark, width), func(t *testing.T) {
				build := func(text func(string) ui.Element) *ui.Tester {
					return ui.NewTester(func() {
						c := ui.Current()
						c.SetTheme(theme.Palette(dark))
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.TextColor(s.Palette.TextMuted), s.FontSize(c.Theme().Rem(1.2))).Children(func() {
							text("Hello, world. 你好，世界。こんにちは 🌍").Label("wrapped")
							text("A long single-line label with inherited styles").Style(s.SingleLine(true)).Label("single")
							text("Heading").Style(s.FontWeight(s.Bold), s.FontSize(c.Theme().Rem(1.5)), s.TextColor(s.Palette.Text))
							text("")
							ui.RichText(func() {
								text("Inline ")
								text("bold").Style(s.FontWeight(s.Bold))
							})
						})
					}, width, 400)
				}
				got, want := build(func(value string) ui.Element { return Text(value).Element }), build(ui.Text)
				if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
					t.Fatal("Text changed primitive rendering or style inheritance")
				}
				for _, label := range []string{"wrapped", "single"} {
					g, gok := got.Find(label)
					w, wok := want.Find(label)
					if !gok || !wok || g != w {
						t.Fatalf("%s: bounds %v, want %v", label, g, w)
					}
				}
				if !got.HasText("Inline bold") {
					t.Fatal("Text does not compose in RichText")
				}
			})
		}
	}
}

func TestEditableTextAppearance(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, size := range []float32{14, 24} {
			t.Run(fmt.Sprintf("%v/%v", dark, size), func(t *testing.T) {
				build := func(editable bool) *ui.Tester {
					return ui.NewTester(func() {
						c := ui.Current()
						c.SetTheme(theme.Palette(dark))
						ui.Column().Style(s.Padding(12), s.Align(s.Start)).Children(func() {
							o := TextOptions{}
							if editable {
								o.Editable = ui.NewSignal("Hello 世界")
							}
							Text("Hello 世界", o).Label("text").Style(s.FontSize(size), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						})
					}, 300, 100)
				}
				plain, editable := build(false), build(true)
				if !bytes.Equal(plain.Image().Pix, editable.Image().Pix) {
					t.Fatal("editable text changes resting appearance")
				}
				p, _ := plain.Find("text")
				e, _ := editable.Find("text")
				if p != e {
					t.Fatalf("bounds changed: %v vs %v", p, e)
				}
				editable.Key(0, ui.KeyTab)
				editable.Key(0, ui.KeyRight) // Collapse MyGo's select-all-on-Tab selection.
				img, want := editable.Image(), plain.Image()
				changes := 0
				for y := 0; y < img.Bounds().Dy(); y++ {
					for x := 0; x < img.Bounds().Dx(); x++ {
						i := img.PixOffset(x, y)
						if !bytes.Equal(img.Pix[i:i+4], want.Pix[i:i+4]) {
							changes++
							if float32(x) < p.X+p.W-1 || float32(x) > p.X+p.W+1 {
								t.Fatalf("focus changed pixels outside caret: %d,%d", x, y)
							}
						}
					}
				}
				if changes == 0 {
					t.Fatal("focused text has no caret")
				}
			})
		}
	}
}

func TestTextEditing(t *testing.T) {
	var value *ui.Signal[string]
	changed, submitted := false, false
	tt := ui.NewTester(func() {
		value = ui.NewSignal("Hello")
		Text("", TextOptions{Editable: value}).Label("Name").
			OnChange(func() { changed = true }).
			OnSubmit(func() { submitted = true })
	}, 300, 100)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Type(" 世界")
	if got := value.Peek(); got != "Hello 世界" || !changed {
		t.Fatalf("edit: %q, changed=%v", got, changed)
	}
	tt.Key(0, ui.KeyEnter)
	if !submitted {
		t.Fatal("Enter did not submit")
	}
}

func TestTextDisplayIsNotEditable(t *testing.T) {
	tt := ui.NewTester(func() { Text("Hello").Label("Name").OnChange(func() { t.Error("display text changed") }) }, 300, 100)
	tt.Key(0, ui.KeyTab)
	tt.Type("ignored")
	if !tt.HasText("Hello") || tt.HasText("ignored") {
		t.Fatalf("display text edited: %q", tt.Texts())
	}
}

func TestTextEmptyAndDisabled(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		var value *ui.Signal[string]
		tt := ui.NewTester(func() {
			value = ui.NewSignal("")
			ui.Column().Disabled(disabled).Children(func() {
				Text("", TextOptions{Editable: value}).Label("Empty").AutoFocus()
			})
		}, 300, 100)
		tt.Type("你好")
		want := "你好"
		if disabled {
			want = ""
		}
		if got := value.Peek(); got != want {
			t.Fatalf("disabled=%v: got %q, want %q", disabled, got, want)
		}
	}
}
