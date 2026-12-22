package sidebar

import (
	"runtime"
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/phone"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// onPhone has this test's shell draw the phone layout, whatever system the
// test runs on, and restores the system afterward.
func onPhone(t *testing.T) {
	t.Helper()
	phone.GOOS = "ios"
	t.Cleanup(func() { phone.GOOS = runtime.GOOS })
}

// tap touches a control by its label, as a finger does.
func tap(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q to tap: %q", label, tt.Texts())
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.FingerDown(ui.Point{X: x, Y: y})
	tt.FingerUp(ui.Point{X: x, Y: y})
}

// A phone's safe area: the status bar's room at the top and the home
// indicator's at the bottom, as an iPhone's.
const phoneTopInset, phoneBottomInset = 47.0, 34.0

// TestPhoneShellTabsSwitchContent draws the phone's tab bar with a phone's
// insets: the bar's labels sit above the home indicator, its background
// reaches the screen's edge, and a finger tapping a tab switches the content.
func TestPhoneShellTabsSwitchContent(t *testing.T) {
	onPhone(t)
	route := ui.NewSignal("home")
	s := newShell(ShellOptions{
		Content: func() { ui.Text(func() string { return "Body " + route.Get() }) },
		Tabs: func() []Tab {
			return []Tab{
				{Icon: lucide.House(), Label: "Home", Selected: route.Get() == "home", OnSelect: func() { route.Set("home") }},
				{Icon: lucide.FolderInput(), Label: "Import", Badge: 2, Selected: route.Get() == "import", OnSelect: func() { route.Set("import") }},
			}
		},
		Theme: func() *ui.Theme { return theme.LightPalette() },
	})
	tt := ui.NewTester(s.view, 390, 844)
	tt.SetInsets(phoneTopInset, 12, phoneBottomInset, 9)
	if !tt.HasText("Body home") {
		t.Fatal(tt.Texts())
	}
	// The bar's labels stay above the home indicator's room.
	for _, label := range []string{"Home", "Import", "2"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s missing: %q", label, tt.Texts())
		}
		if r.Y+r.H > 844-phoneBottomInset {
			t.Fatalf("%s entered the home indicator's room: %+v", label, r)
		}
	}
	// The bar's background reaches the screen's edge under the indicator.
	surface := theme.LightPalette().Surface
	img := tt.Image()
	if got := img.RGBAAt(195, 840); got.R != surface.R || got.G != surface.G || got.B != surface.B {
		t.Fatalf("the bar does not paint under the home indicator: %+v want %+v", got, surface)
	}
	if img.RGBAAt(195, 780) != img.RGBAAt(195, 840) {
		t.Fatal("the bar's background breaks at the safe area")
	}
	// Without a TopBorder, the bar has no line along its top.
	if got := img.RGBAAt(195, 844-phoneBottomInset-52); got != img.RGBAAt(195, 840) {
		t.Fatalf("the default bar's top is %+v, want its background %+v", got, surface)
	}
	tap(t, tt, "Import")
	tt.Frame()
	if !tt.HasText("Body import") || tt.HasText("Body home") {
		t.Fatalf("a finger tap did not switch tabs: %q", tt.Texts())
	}
}

