package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func iconToolbarTester(groups [][]ToolbarItem, opts IconToolbarOptions) *ui.Tester {
	return ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			IconToolbar(groups, opts)
		})
	}, 300, 80)
}

func centreOf(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func TestIconToolbarToggleFollowsOn(t *testing.T) {
	bold := ui.NewSignal(false)
	runs := 0
	tt := iconToolbarTester([][]ToolbarItem{{
		{Label: "Bold", Icon: lucide.Bold(), On: bold.Get, Run: func() { runs++; bold.Set(!bold.Peek()) }},
		{Label: "Undo", Icon: lucide.Undo(), Run: func() { runs += 10 }},
	}}, IconToolbarOptions{Label: "Format"})

	r, ok := tt.Find("Bold")
	if !ok {
		t.Fatal("missing Bold")
	}
	away := ui.Point{X: 290, Y: 70}
	tt.MoveTo(away)
	off := tt.Image().RGBAAt(int(r.X+2), int(r.Y+r.H/2))
	tt.ClickAt(centreOf(r))
	tt.MoveTo(away)
	if runs != 1 || !bold.Peek() {
		t.Fatalf("runs=%d bold=%v", runs, bold.Peek())
	}
	if on := tt.Image().RGBAAt(int(r.X+2), int(r.Y+r.H/2)); on == off {
		t.Fatal("checked toggle looks like the unchecked one")
	}
	bold.Set(false)
	tt.MoveTo(away)
	tt.Advance(time.Second)
	if got := tt.Image().RGBAAt(int(r.X+2), int(r.Y+r.H/2)); got != off {
		t.Fatal("toggle did not follow On")
	}

	u, _ := tt.Find("Undo")
	tt.ClickAt(centreOf(u))
	if runs != 11 {
		t.Fatalf("runs=%d", runs)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestIconToolbarDisabled(t *testing.T) {
	off := ui.NewSignal(true)
	all := ui.NewSignal(false)
	runs := 0
	tt := iconToolbarTester([][]ToolbarItem{{
		{Label: "One", Icon: lucide.Bold(), Run: func() { runs++ }, Disabled: off.Get},
	}, {
		{Label: "Two", Icon: lucide.Italic(), Run: func() { runs += 10 }},
	}}, IconToolbarOptions{Disabled: all.Get})

	one, _ := tt.Find("One")
	two, _ := tt.Find("Two")
	tt.ClickAt(centreOf(one))
	if runs != 0 {
		t.Fatal("disabled item ran")
	}
	tt.ClickAt(centreOf(two))
	if runs != 10 {
		t.Fatalf("runs=%d", runs)
	}
	all.Set(true)
	tt.Advance(time.Second)
	tt.ClickAt(centreOf(two))
	if runs != 10 {
		t.Fatal("toolbar-wide Disabled did not stop Run")
	}
	off.Set(false)
	all.Set(false)
	tt.Advance(time.Second)
	tt.ClickAt(centreOf(one))
	if runs != 11 {
		t.Fatalf("runs=%d", runs)
	}
}

func TestIconToolbarKeys(t *testing.T) {
	var ran []string
	mk := func(l string) ToolbarItem {
		return ToolbarItem{Label: l, Icon: lucide.Bold(), Run: func() { ran = append(ran, l) }}
	}
	tt := iconToolbarTester([][]ToolbarItem{{mk("A"), mk("B")}, {mk("C")}}, IconToolbarOptions{})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if len(ran) != 1 || ran[0] != "C" {
		t.Fatalf("ran=%v", ran)
	}
}

func TestIconToolbarKeepFocus(t *testing.T) {
	for _, keep := range []bool{false, true} {
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(theme.LightPalette())
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Box().Focusable().Label("Editor").Style(s.Width(60), s.Height(30))
				IconToolbar([][]ToolbarItem{{{Label: "Bold", Icon: lucide.Bold(), Run: func() {}}}},
					IconToolbarOptions{KeepFocus: keep})
			})
		}, 300, 80)
		if err := tt.Focus("Editor"); err != nil {
			t.Fatal(err)
		}
		b, _ := tt.Find("Bold")
		tt.ClickAt(centreOf(b))
		if got := tt.Focused("Editor"); got != keep {
			t.Fatalf("keep=%v: editor focused=%v", keep, got)
		}
	}
}
