package components

import (
	"bytes"
	"fmt"
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestGridViewSelectionAndVirtualization(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, disabled := range []bool{false, true} {
			selected, built, changes, submitted := ui.NewSignal(0), 0, 0, -1
			state := GridState{Selected: selected, OnChange: func() { changes++ }, OnSubmit: func(i int) { submitted = i }}
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				original := c.Theme()
				c.Root().Style(s.Background(s.Transparent))
				ui.Column().Disabled(disabled).Children(func() {
					GridView(&state, 10000, 80, 50, func(i int) {
						built++
						ui.Textf("Item %d", i).Style(s.Padding(8))
						if c.Theme() != original {
							t.Error("cell theme changed")
						}
					}).Style(s.Width(300), s.Height(180))
				})
				if c.Theme() != original {
					t.Error("grid theme changed")
				}
			}, 340, 220)
			// Selected applies upstream foreground defaults; Onevra must restore
			// the normal text color over its neutral selection background.
			palette := theme.LightPalette()
			if dark {
				palette = theme.DarkPalette()
			}
			selectedRect, _ := tt.Find("Item 0")
			textPixels := 0
			img := tt.Image()
			for y := int(selectedRect.Y); y < int(selectedRect.Y+selectedRect.H); y++ {
				for x := int(selectedRect.X); x < int(selectedRect.X+selectedRect.W); x++ {
					p := img.RGBAAt(x, y)
					if p.R == palette.Text.R && p.G == palette.Text.G && p.B == palette.Text.B {
						textPixels++
					}
				}
			}
			if !disabled && textPixels == 0 {
				t.Fatal("selected text lost its theme foreground")
			}
			if built > 500 {
				t.Fatalf("not virtualized: %d cells", built)
			}
			if tt.Image().RGBAAt(330, 210).A != 0 {
				t.Fatal("root background changed")
			}
			r, ok := tt.Find("Item 1")
			if !ok {
				t.Fatal("missing cell")
			}
			tt.MoveTo(ui.Point{X: 290, Y: 170})
			before := bytes.Clone(tt.Image().Pix)
			tt.MoveTo(ui.Point{X: r.X + 4, Y: r.Y + 4})
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("hover changed appearance")
			}
			if err := tt.Click("Item 1"); err != nil {
				t.Fatal(err)
			}
			if disabled {
				tt.Key(0, ui.KeyRight)
				if selected.Peek() != 0 || changes != 0 {
					t.Fatal("disabled grid accepted input")
				}
				continue
			}
			if selected.Peek() != 1 || changes != 1 {
				t.Fatalf("click: selected=%d changes=%d", selected.Peek(), changes)
			}
			tt.Key(0, ui.KeyDown)
			if selected.Peek() != 4 {
				t.Fatalf("Down selected %d, want 4", selected.Peek())
			}
			tt.Key(0, ui.KeyUp)
			tt.Key(0, ui.KeyRight)
			if selected.Peek() != 2 {
				t.Fatalf("Right selected %d", selected.Peek())
			}
			tt.Key(0, ui.KeyEnter)
			if submitted != 2 {
				t.Fatal("Enter did not submit")
			}
			tt.Key(0, ui.KeyEnd)
			if selected.Peek() != 9999 || !tt.HasText("Item 9999") {
				t.Fatal("End did not reveal final cell")
			}
			if built > 2000 {
				t.Fatalf("scroll built too many cells: %d", built)
			}
			tt.Key(0, ui.KeyHome)
			if selected.Peek() != 0 || !tt.HasText("Item 0") {
				t.Fatal("Home did not reveal first cell")
			}
		}
	}
}

func TestGridViewKeysSelectionAndResize(t *testing.T) {
	selected := ui.NewSignal(-1)
	selection := ui.NewSet[any]()
	names := ui.NewSignalFunc([]string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel", "India"}, nil)
	state := GridState{Selected: selected, Selection: selection, Key: func(i int) any { return names.Peek()[i] }, Label: func(i int) string { return names.Peek()[i] }}
	width := ui.NewSignal(float32(300))
	tt := ui.NewTester(func() {
		GridView(&state, func() int { return len(names.Get()) }, 80, 40, func(i int) { Text(names.Peek()[i]).Style(s.Padding(8)) }).Style(s.Width(width.Get), s.Height(200))
	}, 340, 240)
	if err := tt.Click("Bravo"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyDown)
	if selected.Peek() != 4 || selection.Len() != 4 {
		t.Fatalf("range: cursor=%d length=%d", selected.Peek(), selection.Len())
	}
	tt.Key(selectionModifier(), ui.KeyA)
	if selection.Len() != len(names.Peek()) {
		t.Fatal("select all failed")
	}
	tt.Key(0, ui.KeyG)
	if selected.Peek() != 6 || selection.Len() != 1 || !selection.Has("Golf") {
		t.Fatal("typeahead failed")
	}
	swapped := slices.Clone(names.Peek())
	swapped[5], swapped[6] = swapped[6], swapped[5]
	names.Set(swapped)
	tt.Frame()
	if selected.Peek() != 5 {
		t.Fatalf("keyed cursor lost: %d", selected.Peek())
	}
	width.Set(200)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if selected.Peek() != 3 {
		t.Fatalf("resize navigation selected %d, want 3", selected.Peek())
	}
	width.Set(90)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if selected.Peek() != 2 {
		t.Fatalf("single column navigation selected %d", selected.Peek())
	}
}

func TestGridViewContentSizeAndEmpty(t *testing.T) {
	for _, state := range []*GridState{nil, {}} {
		tt := ui.NewTester(func() {
			GridView(state, 4, 80, 50, func(i int) { ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label(fmt.Sprintf("cell-%d", i)) }).Style(s.Width(300), s.Height(160))
		}, 320, 180)
		a, ok := tt.Find("cell-0")
		if !ok || a.H != 50 || a.W < 80 {
			t.Fatalf("content area: %+v", a)
		}
		b, _ := tt.Find("cell-1")
		d, _ := tt.Find("cell-3")
		if a.Y != b.Y || d.Y <= a.Y {
			t.Fatal("not a responsive grid")
		}
	}
	selected := ui.NewSignal(5)
	state := GridState{Selected: selected}
	tt := ui.NewTester(func() { GridView(&state, -1, 0, 0, nil).Style(s.Width(100), s.Height(100)) }, 120, 120)
	if selected.Peek() != -1 {
		t.Fatal("empty grid retained invalid selection")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != -1 {
		t.Fatal("empty grid accepted selection")
	}
}

func TestGridViewRotatedKeyboardRows(t *testing.T) {
	selected := ui.NewSignal(1)
	state := GridState{Selected: selected}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(40), s.Rotate(12), s.Scale(.9)).Children(func() {
			GridView(&state, 20, 80, 40, func(i int) {
				Text(fmt.Sprintf("Item %d", i))
			}).Style(s.Width(300), s.Height(180)).AutoFocus()
		})
	}, 450, 350)
	tt.Key(0, ui.KeyDown)
	if selected.Peek() != 4 {
		t.Fatalf("Down in rotated grid selected %d, want 4", selected)
	}
	tt.Key(0, ui.KeyUp)
	if selected.Peek() != 1 {
		t.Fatalf("Up in rotated grid selected %d, want 1", selected)
	}
}
