package components

import (
	"bytes"
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestListAppearanceAndSelection(t *testing.T) {
	for _, dark := range []bool{false, true} {
		selected := ui.NewSignal(0)
		state := ListState{Selected: selected}
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			original := c.Theme()
			List(&state, 3, func(i int) {
				if c.Theme() != original {
					t.Error("row theme leaked")
				}
				ui.Textf("Item %d", i+1).Style(s.Padding(8))
			}).Style(s.Width(200), s.Height(150))
			if c.Theme() != original {
				t.Error("list theme leaked")
			}
		}, 220, 200)
		for _, label := range []string{"Item 1", "Item 2"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatal("missing row")
			}
			tt.MoveTo(ui.Point{X: 219, Y: 199})
			before := bytes.Clone(tt.Image().Pix)
			tt.MoveTo(ui.Point{X: r.X + 20, Y: r.Y + r.H/2})
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Fatal("hover changed list appearance")
			}
		}
		if err := tt.Click("Item 2"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != 1 {
			t.Fatal("click did not select row")
		}
		r, _ := tt.Find("Item 2")
		p := tt.Image().RGBAAt(180, int(r.Y+r.H/2))
		palette := theme.LightPalette()
		if dark {
			palette = theme.DarkPalette()
		}
		want := palette.Text.Alpha(.1).Over(palette.Background)
		delta := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
		if delta(p.R, want.R) > 1 || delta(p.G, want.G) > 1 || delta(p.B, want.B) > 1 {
			t.Fatalf("selection = %v, want %v", p, want)
		}
		tt.Key(0, ui.KeyDown)
		if selected.Peek() != 2 {
			t.Fatal("keyboard did not advance selection")
		}
	}
}

func TestListVirtualizationAndDisabled(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		selected, built := ui.NewSignal(0), 0
		state := ListState{Selected: selected}
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.LightPalette())
			ui.Column().Disabled(disabled).Children(func() {
				List(&state, 10000, func(i int) {
					built++
					ui.Textf("Item %d", i+1).Style(s.Padding(8))
				}).Style(s.Width(200), s.Height(150))
			})
		}, 220, 200)
		if built >= 1000 {
			t.Fatalf("built too many rows: %d", built)
		}
		if err := tt.Click("Item 2"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyDown)
		if disabled && selected.Peek() != 0 {
			t.Fatal("disabled list accepted input")
		}
		if !disabled {
			tt.Key(0, ui.KeyEnd)
			if selected.Peek() != 9999 || !tt.HasText("Item 10000") {
				t.Fatal("End did not reveal final row")
			}
		}
	}
}

func TestListFollowsKeyedRows(t *testing.T) {
	order := make([]int, 100)
	for i := range order {
		order[i] = i
	}
	rows := ui.NewSignalFunc(order, nil)
	selected := ui.NewSignal(20)
	state := ListState{Selected: selected, Key: func(i int) any { return rows.Peek()[i] }}
	tt := ui.NewTester(func() {
		List(&state, func() int { return len(rows.Get()) }, func(i int) {
			ui.Textf("Item %d", rows.Peek()[i]).Style(s.Padding(8))
		}).Style(s.Width(200), s.Height(150))
	}, 220, 200)
	state.ScrollTo(20, s.Start)
	tt.Frame()
	before, _ := state.Visible()
	reversed := slices.Clone(order)
	slices.Reverse(reversed)
	rows.Set(reversed)
	tt.Frame()
	if first, _ := state.Visible(); first == before {
		t.Fatal("keyed list did not follow its top row")
	}
	if reversed[selected.Peek()] != 20 {
		t.Fatalf("selection followed row %d, want 20", reversed[selected.Peek()])
	}
}
