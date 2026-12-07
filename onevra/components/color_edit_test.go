package components

import (
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestColorHSLConversion(t *testing.T) {
	for r := 0; r < 256; r += 17 {
		for g := 0; g < 256; g += 17 {
			for b := 0; b < 256; b += 17 {
				c := colorBytes(uint8(r), uint8(g), uint8(b), 128)
				if got := colorToHSV(c).hsl().hsv().color(c.A); got != c {
					t.Fatalf("HSL round trip %v -> %v", c, got)
				}
			}
		}
	}
}

func TestColorHSLFields(t *testing.T) {
	value := ui.NewSignal(s.RGB(255, 0, 0))
	changes := 0
	var state *colorViewState
	tt := ui.NewTester(func() {
		v := ColorView(value).OnChange(func() { changes++ })
		state = v.state
	}, 360, 550)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	choose := func(mode string) {
		t.Helper()
		click("Color format")
		if err := tt.ChooseMenuItem(mode); err != nil {
			t.Fatal(err)
		}
	}
	typeField := func(label, text string) {
		t.Helper()
		click(label)
		tt.Key(selectionModifier(), ui.KeyA)
		tt.Type(text)
	}
	choose("HSLA")
	if changes != 0 || state.format.Peek() != colorHSLA || state.fields[2].Peek() != "50%" {
		t.Fatal("HSL mode", state.fields[2].Peek())
	}
	typeField("Hue degrees", "120")
	typeField("Saturation percent", "50%")
	typeField("Lightness percent", "50%")
	if value.Peek() != s.RGB(64, 191, 64) {
		t.Fatal("HSL editing", value.Peek())
	}
	for _, end := range []string{"0", "100"} {
		typeField("Lightness percent", end)
		typeField("Hue degrees", "240")
		typeField("Saturation percent", "75%")
		typeField("Opacity percent", "50%")
		typeField("Lightness percent", "50%")
		if value.Peek() != colorBytes(32, 32, 223, 128) {
			t.Fatal("HSL endpoint lost channels", value.Peek())
		}
	}
	count := changes
	choose("RGBA")
	choose("HSBA")
	choose("HSLA")
	if changes != count || state.fields[0].Peek() != "240" || state.fields[1].Peek() != "75%" || state.fields[2].Peek() != "50%" {
		t.Fatal("format change rounded channels", state.fields)
	}
	value.Set(s.RGB(0, 255, 255))
	tt.Advance(time.Second)
	if state.fields[0].Peek() != "180" || state.fields[1].Peek() != "100%" || state.fields[2].Peek() != "50%" {
		t.Fatal("external HSL sync", state.fields)
	}
}

func TestColorCopyMenu(t *testing.T) {
	value := ui.NewSignal(colorBytes(255, 0, 0, 128))
	disabled := ui.NewSignal(false)
	changes := 0
	var state *colorViewState
	tt := ui.NewTester(func() {
		ui.Column().Disabled(disabled).Children(func() {
			v := ColorView(value).OnChange(func() { changes++ })
			state = v.state
		})
	}, 360, 550)
	wants := map[string]string{
		"RGBA": "rgba(255, 0, 0, 0.502)",
		"HSBA": "hsba(0, 100%, 100%, 0.502)",
		"HSLA": "hsla(0, 100%, 50%, 0.502)",
		"HEX":  "#FF000080",
	}
	for _, format := range []string{"RGBA", "HSBA", "HSLA", "HEX"} {
		if err := tt.Click("Copy color"); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(tt.Menu(), []string{"RGBA", "HSBA", "HSLA", "HEX"}) {
			t.Fatal(tt.Menu())
		}
		if err := tt.ChooseMenuItem(format); err != nil {
			t.Fatal(err)
		}
		if got := tt.Clipboard(); got != wants[format] {
			t.Fatalf("copy %s: %q", format, got)
		}
		if changes != 0 || state.format.Peek() != colorRGBA || value.Peek() != colorBytes(255, 0, 0, 128) {
			t.Fatal("copy mutated editor")
		}
	}
	value.Set(s.RGB(255, 0, 0))
	tt.Advance(time.Second)
	if err := tt.Click("Copy color"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("HEX"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "#FF0000" {
		t.Fatal("opaque HEX", got)
	}
	// The icon stays at the right edge of the view, independently of label width.
	icon, _ := tt.Find("Copy color")
	hex, _ := tt.Find("Hex color")
	alpha, _ := tt.Find("Opacity percent")
	if icon.X <= hex.X || math.Abs(float64(icon.X+icon.W-(alpha.X+alpha.W))) > .01 {
		t.Fatal("copy alignment", icon, hex, alpha)
	}
	disabled.Set(true)
	tt.Advance(time.Second)
	if err := tt.Click("Copy color"); err != nil {
		t.Fatal(err)
	}
	if len(tt.Menu()) != 0 {
		t.Fatal("disabled copy menu opened")
	}
}

func TestColorFieldFiltering(t *testing.T) {
	value := ui.NewSignal(s.RGB(12, 34, 56))
	var state *colorViewState
	tt := ui.NewTester(func() { state = ColorView(value).state }, 360, 550)
	replace := func(label, text string, clipboard bool) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Key(selectionModifier(), ui.KeyA)
		if clipboard {
			tt.SetClipboard(text)
			tt.Key(selectionModifier(), ui.KeyV)
		} else {
			tt.Type(text)
		}
		tt.Frame()
	}
	for _, text := range []string{"hello", "1e2", "-2", "12.5", "999", "1%", "１２", "1 2", "NaN", "+2"} {
		before := value.Peek()
		replace("Red", text, false)
		if value.Peek() != before || state.fields[0].Peek() != "12" {
			t.Fatalf("accepted RGB %q: %v %v", text, value.Peek(), state.fields[0].Peek())
		}
	}
	replace("Red", "200", true)
	if value.Peek().R != 200 {
		t.Fatal("valid RGB paste", value.Peek())
	}
	replace("Red", "201oops", true)
	if value.Peek().R != 200 || state.fields[0].Peek() != "200" {
		t.Fatal("invalid paste accepted")
	}
	replace("Hex color", "#AABBCC80", true)
	if value.Peek() != colorBytes(170, 187, 204, 128) {
		t.Fatal("valid hex paste", value.Peek())
	}
	for _, text := range []string{"#GG0000", "123456789", "##112233", "rgb(1,2,3)"} {
		before, draft := value.Peek(), state.fields[3].Peek()
		replace("Hex color", text, true)
		if value.Peek() != before || state.fields[3].Peek() != draft {
			t.Fatal("invalid HEX paste", text, state.fields[3].Peek())
		}
	}
	replace("Hex color", "AB", false)
	if state.fields[3].Peek() != "AB" {
		t.Fatal("partial hex rejected")
	}
	tt.Key(0, ui.KeyEnter)
	if state.fields[3].Peek() != "AABBCC" {
		t.Fatal("partial hex not restored")
	}
	if err := tt.Click("Color format"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("HSLA"); err != nil {
		t.Fatal(err)
	}
	replace("Lightness percent", "12.5%", true)
	if state.fields[2].Peek() != "12.5%" {
		t.Fatal("decimal percent rejected", state.fields[2].Peek())
	}
	for _, text := range []string{"101%", "1.2.3", "-1", "50%%", "Inf"} {
		before := value.Peek()
		replace("Lightness percent", text, false)
		if value.Peek() != before || state.fields[2].Peek() != "12.5%" {
			t.Fatal("invalid HSL accepted", text, state.fields[2].Peek())
		}
	}
}

func TestColorHexIsPlainText(t *testing.T) {
	value := ui.NewSignal(colorBytes(12, 34, 56, 128))
	tt := ui.NewTester(func() { ColorView(value) }, 360, 550)
	for _, label := range []string{"Adjust Hex color", "Hex color Increase", "Hex color Decrease", "Red Increase", "Opacity percent Increase"} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("unexpected numeric control: %s", label)
		}
	}
	before := value.Peek()
	if err := tt.Click("Hex color"); err != nil {
		t.Fatal(err)
	}
	for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		tt.Key(0, key)
	}
	r, _ := tt.Find("Hex color")
	x, y := r.X+8, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x + 30, Y: y})
	tt.Release(ui.Point{X: x + 30, Y: y})
	if value.Peek() != before {
		t.Fatal("hex navigation or prefix dragging adjusted color")
	}
	tt.Key(selectionModifier(), ui.KeyA)
	tt.Type("#AABBCC80")
	if value.Peek() != colorBytes(170, 187, 204, 128) {
		t.Fatal("hex text editing", value.Peek())
	}
}

