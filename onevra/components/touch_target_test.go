package components

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// coarse are the desktop settings a touch screen alone reports: the touch-first
// layout, with TouchMin-sized targets, follows them.
func coarse() ui.Preferences {
	return ui.Preferences{
		TextScale: 1, Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse,
		NoHover: true, NoAnyHover: true,
	}
}

// TestIconButtonTouchTarget checks that every icon button style takes the
// coarse pointer's minimum square; the fine pointer's compact sizes are what
// the other tests assert.
func TestIconButtonTouchTarget(t *testing.T) {
	for _, style := range []IconButtonStyle{IconButtonPlain, IconButtonToolbar, IconButtonCompact} {
		tt := ui.NewTesterWith(func() {
			IconButton(lucide.Settings(), "Settings", style)
		}, 200, 100, ui.TesterOptions{Preferences: coarse()})
		r, ok := tt.Find("Settings")
		if !ok {
			t.Fatalf("style %d: missing icon button", style)
		}
		if r.W < 44 || r.H < 44 {
			t.Fatalf("style %d: hit target %+v, want at least a 44×44 square", style, r)
		}
	}
}

// TestFormControlTouchTargets checks that the form controls take the coarse
// pointer's minimum height and keep their compact sizes under a fine one. A
// switch's track keeps its size, in a row of the minimum height, but for a
// compact switch, whose row stays dense.
func TestFormControlTouchTargets(t *testing.T) {
	view := func() {
		on := ui.NewSignal(false)
		choice := ui.NewSignal("a")
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			Button("Button", ButtonPrimary)
			ToggleButton(on, "Toggle")
			Checkbox(on, "Checkbox")
			ui.RadioGroup(func() { Radio(choice, "a", "Radio") })
			Switch(on, "Switch")
			Switch(on, "Next")
			Switch(on, "Compact", SwitchOptions{Compact: true})
			Switch(on, "After", SwitchOptions{Compact: true})
		})
	}
	for _, c := range []struct {
		name  string
		prefs ui.Preferences
		touch bool
	}{{"fine", ui.Preferences{TextScale: 1}, false}, {"coarse", coarse(), true}} {
		tt := ui.NewTesterWith(view, 400, 600, ui.TesterOptions{Preferences: c.prefs})
		bounds := func(name string) ui.Rect {
			role := ui.RoleSwitch
			switch name {
			case "Button":
				role = ui.RoleButton
			case "Toggle":
				role = ui.RoleToggleButton
			case "Checkbox":
				role = ui.RoleCheckBox
			case "Radio":
				role = ui.RoleRadio
			}
			a, ok := tt.AccessByRole(role, name)
			if !ok {
				t.Fatalf("%s: missing %q", c.name, name)
			}
			return a.Bounds
		}
		heights := map[string]float32{
			"Button": bounds("Button").H, "Toggle": bounds("Toggle").H,
			"Checkbox": bounds("Checkbox").H, "Radio": bounds("Radio").H,
			// The rows are the column's, one under the other.
			"Switch": bounds("Next").Y - bounds("Switch").Y,
		}
		for name, h := range heights {
			if c.touch != (h >= 44) {
				t.Errorf("%s: %s is %v high", c.name, name, h)
			}
		}
		if h := bounds("After").Y - bounds("Compact").Y; h >= 44 {
			t.Errorf("%s: a compact switch's row is %v high", c.name, h)
		}
	}
}

func TestSidebarItemTouchTarget(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		SidebarItem("Inbox", lucide.Inbox(), false)
	}, 240, 100, ui.TesterOptions{Preferences: coarse()})
	r, ok := tt.Find("Inbox")
	if !ok || r.H < 44 {
		t.Fatalf("item %+v, want at least 44 high", r)
	}
}

func TestTagRemoveTouchTarget(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"alpha", "beta"}, slices.Equal)
	changed := false
	tt := ui.NewTesterWith(func() {
		TagInput(tags).OnChange(func() { changed = true })
	}, 400, 200, ui.TesterOptions{Preferences: coarse()})
	r, ok := tt.Find("Remove alpha")
	if !ok || r.W < 44 || r.H < 44 {
		t.Fatalf("remove target %+v, want at least a 44×44 square", r)
	}
	tt.FingerDown(r.Center())
	tt.FingerUp(r.Center())
	if !changed || !slices.Equal(tags.Peek(), []string{"beta"}) {
		t.Fatalf("tap removed nothing: changed %v, tags %v", changed, tags.Peek())
	}
}

func TestMenuRowTouchTarget(t *testing.T) {
	tt := ui.NewTesterWith(func() {
		more := IconButton(lucide.Ellipsis(), "More", IconButtonPlain)
		MenuButton(more, func(m *Menu) {
			m.Item("Rename")
			m.Item("Duplicate")
		})
	}, 300, 200, ui.TesterOptions{Preferences: coarse()})
	more, _ := tt.Find("More")
	tt.FingerDown(more.Center())
	tt.FingerUp(more.Center())
	r, ok := tt.Find("Rename")
	if !ok {
		t.Fatal("the menu did not open")
	}
	if r.H < 44 {
		t.Fatalf("menu row %+v, want at least 44 high", r)
	}
}

