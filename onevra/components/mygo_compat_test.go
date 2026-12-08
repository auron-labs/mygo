package components

import (
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestGrowingControlsKeepContentHeight(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := ui.NewSignal("Name")
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Row().Children(func() {
					ui.Column().Style(s.Grow(1)).Children(func() {
						Button("Save", ButtonSecondary).Style(s.Grow(1))
						TextBox(value, TextBoxOptions{}).Label("Name").Style(s.Grow(1))
					})
				})
				Text("After")
			})
		}, 400, 300)
		button, buttonOK := tt.Find("Save")
		input, inputOK := tt.Find("Name")
		after, afterOK := tt.Find("After")
		if !buttonOK || !inputOK || !afterOK {
			t.Fatal("missing controls")
		}
		if button.H <= 0 || input.H <= 0 || input.Y < button.Y+button.H || after.Y < input.Y+input.H {
			t.Fatalf("growing controls lost their content height: button=%+v input=%+v after=%+v", button, input, after)
		}
	}
}

func TestListHorizontalScrollWithHeader(t *testing.T) {
	for _, dark := range []bool{false, true} {
		state := ListState{}
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				header := ui.Row().Style(s.Height(24), s.NoShrink(true), s.Overflow(s.Clip)).Children(func() {
					Text("Header").Style(s.Width(500), s.NoShrink(true))
					Text("Size").Style(s.Width(100), s.NoShrink(true))
				})
				List(&state, 50, func(i int) {
					ui.Row().Style(s.Height(24)).Children(func() {
						Text("Row").Style(s.Width(500), s.NoShrink(true))
						ui.Textf("%d KB", i).Style(s.Width(100), s.NoShrink(true))
					})
				}).Style(s.Grow(1))
				state.list.RowWidth(600).ScrollWith(header)
			})
		}, 300, 200)
		header, headerOK := tt.Find("Size")
		cell, cellOK := tt.Find("0 KB")
		if !headerOK || !cellOK || header.X != 500 || cell.X != 500 {
			t.Fatalf("wide rows not preserved: header=%+v cell=%+v", header, cell)
		}
		tt.Scroll(ui.Point{X: 150, Y: 100}, 300, 0)
		header, headerOK = tt.Find("Size")
		cell, cellOK = tt.Find("0 KB")
		if !headerOK || !cellOK || header.X != 200 || cell.X != 200 {
			t.Fatalf("header and rows did not scroll together: header=%+v cell=%+v", header, cell)
		}
		tt.Scroll(ui.Point{X: 150, Y: 100}, 0, 120)
		after, ok := tt.Find("Size")
		if !ok || after.X != header.X || after.Y != header.Y {
			t.Fatalf("vertical scrolling moved the header: before=%+v after=%+v", header, after)
		}
	}
}
