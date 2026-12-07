package components

import (
	"strings"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestTooltipKeyboard(t *testing.T) {
	for _, dark := range []bool{false, true} {
		text := ui.NewSignal("Saves the document")
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			ui.Column().Style(s.Padding(60), s.Gap(20)).Children(func() {
				Tooltip(Button("Save", ButtonSecondary), text)
				Tooltip(Button("Open", ButtonSecondary), "Opens a document")
			})
		}, 400, 300)
		if tt.HasText(text.Peek()) {
			t.Fatal("tooltip initially visible")
		}
		tt.Key(0, ui.KeyTab)
		if !tt.HasText(text.Peek()) {
			t.Fatal("keyboard focus did not show tooltip")
		}
		tt.Key(0, ui.KeyEscape)
		if tt.HasText(text.Peek()) {
			t.Fatal("Escape did not dismiss tooltip")
		}
		tt.Key(0, ui.KeyTab)
		if tt.HasText(text.Peek()) || !tt.HasText("Opens a document") {
			t.Fatal("focus did not transfer tooltip")
		}
		tt.Key(ui.Shift, ui.KeyTab)
		if !tt.HasText(text.Peek()) {
			t.Fatal("returning focus did not restore tooltip")
		}
		shown := text.Peek()
		text.Set("")
		tt.Frame()
		if tt.HasText(shown) {
			t.Fatal("empty tooltip remained visible")
		}
	}
}

func TestTooltipDisabledAnchor(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(60)).Children(func() {
			Tooltip(Button("Save", ButtonSecondary).Disabled(true), "Saves the document")
		})
	}, 400, 300)
	tt.Key(0, ui.KeyTab)
	if tt.HasText("Saves the document") {
		t.Fatal("disabled anchor showed tooltip on keyboard focus")
	}
}

func TestTooltipHover(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(60)).Children(func() {
			Tooltip(Button("Save", ButtonSecondary), "Save changes")
		})
	}, 300, 200)
	r, _ := tt.Find("Save")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if tt.HasText("Save changes") {
		t.Fatal("hover tooltip appeared without delay")
	}
	tt.Advance(650 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Save changes") {
		t.Fatal("hover tooltip did not appear")
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Save changes") {
		t.Fatal("click did not dismiss tooltip")
	}
	tt.MoveTo(ui.Point{X: 290, Y: 190})
	tt.Frame()
	if tt.HasText("Save changes") {
		t.Fatal("tooltip remained after leaving anchor")
	}
}

func TestTooltipPlacement(t *testing.T) {
	for _, top := range []float32{2, 180} {
		text := strings.Repeat("Helpful text ", 8)
		tt := ui.NewTester(func() {
			anchor := Button("Anchor", ButtonSecondary).Style(s.Position(s.Absolute), s.Left(40), s.Top(top))
			Tooltip(anchor, text)
		}, 360, 260)
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		anchor, _ := tt.Find("Anchor")
		tip, _ := tt.Find(text)
		if tip.W <= 0 || tip.X < 0 || tip.X+tip.W > 360 || tip.Y < 0 || tip.Y+tip.H > 260 {
			t.Fatalf("tooltip outside viewport: %+v", tip)
		}
		if top == 2 && tip.Y < anchor.Y+anchor.H || top == 180 && tip.Y+tip.H > anchor.Y {
			t.Fatalf("tooltip did not flip around anchor: tip=%+v anchor=%+v", tip, anchor)
		}
	}
}

func TestTooltipAbsentAnchor(t *testing.T) {
	ui.NewTester(func() {
		Tooltip(ui.Element{}, "Hint")
	}, 200, 100)
}
