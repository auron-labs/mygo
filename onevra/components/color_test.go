package components

import (
	"testing"
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestColorConversion(t *testing.T) {
	for r := 0; r < 256; r += 17 {
		for g := 0; g < 256; g += 17 {
			for b := 0; b < 256; b += 17 {
				c := colorBytes(uint8(r), uint8(g), uint8(b), 123)
				if got := colorToHSV(c).color(c.A); got != c {
					t.Fatalf("round trip %v -> %v", c, got)
				}
			}
		}
	}
	for _, text := range []string{"", "fff", "#GG0000", "1234567", "123456789"} {
		if _, ok := parseColorHex(text, 20); ok {
			t.Fatalf("accepted %q", text)
		}
	}
	c, ok := parseColorHex(" #12aB34 ", 20)
	if !ok || c != colorBytes(18, 171, 52, 20) {
		t.Fatal(c, ok)
	}
	c, ok = parseColorHex("12AB3480", 20)
	if !ok || c.A != 128 {
		t.Fatal(c, ok)
	}
}

func TestColorViewEditing(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := ui.NewSignal(s.RGB(255, 0, 0))
		changes := 0
		disabled := ui.NewSignal(false)
		var state *colorViewState
		tt := ui.NewTester(func() {
			ui.Column().Disabled(disabled).Children(func() {
				v := ColorView(value).OnChange(func() { changes++ })
				state = v.state
				Button("Outside", ButtonOutline)
			})
		}, 400, 600)
		tt.SetDark(dark)
		click := func(label string) {
			t.Helper()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		typeField := func(label, text string) {
			t.Helper()
			click(label)
			tt.Key(selectionModifier(), ui.KeyA)
			tt.Type(text)
		}
		typeField("Hex color", "11223380")
		if value.Peek() != colorBytes(17, 34, 51, 128) {
			t.Fatalf("hex: %v", value.Peek())
		}
		typeField("Red", "200")
		if c := value.Peek(); c.R != 200 || c.A != 128 {
			t.Fatalf("RGB: %v", c)
		}
		typeField("Opacity percent", "25")
		if value.Peek().A != 64 {
			t.Fatalf("alpha: %v", value.Peek())
		}
		before := value.Peek()
		typeField("Hex color", "not hex")
		if value.Peek() != before || state.fields[3].Peek() != colorHex(before) {
			t.Fatal("unsupported hex text was not rejected", state.fields[3].Peek())
		}
		click("Outside")
		if state.fields[3].Peek() != colorHex(value.Peek()) {
			t.Fatal("blur did not restore hex")
		}
		typeField("Green", "999")
		if value.Peek() != before {
			t.Fatal("out of range applied")
		}
		tt.Key(0, ui.KeyEnter)
		if state.fields[1].Peek() != "34" {
			t.Fatal("submit did not reset", state.fields[1].Peek())
		}
		count := changes
		value.Set(s.RGB(0, 0, 255))
		tt.Advance(time.Second)
		if changes != count || state.fields[3].Peek() != "0000FF" {
			t.Fatal("external change", changes, state.fields[3].Peek())
		}
		click("Hue")
		tt.Key(0, ui.KeyHome)
		if value.Peek() != s.RGB(255, 0, 0) {
			t.Fatal("hue keyboard", value.Peek())
		}
		tt.Key(0, ui.KeyEnd)
		beforeHSV := state.hsv.Peek()
		click("Opacity")
		tt.Key(0, ui.KeyHome)
		if state.hsv.Peek() != beforeHSV {
			t.Fatal("opacity changed latent HSV")
		}
		if value.Peek().A != 0 {
			t.Fatal("opacity keyboard", value.Peek())
		}
		value.Set(s.RGB(255, 0, 0))
		tt.Advance(time.Second)
		r, _ := tt.Find("Saturation and brightness")
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		tt.MoveTo(ui.Point{X: r.X + r.W + 50, Y: r.Y + r.H + 50})
		tt.Release(ui.Point{X: r.X + r.W + 50, Y: r.Y + r.H + 50})
		if value.Peek() != s.RGB(0, 0, 0) {
			t.Fatal("captured plane", value.Peek())
		}
		tt.Key(0, ui.KeyUp)
		if c := value.Peek(); c.R == 0 || c.G != 0 || c.B != 0 {
			t.Fatal("black lost saturation", c)
		}
		disabled.Set(true)
		tt.Advance(time.Second)
		before = value.Peek()
		count = changes
		click("Hue")
		tt.Key(0, ui.KeyEnd)
		click("Saturation and brightness")
		tt.Key(0, ui.KeyRight)
		typeField("Hex color", "FFFFFF")
		if value.Peek() != before || changes != count {
			t.Fatal("disabled edited color")
		}
	}
}

func TestColorViewFormats(t *testing.T) {
	value := ui.NewSignal(s.RGB(255, 0, 0))
	changes := 0
	var state *colorViewState
	tt := ui.NewTester(func() {
		v := ColorView(value).OnChange(func() { changes++ })
		state = v.state
	}, 360, 550)
	choose := func(label string) {
		t.Helper()
		if err := tt.Click("Color format"); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem(label); err != nil {
			t.Fatal(err)
		}
	}
	typeField := func(label, text string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Key(selectionModifier(), ui.KeyA)
		tt.Type(text)
	}
	choose("HSBA")
	if state.format.Peek() != colorHSBA || changes != 0 || value.Peek() != s.RGB(255, 0, 0) {
		t.Fatal("format changed color")
	}
	typeField("Hue degrees", "120")
	typeField("Saturation percent", "50%")
	typeField("Brightness percent", "50%")
	if value.Peek() != s.RGB(64, 128, 64) {
		t.Fatal("HSB editing", value.Peek())
	}
	before := value.Peek()
	typeField("Hue degrees", "361")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != before || state.fields[0].Peek() != "120" {
		t.Fatal("invalid hue", state.fields[0].Peek())
	}
	typeField("Brightness percent", "0")
	typeField("Hue degrees", "240")
	if value.Peek() != s.RGB(0, 0, 0) {
		t.Fatal("black hue changed RGB")
	}
	typeField("Brightness percent", "100")
	if value.Peek() != s.RGB(128, 128, 255) {
		t.Fatal("black lost hue or saturation", value.Peek())
	}
	count := changes
	choose("RGBA")
	if state.format.Peek() != colorRGBA || changes != count || state.fields[0].Peek() != "128" {
		t.Fatal("RGBA mode sync")
	}
	choose("HSBA")
	value.Set(s.RGB(0, 255, 255))
	tt.Advance(time.Second)
	if state.fields[0].Peek() != "180" || state.fields[1].Peek() != "100%" || changes != count {
		t.Fatal("HSB external sync", state.fields[0].Peek(), state.fields[1].Peek())
	}
}

func TestColorPlaneCorners(t *testing.T) {
	value := ui.NewSignal(s.RGB(255, 0, 0))
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() { ColorView(value) })
	}, 360, 600)
	r, ok := tt.Find("Saturation and brightness")
	if !ok {
		t.Fatal("plane missing")
	}
	for _, corner := range []struct {
		x, y float32
		want s.Color
	}{
		{r.X, r.Y, s.RGB(255, 255, 255)},
		{r.X + r.W, r.Y, s.RGB(255, 0, 0)},
		{r.X + r.W, r.Y + r.H, s.RGB(0, 0, 0)},
		{r.X, r.Y + r.H, s.RGB(0, 0, 0)},
	} {
		tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
		tt.MoveTo(ui.Point{X: corner.x, Y: corner.y})
		tt.Release(ui.Point{X: corner.x, Y: corner.y})
		if value.Peek() != corner.want {
			t.Fatalf("corner (%v,%v): %v", corner.x, corner.y, value.Peek())
		}
	}
	// The last marker is centered on the bottom-left vertex, not inset.
	// Its outer dark rim must render to the left of the plane.
	tt.Advance(time.Second)
	img := tt.Image()
	visible := false
	for x := int(r.X) - 9; x < int(r.X)-2; x++ {
		for y := int(r.Y+r.H) - 3; y < int(r.Y+r.H)+3; y++ {
			if img.RGBAAt(x, y).A > 0 {
				visible = true
			}
		}
	}
	if !visible {
		t.Fatal("corner ring was clipped or inset")
	}
}