func TestColorFieldScrub(t *testing.T) {
	value := ui.NewSignal(colorBytes(100, 50, 150, 128))
	disabled := ui.NewSignal(false)
	changes := 0
	unit := float32(1)
	var state *colorViewState
	tt := ui.NewTester(func() {
		unit = ui.Current().Theme().Space(.25)
		ui.Column().Disabled(disabled).Children(func() {
			v := ColorView(value).OnChange(func() { changes++ })
			state = v.state
		})
	}, 360, 550)
	drag := func(label string, delta float32) {
		t.Helper()
		r, ok := tt.Find("Adjust " + label)
		if !ok {
			t.Fatal(label)
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.MoveTo(ui.Point{X: x + delta*unit, Y: y})
		tt.Release(ui.Point{X: x + delta*unit, Y: y})
	}
	drag("Red", 20)
	if c := value.Peek(); c.R != 120 || c.G != 50 || c.B != 150 || c.A != 128 || changes == 0 {
		t.Fatal("RGB scrub", c, changes)
	}
	drag("Red", 1000)
	if value.Peek().R != 255 {
		t.Fatal("scrub upper clamp", value.Peek())
	}
	drag("Red", -1000)
	if value.Peek().R != 0 {
		t.Fatal("scrub lower clamp", value.Peek())
	}
	tt.Key(0, ui.KeyRight)
	if value.Peek().R != 1 {
		t.Fatal("prefix keyboard", value.Peek())
	}
	before := value.Peek()
	if err := tt.Click("Red"); err != nil {
		t.Fatal(err)
	}
	r, _ := tt.Find("Red")
	tt.Press(ui.Point{X: r.X + r.W - 12, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if value.Peek() != before {
		t.Fatal("text selection scrubbed color")
	}
	drag("Opacity percent", 10)
	if value.Peek().A != 154 {
		t.Fatal("alpha scrub", value.Peek())
	}
	if err := tt.Click("Color format"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("HSLA"); err != nil {
		t.Fatal(err)
	}
	old := state.hsl.Peek()
	drag("Hue degrees", 10)
	if got := state.hsl.Peek(); got.h != float64(int((old.h+10)*10+.5))/10 {
		t.Fatal("HSL hue scrub", old, got)
	}
	drag("Lightness percent", 1000)
	if state.hsl.Peek().l != 1 {
		t.Fatal("HSL upper clamp")
	}
	drag("Lightness percent", -50)
	if state.hsl.Peek().l != .5 {
		t.Fatal("HSL scrub from endpoint")
	}
	disabled.Set(true)
	tt.Advance(time.Second)
	before = value.Peek()
	drag("Hue degrees", 20)
	tt.Key(0, ui.KeyEnd)
	if value.Peek() != before {
		t.Fatal("disabled scrub changed color")
	}
}