func TestToastCloseTouchTarget(t *testing.T) {
	closed := false
	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		c.AddToast(ui.Toast{ID: "Saved", Title: "Saved", Timeout: -1, OnClose: func() { closed = true }})
		Toasts()
	}, 800, 600, ui.TesterOptions{Preferences: coarse()})
	r, ok := tt.Find("Close")
	if !ok || r.W < 44 || r.H < 44 {
		t.Fatalf("close target %+v, want at least a 44×44 square", r)
	}
	tt.FingerDown(r.Center())
	tt.FingerUp(r.Center())
	if !closed {
		t.Fatal("the tap did not close the toast")
	}
}

// TestContextMenuLongPress checks that a finger held still opens the menu a
// right-click does, and that a tap on its item chooses it.
func TestContextMenuLongPress(t *testing.T) {
	chosen := ""
	tt := ui.NewTesterWith(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			row := ui.ButtonBase().Key("row").Label("Report").Style(s.Width(200), s.Height(40))
			ContextMenu(row, func(m *Menu) {
				m.Item("Open").OnClick(func() {
					chosen = "Open"
				})
			})
		})
	}, 500, 400, ui.TesterOptions{Preferences: coarse()})
	r, ok := tt.Find("Report")
	if !ok {
		t.Fatal("missing target")
	}
	tt.FingerDown(r.Center())
	tt.Advance(600 * time.Millisecond)
	tt.FingerUp(r.Center())
	if !tt.HasText("Open") {
		t.Fatal("a long press did not open the context menu")
	}
	item, _ := tt.Find("Open")
	tt.FingerDown(item.Center())
	tt.FingerUp(item.Center())
	if chosen != "Open" || tt.HasText("Open") {
		t.Fatalf("a tap chose %q with the menu still %v", chosen, tt.HasText("Open"))
	}
}

// TestContextMenuFitsPhoneWindow opens the menu by a long press in the bottom
// corner of a phone-sized window with safe-area insets: every item stays on
// screen, at the coarse pointer's minimum height.
func TestContextMenuFitsPhoneWindow(t *testing.T) {
	const w, h = 390.0, 844.0
	tt := ui.NewTesterWith(func() {
		card := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Label("Card")
		ContextMenu(card, func(m *Menu) {
			for i := range 12 {
				m.Item(fmt.Sprintf("Item %02d", i))
			}
		})
	}, 390, 844, ui.TesterOptions{Preferences: coarse()})
	tt.SetInsets(47, 0, 34, 0)
	// The worst case on screen: a long press as far into the window's bottom
	// corner as the safe area leaves reachable.
	tt.FingerDown(ui.Point{X: w - 6, Y: h - 40})
	tt.Advance(600 * time.Millisecond)
	tt.FingerUp(ui.Point{X: w - 6, Y: h - 40})
	for i := range 12 {
		r, ok := tt.Find(fmt.Sprintf("Item %02d", i))
		if !ok {
			t.Fatalf("item %d missing", i)
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
			t.Fatalf("item %d spills out of the phone window: %+v", i, r)
		}
	}
	if r, _ := tt.Find("Item 00"); r.H < 44 {
		t.Fatalf("row %+v, want at least 44 high", r)
	}
}

// TestCalendarTouchTarget checks that Today, the month arrows and the day
// cells take the coarse pointer's minimum square, and that the grown grid
// still fits a phone window's width.
func TestCalendarTouchTarget(t *testing.T) {
	value := ui.NewSignal(time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC))
	tt := ui.NewTesterWith(func() {
		Calendar(value)
	}, 400, 500, ui.TesterOptions{Preferences: coarse()})
	for _, label := range []string{"Today", "Previous month", "Next month", "November 19, 2026"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		if r.W < 44 || r.H < 44 {
			t.Fatalf("%q hit target %+v, want at least a 44×44 square", label, r)
		}
	}
	// November 2026 starts the week's first column, so its first Saturday
	// sits in the grid's last column: the whole grid ends within a phone.
	r, _ := tt.Find("November 7, 2026")
	if r.X+r.W > 390 {
		t.Fatalf("the grid spills a phone window: %+v", r)
	}
}

// TestTimePickerTouchTarget checks that the picker's rows take the coarse
// pointer's minimum square inside its scrolling columns.
func TestTimePickerTouchTarget(t *testing.T) {
	value := ui.NewSignal(time.Date(2026, time.November, 19, 9, 41, 0, 0, time.UTC))
	tt := ui.NewTesterWith(func() {
		TimePicker(value).Label("Time")
	}, 400, 300, ui.TesterOptions{Preferences: coarse()})
	if err := tt.Click("Time"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Hours 09", "Minutes 41"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		if r.W < 44 || r.H < 44 {
			t.Fatalf("%q hit target %+v, want at least a 44×44 square", label, r)
		}
	}
}