func TestColorChannelEndpoints(t *testing.T) {
	value := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			colorChannel(value, 1, "Channel", func(p *ui.Painter, r ui.Rect) { p.Fill(r, s.RGB(100, 100, 100), 0) })
		})
	}, 300, 100)
	r, ok := tt.Find("Channel")
	if !ok {
		t.Fatal("channel missing")
	}
	// The hit bounds now include the overhang; the visible track stays aligned
	// with its parent, inset inside the generous hit bounds.
	for _, end := range []float64{0, 1} {
		value.Set(end)
		tt.Advance(time.Second)
		x := r.X + 8
		if end == 1 {
			x = r.X + r.W - 8
		}
		pixel := tt.Image().RGBAAt(int(x), int(r.Y+r.H/2))
		if pixel.A == 0 {
			t.Fatalf("thumb does not overhang end %v: %v", end, pixel)
		}
		// Start on the outer half, not the track, then drag towards the middle.
		tt.Press(ui.Point{X: x, Y: r.Y + r.H/2}, 0)
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if v := value.Peek(); v < .49 || v > .51 {
			t.Fatalf("outer half did not capture at end %v: %v", end, v)
		}
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X - 30, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X - 30, Y: r.Y + r.H/2})
	if value.Peek() != 0 {
		t.Fatal("captured left endpoint", value.Peek())
	}
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W + 30, Y: r.Y + r.H/2})
	tt.Release(ui.Point{X: r.X + r.W + 30, Y: r.Y + r.H/2})
	if value.Peek() != 1 {
		t.Fatal("captured right endpoint", value.Peek())
	}
}

func TestColorPicker(t *testing.T) {
	value := ui.NewSignal(s.RGB(100, 50, 200))
	changes := 0
	disabled := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(disabled).Children(func() {
			p := ColorPicker(value).OnChange(func() { changes++ })
			p.Label("Tint").Style(s.Width(80), s.Height(40), s.BorderWidth(3), s.BorderColor(s.RGB(0, 0, 0)), s.Radius(15))
		})
	}, 400, 600)
	if _, ok := tt.Find("Hue"); ok {
		t.Fatal("initially open")
	}
	if err := tt.Click("Tint"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Hue"); !ok {
		t.Fatal("not open")
	}
	if changes != 0 {
		t.Fatal("opening reported change")
	}
	if err := tt.Click("Opacity"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyHome)
	if value.Peek().A != 0 || changes == 0 {
		t.Fatal("popup change not propagated")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Find("Hue"); ok {
		t.Fatal("escape did not dismiss")
	}
	tt.Key(0, ui.KeySpace)
	if _, ok := tt.Find("Hue"); !ok {
		t.Fatal("keyboard did not reopen")
	}
	disabled.Set(true)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Hue"); ok {
		t.Fatal("disabling did not close")
	}
}