// TestPhoneShellTabBarColors draws the tab bar with its own colours: the
// background reaches under the home indicator, the top border paints, and
// selected and unselected tabs take their own icon and label colours.
func TestPhoneShellTabBarColors(t *testing.T) {
	onPhone(t)
	background := style.RGB(18, 28, 38)
	selected := style.RGB(240, 80, 30)
	unselected := style.RGB(60, 170, 220)
	border := style.RGB(120, 200, 90)
	s := newShell(ShellOptions{
		Content: func() { ui.Text("Body") },
		Tabs: func() []Tab {
			return []Tab{
				{Icon: lucide.House(), Label: "Home", Selected: true},
				{Icon: lucide.FolderInput(), Label: "Import"},
			}
		},
		TabBar: TabBarColors{
			Background: background,
			Selected:   selected,
			Unselected: unselected,
			TopBorder:  border,
		},
		Theme: func() *ui.Theme { return theme.LightPalette() },
	})
	tt := ui.NewTester(s.view, 390, 844)
	tt.SetInsets(phoneTopInset, 12, phoneBottomInset, 9)
	img := tt.Image()
	is := func(x, y int, want style.Color) bool {
		p := img.RGBAAt(x, y)
		return p.R == want.R && p.G == want.G && p.B == want.B && p.A == want.A
	}
	if !is(195, 840, background) || !is(195, 780, background) {
		t.Fatalf("the custom background does not reach under the home indicator: %+v",
			img.RGBAAt(195, 840))
	}
	// The top border is a single 1-DIP line across the bar.
	borderY := -1
	for y := int(phoneTopInset); y < 844; y++ {
		if is(195, y, border) {
			if borderY >= 0 {
				t.Fatalf("the top border spans rows %d and %d", borderY, y)
			}
			borderY = y
		}
	}
	if borderY < 0 {
		t.Fatal("the tab bar's top border did not paint")
	}
	for x := 9; x < 378; x++ {
		if !is(x, borderY, border) {
			t.Fatalf("the top border stops at x=%d", x)
		}
	}
	if !is(195, borderY+1, background) {
		t.Fatalf("below the top border is %+v, want the background", img.RGBAAt(195, borderY+1))
	}
	// Selected and unselected labels take their own colours.
	has := func(r ui.Rect, want style.Color) bool {
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if is(x, y, want) {
					return true
				}
			}
		}
		return false
	}
	home, ok := tt.Find("Home")
	if !ok {
		t.Fatalf("Home label missing: %q", tt.Texts())
	}
	importTab, ok := tt.Find("Import")
	if !ok {
		t.Fatalf("Import label missing: %q", tt.Texts())
	}
	if !has(home, selected) || has(home, unselected) {
		t.Fatalf("selected tab does not use its own colour: %+v", home)
	}
	if !has(importTab, unselected) || has(importTab, selected) {
		t.Fatalf("unselected tab does not use its own colour: %+v", importTab)
	}
}

// TestPhoneShellTabBarLightDarkBackground checks that a LightDark background
// follows the window's light and dark appearance.
func TestPhoneShellTabBarLightDarkBackground(t *testing.T) {
	onPhone(t)
	light := style.RGB(245, 240, 230)
	dark := style.RGB(25, 30, 40)
	s := newShell(ShellOptions{
		Content: func() { ui.Text("Body") },
		Tabs:    func() []Tab { return []Tab{{Label: "Home", Selected: true}} },
		TabBar:  TabBarColors{Background: style.LightDark(light, dark)},
		Theme:   theme.Onevra,
	})
	tt := ui.NewTester(s.view, 390, 844)
	tt.SetInsets(phoneTopInset, 12, phoneBottomInset, 9)
	for _, tc := range []struct {
		dark bool
		want style.Color
	}{{false, light}, {true, dark}} {
		tt.SetDark(tc.dark)
		got := tt.Image().RGBAAt(195, 840)
		if got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B {
			t.Fatalf("dark=%v: background=%+v want %+v", tc.dark, got, tc.want)
		}
	}
}

// TestPhoneShellPushesFooterRoutes opens a footer route from the top bar: the
// tab bar goes away, a back button returns, and the Back key takes the pushed
// screen away too.
func TestPhoneShellPushesFooterRoutes(t *testing.T) {
	onPhone(t)
	route := ui.NewSignal("home")
	backs := 0
	s := newShell(ShellOptions{
		Content: func() { ui.Text(func() string { return "Body " + route.Get() }) },
		ContentTitle: func() {
			ui.Text(func() string { return "Now " + route.Get() }).Style(style.FontWeight(style.Bold), style.SingleLine(true))
		},
		Tabs: func() []Tab {
			return []Tab{{Label: "Home", Selected: route.Get() == "home", OnSelect: func() { route.Set("home") }}}
		},
		TopActions: func() {
			IconButton(lucide.Settings(), "Open settings").OnClick(func() { route.Set("settings") })
		},
		OnBack: func() { route.Set("home"); backs++ },
		Theme:  func() *ui.Theme { return theme.LightPalette() },
	})
	tt := ui.NewTester(s.view, 390, 844)
	tt.SetInsets(phoneTopInset, 12, phoneBottomInset, 9)
	tap(t, tt, "Open settings")
	tt.Frame()
	if !tt.HasText("Body settings") || tt.HasText("Home") {
		t.Fatalf("the pushed screen does not show the footer route: %q", tt.Texts())
	}
	if !tt.HasText("Now settings") {
		t.Fatalf("the pushed screen lacks the top bar's title: %q", tt.Texts())
	}
	if r, ok := tt.Find("Back"); !ok || r.Y < phoneTopInset {
		t.Fatalf("the back button does not sit below the status bar: %+v ok=%v", r, ok)
	}
	tap(t, tt, "Back")
	tt.Frame()
	if !tt.HasText("Body home") || !tt.HasText("Home") || backs != 1 {
		t.Fatalf("back did not return to the tabs: %q backs=%d", tt.Texts(), backs)
	}
	// The Back key, as Android's button and the keyboard's, returns too.
	tap(t, tt, "Open settings")
	tt.Frame()
	tt.Key(0, ui.KeyBack)
	tt.Frame()
	if backs != 2 || !tt.HasText("Body home") {
		t.Fatalf("the Back key did not return: %q backs=%d", tt.Texts(), backs)
	}
}

// TestPhoneShellOmitsDesktopChrome checks that the phone draws none of the
// desktop-only pieces: no sidebars, header, caption buttons, drag or resize
// handles, with content sitting inside the safe area exactly once.
func TestPhoneShellOmitsDesktopChrome(t *testing.T) {
	onPhone(t)
	s := newShell(ShellOptions{
		Left:         func() { ui.Text("Navigation") },
		LeftToolbar:  func() { ui.Text("Footer") },
		LeftHeader:   func() { ui.Text("Left head") },
		Right:        func() { ui.Text("Inspector") },
		RightHeader:  func() { ui.Text("Right head") },
		ContentTitle: func() { ui.Text("Title").Style(style.FontWeight(style.Bold)) },
		Content:      func() { ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Label("Body") },
	})
	tt := ui.NewTester(s.view, 390, 844)
	tt.SetInsets(phoneTopInset, 12, phoneBottomInset, 9)
	r, ok := tt.Find("Body")
	if !ok {
		t.Fatal("content missing")
	}
	if r.X != 9 || r.Y != phoneTopInset || r.W != 369 || r.H != 763 {
		t.Fatalf("content not inside the safe area exactly: %+v", r)
	}
	for _, absent := range []string{
		"Navigation", "Footer", "Left head", "Inspector", "Right head",
		"Toggle sidebar", "Toggle right sidebar", "Resize sidebar", "Resize right sidebar",
		"Minimize window", "Maximize window", "Close window",
	} {
		if tt.HasText(absent) {
			t.Fatalf("phone drew the desktop chrome %q", absent)
		}
	}
	// The floating top bar clears the content the same way the desktop's
	// header does: one HeaderHeight below the safe area.
	if r, ok := tt.Find("Title"); !ok || r.Y < phoneTopInset {
		t.Fatalf("the top bar's title sits in the status bar's room: %+v ok=%v", r, ok)
	}
	// A replacement page takes the whole window: no top bar, no tabs.
	s.SetPage(func() { ui.Text("Takeover") })
	tt.Frame()
	if !tt.HasText("Takeover") || tt.HasText("Title") || tt.HasText("Body") {
		t.Fatalf("a replacement page did not take the window: %q", tt.Texts())
	}
	s.SetPage(nil)
	tt.Frame()
	if !tt.HasText("Body") {
		t.Fatalf("restoring the default page lost the content: %q", tt.Texts())
	}
}

// TestPhoneToastsClearTheSafeArea checks that toasts, which draw over the bars
// in the overlay, sit inside the safe area at the edge they stack at.
func TestPhoneToastsClearTheSafeArea(t *testing.T) {
	onPhone(t)
	const w, h = 390.0, 844.0
	for _, placement := range []components.ToastPlacement{components.ToastTop, components.ToastBottom} {
		s := newShell(ShellOptions{Toasts: components.ToastOptions{Placement: placement}, Content: func() {
			c := ui.Current()
			components.Button("Save", components.ButtonPrimary).OnClick(func() {
				c.AddToast(ui.Toast{Title: "Saved", Timeout: -1})
			})
		}})
		tt := ui.NewTester(s.view, 390, 844)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetInsets(phoneTopInset, 0, phoneBottomInset, 0)
		tap(t, tt, "Save")
		r, ok := tt.Find("Saved")
		if !ok {
			t.Fatalf("toast missing at %d", placement)
		}
		if placement.Top() {
			if r.Y < phoneTopInset || r.X < 0 || r.X+r.W > w {
				t.Fatalf("top toast not inside the safe area: %+v", r)
			}
		} else if r.Y+r.H > h-phoneBottomInset {
			t.Fatalf("bottom toast not inside the safe area: %+v", r)
		}
	}
}
