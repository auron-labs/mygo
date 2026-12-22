package components

import (
	"bytes"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestTabsClick(t *testing.T) {
	for _, variant := range []TabsVariant{TabsUnderline, TabsSegmented, TabsHighlight} {
		for _, dark := range []bool{false, true} {
			selected := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				Tabs(selected, variant, "General", "Appearance", "Advanced")
			}, 400, 100)
			if err := tt.Click("Appearance"); err != nil {
				t.Fatal(err)
			}
			if selected.Peek() != 1 {
				t.Errorf("variant=%v dark=%v: selected=%d, want 1", variant, dark, selected.Peek())
			}
			if err := tt.Click("Advanced"); err != nil {
				t.Fatal(err)
			}
			if selected.Peek() != 2 {
				t.Errorf("variant=%v dark=%v: selected=%d, want 2", variant, dark, selected.Peek())
			}
		}
	}
}

// Each tab's leading slot precedes its label and leaves the tab clickable.
func TestTabsWithLeading(t *testing.T) {
	for _, variant := range []TabsVariant{TabsUnderline, TabsSegmented, TabsHighlight} {
		selected := ui.NewSignal(0)
		marks := []string{"[g]", "[a]"}
		tt := ui.NewTester(func() {
			TabsWithLeading(selected, variant, func(i int, _ float32) { Text(marks[i]) }, "General", "Appearance")
		}, 400, 100)
		for i, label := range []string{"General", "Appearance"} {
			mark, ok := tt.Find(marks[i])
			text, _ := tt.Find(label)
			if !ok || mark.X+mark.W > text.X {
				t.Fatalf("variant=%v: %s at %v, label at %v", variant, marks[i], mark, text)
			}
		}
		if err := tt.Click("[a]"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != 1 {
			t.Errorf("variant=%v: selected=%d, want 1", variant, selected.Peek())
		}
	}
}

// Each tab's trailing slot follows its label and leaves the tab clickable.
func TestTabsTrailing(t *testing.T) {
	for _, variant := range []TabsVariant{TabsUnderline, TabsSegmented, TabsHighlight} {
		selected := ui.NewSignal(0)
		counts := []string{"[3]", "[5]"}
		tt := ui.NewTester(func() {
			TabsWith(selected, TabsOptions{Variant: variant, Trailing: func(i int, _ float32) { Text(counts[i]) }}, "General", "Appearance")
		}, 400, 100)
		for i, label := range []string{"General", "Appearance"} {
			count, ok := tt.Find(counts[i])
			text, _ := tt.Find(label)
			if !ok || count.X < text.X+text.W {
				t.Fatalf("variant=%v: %s at %v, label at %v", variant, counts[i], count, text)
			}
		}
		if err := tt.Click("[5]"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != 1 {
			t.Errorf("variant=%v: selected=%d, want 1", variant, selected.Peek())
		}
	}
}

// A tab's context menu opens on a right-click without choosing it, and a tab
// whose builder is nil has none.
func TestTabsMenu(t *testing.T) {
	for _, variant := range []TabsVariant{TabsUnderline, TabsSegmented, TabsHighlight} {
		selected := ui.NewSignal(0)
		opened := -1
		tt := ui.NewTester(func() {
			TabsWith(selected, TabsOptions{Variant: variant, Menu: func(i int) func(m *ui.Menu) {
				if i == 0 {
					return nil
				}
				return func(m *ui.Menu) {
					m.Item("Open").OnClick(func() {
						opened = i
					})
				}
			}}, "General", "Appearance", "Advanced")
		}, 400, 100)
		if err := tt.RightClick("Advanced"); err != nil {
			t.Fatal(err)
		}
		if menu := tt.Menu(); !slices.Equal(menu, []string{"Open"}) {
			t.Fatalf("variant=%v: menu %v", variant, menu)
		}
		if err := tt.ChooseMenuItem("Open"); err != nil {
			t.Fatal(err)
		}
		if opened != 2 || selected.Peek() != 0 {
			t.Fatalf("variant=%v: opened %d, selected %d", variant, opened, selected)
		}
		if err := tt.RightClick("General"); err != nil {
			t.Fatal(err)
		}
		if menu := tt.Menu(); len(menu) != 0 {
			t.Fatalf("variant=%v: General's menu %v", variant, menu)
		}
	}
}

func TestTabsIndicatorAnimation(t *testing.T) {
	for _, mode := range []bool{false, true} {
		selected := ui.NewSignal(0)
		var list ui.Rect
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			parts := Tabs(selected, TabsUnderline, "General", "Appearance", "Advanced")
			parts.List.Draw(func(_ *ui.Painter, r ui.Rect) { list = r })
		}, 400, 100)
		underline := func() (int, int) {
			t.Helper()
			img := tt.Image()
			y := int(list.Y + list.H - 1)
			bg := img.RGBAAt(399, y)
			left, right := -1, -1
			for x := range 400 {
				if img.RGBAAt(x, y) != bg {
					if left < 0 {
						left = x
					}
					right = x
				}
			}
			if left < 0 {
				t.Fatal("missing underline")
			}
			return left, right
		}
		start, _ := underline()
		before, _ := tt.Find("Appearance")
		selected.Set(1)
		tt.Frame()
		if x, _ := underline(); x < start || x >= int(before.X) {
			t.Fatal("underline jumped on selection")
		}
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
		middle, _ := underline()
		if middle <= start || middle >= int(before.X) {
			t.Fatalf("not moving between tabs: %d", middle)
		}
		tt.Advance(tabsIndicatorDuration)
		tt.Frame()
		end, _ := underline()
		if end <= middle {
			t.Fatal("underline did not reach selected tab")
		}
		after, _ := tt.Find("Appearance")
		if before != after {
			t.Fatalf("selection changed text geometry: %v -> %v", before, after)
		}
		selected.Set(0)
		tt.Frame()
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		selected.Set(1)
		tt.Frame()
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		if x, _ := underline(); x != end {
			t.Fatal("reduced motion did not finish transition")
		}
		selected.Set(0)
		tt.Frame()
		if x, _ := underline(); x != start {
			t.Fatal("reduced motion animated selection")
		}
	}
}

// TestTabsSegmentedThumb checks that the chosen segment is drawn on the theme's
// raised surface and that its label still paints over the thumb.
func TestTabsSegmentedThumb(t *testing.T) {
	for _, dark := range []bool{false, true} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			Tabs(selected, TabsSegmented, "General", "Appearance", "Advanced")
		}, 400, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		pal := theme.Palette(dark)
		want := pal.Surface
		if dark {
			want = pal.SurfaceHover
		}
		above := func(label string) s.Color {
			t.Helper()
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			p := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y-2))
			return s.RGB(p.R, p.G, p.B)
		}
		thumb := above("General")
		if thumb.R != want.R || thumb.G != want.G || thumb.B != want.B {
			t.Fatalf("dark=%v: chosen segment %v, want %v", dark, thumb, want)
		}
		// The label paints over the thumb, so the text box is not one flat color.
		r, _ := tt.Find("General")
		img := tt.Image()
		flat := img.RGBAAt(int(r.X+r.W/2), int(r.Y-2))
		text := false
		for y := int(r.Y); y < int(r.Y+r.H) && !text; y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if c := img.RGBAAt(x, y); c != flat {
					text = true
					break
				}
			}
		}
		if !text {
			t.Fatal("chosen label is hidden behind the thumb")
		}
		// The thumb follows the choice, and the other segments show the track.
		selected.Set(2)
		tt.Frame()
		if moved := above("Advanced"); moved.R != want.R || moved.G != want.G || moved.B != want.B {
			t.Fatalf("dark=%v: thumb did not follow selection: %v", dark, moved)
		}
		if track := above("General"); track.R == want.R && track.G == want.G && track.B == want.B {
			t.Fatal("old segment kept the thumb")
		}
	}
}

// TestTabsSegmentedFlat checks that Flat keeps the chosen thumb's fill but
// drops its cast shadow.
func TestTabsSegmentedFlat(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, flat := range []bool{false, true} {
			selected := ui.NewSignal(0)
			tt := ui.NewTesterWith(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				TabsWith(selected, TabsOptions{Variant: TabsSegmented, Flat: flat}, "General", "Appearance", "Advanced")
			}, 400, 100, ui.TesterOptions{ReduceMotion: true})
			var tabs []ui.AccessInfo
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleTab {
					tabs = append(tabs, a)
				}
			}
			if len(tabs) != 3 {
				t.Fatalf("dark=%v flat=%v: %d tabs", dark, flat, len(tabs))
			}
			chosen, other := tabs[0].Bounds, tabs[2].Bounds
			// Just below the chosen tab, inside the track's bottom inset, is
			// where its cast shadow falls and another tab shows the bare track.
			y := int(chosen.Y + chosen.H + 1.5)
			img := tt.Image()
			below := img.RGBAAt(int(chosen.X+chosen.W/2), y)
			track := img.RGBAAt(int(other.X+other.W/2), y)
			if flat && below != track {
				t.Fatalf("dark=%v: flat thumb casts a shadow: below %v, track %v", dark, below, track)
			}
			if !flat && below == track {
				t.Fatalf("dark=%v: shadowed thumb draws no shadow: below %v, track %v", dark, below, track)
			}
			if flat {
				label, ok := tt.Find("General")
				if !ok {
					t.Fatalf("dark=%v: missing label", dark)
				}
				thumb := img.RGBAAt(int(label.X+label.W/2), int(label.Y-2))
				bare := img.RGBAAt(int(other.X+other.W/2), int(label.Y-2))
				if thumb == bare {
					t.Fatalf("dark=%v: flat thumb %v does not contrast with track", dark, thumb)
				}
			}
		}
	}
}

// TestTabsSegmentedHeight checks that Height fixes the track's visible height
// on fine and coarse pointers alike.
func TestTabsSegmentedHeight(t *testing.T) {
	for _, pointerCoarse := range []bool{false, true} {
		selected := ui.NewSignal(0)
		opts := ui.TesterOptions{ReduceMotion: true}
		if pointerCoarse {
			opts.Preferences = coarse()
		}
		tt := ui.NewTesterWith(func() {
			c := ui.Current()
			c.SetTheme(theme.LightPalette())
			TabsWith(selected, TabsOptions{Variant: TabsSegmented, Height: 28}, "General", "Appearance", "Advanced")
		}, 400, 100, opts)
		list, ok := tt.AccessByRole(ui.RoleTabList, "")
		if !ok {
			t.Fatalf("pointerCoarse=%v: missing tab list", pointerCoarse)
		}
		if list.Bounds.H != 28 {
			t.Fatalf("pointerCoarse=%v: track height %v, want 28", pointerCoarse, list.Bounds.H)
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTab && a.Bounds.H != 24 {
				t.Fatalf("pointerCoarse=%v: tab height %v, want 24", pointerCoarse, a.Bounds.H)
			}
		}
	}
}

// TestTabsSegmentedHeightHitSlop checks that a coarse pointer can choose a
// compact tab by clicking just outside its visible box, within the slop that
// keeps its touch target.
func TestTabsSegmentedHeightHitSlop(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTesterWith(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		ui.Column().Style(s.Padding(30)).Children(func() {
			TabsWith(selected, TabsOptions{Variant: TabsSegmented, Height: 28}, "General", "Appearance", "Advanced")
		})
	}, 400, 100, ui.TesterOptions{Preferences: coarse(), ReduceMotion: true})
	tt.Frame()
	var tabs []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTab {
			tabs = append(tabs, a)
		}
	}
	if len(tabs) != 3 {
		t.Fatalf("got %d tabs", len(tabs))
	}
	second := tabs[1].Bounds
	// Five DIPs below the 24-DIP tab is outside its visible box but inside
	// its 10-DIP vertical hit slop for the 44-DIP touch minimum.
	at := ui.Point{X: second.X + second.W/2, Y: second.Y + second.H + 5}
	tt.ClickAt(at)
	if selected.Peek() != 1 {
		t.Fatalf("click in vertical slop selected %d, want 1", selected.Peek())
	}
}

// TestTabsSegmentedThumbAnimation checks that the thumb moves to the chosen
// segment instead of jumping there, and finishes when the frame settles.
func TestTabsSegmentedThumbAnimation(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.LightPalette())
		Tabs(selected, TabsSegmented, "General", "Appearance", "Advanced")
	}, 400, 100)
	tt.Frame()
	thumb := theme.LightPalette().Surface
	isThumb := func(label string) bool {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		p := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y-2))
		return p.R == thumb.R && p.G == thumb.G && p.B == thumb.B
	}
	if !isThumb("General") {
		t.Fatal("thumb not on the chosen tab")
	}
	selected.Set(2)
	tt.Frame()
	if isThumb("Advanced") {
		t.Fatal("thumb jumped to the choice instead of animating")
	}
	tt.Advance(tabsIndicatorDuration + 20*time.Millisecond)
	tt.Frame()
	if !isThumb("Advanced") {
		t.Fatal("thumb did not reach the chosen tab")
	}
	if isThumb("General") {
		t.Fatal("thumb remained on the old tab")
	}
}

// TestTabsSegmentedHoverDoesNotChangeAppearance keeps the segmented look free of
// hover faces, as the underline variant is.
func TestTabsSegmentedHoverDoesNotChangeAppearance(t *testing.T) {
	for _, mode := range []bool{false, true} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(mode))
			Tabs(selected, TabsSegmented, "General", "Appearance")
		}, 400, 100)
		before := bytes.Clone(tt.Image().Pix)
		for _, label := range []string{"General", "Appearance"} {
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			if !bytes.Equal(before, tt.Image().Pix) {
				t.Fatalf("hover changed %s", label)
			}
		}
	}
}

func TestTabsEmpty(t *testing.T) {
	for _, variant := range []TabsVariant{TabsUnderline, TabsSegmented, TabsHighlight} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() { Tabs(selected, variant) }, 400, 100)
		tt.Frame()
	}
}

func TestTabsKeyboard(t *testing.T) {
	for _, variant := range []TabsVariant{TabsUnderline, TabsSegmented, TabsHighlight} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.LightPalette())
			Tabs(selected, variant, "General", "Appearance", "Advanced")
		}, 400, 100)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		if selected.Peek() != 1 {
			t.Errorf("variant=%v: Right chose %d, want 1", variant, selected.Peek())
		}
		tt.Key(0, ui.KeyLeft)
		if selected.Peek() != 0 {
			t.Errorf("variant=%v: Left chose %d, want 0", variant, selected.Peek())
		}
	}
}

// TestTabsHighlightBlock checks that the highlight block sits behind the chosen
// label and slides to a new choice instead of jumping there.
func TestTabsHighlightBlock(t *testing.T) {
	for _, dark := range []bool{false, true} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			Tabs(selected, TabsHighlight, "General", "Appearance", "Advanced")
		}, 400, 100)
		bg := tt.Image().RGBAAt(399, 99)
		filled := func(label string) bool {
			t.Helper()
			r, ok := tt.Find(label)
			if !ok {
				t.Fatalf("missing %s", label)
			}
			return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y-2)) != bg
		}
		if !filled("General") || filled("Advanced") {
			t.Fatalf("dark=%v: block not behind the chosen tab", dark)
		}
		selected.Set(2)
		tt.Frame()
		if filled("Advanced") {
			t.Fatal("block jumped to the choice instead of sliding")
		}
		tt.Advance(tabsIndicatorDuration + 20*time.Millisecond)
		tt.Frame()
		if !filled("Advanced") || filled("General") {
			t.Fatalf("dark=%v: block did not reach the chosen tab", dark)
		}
	}
}

// With Fill the tabs share the container's width equally and the thumb
// follows the chosen one.
func TestTabsFill(t *testing.T) {
	for _, variant := range []TabsVariant{TabsUnderline, TabsSegmented, TabsHighlight} {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				TabsWith(selected, TabsOptions{Variant: variant, Fill: true, Radius: 10},
					"One", "A much longer second label than the others", "3")
			})
		}, 300, 100)
		tt.Frame()
		listInfo, _ := tt.AccessByRole(ui.RoleTabList, "")
		list := listInfo.Bounds
		if list.W != 300 {
			t.Fatalf("variant=%v: list width %v, want 300", variant, list.W)
		}
		var tabs []ui.AccessInfo
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTab {
				tabs = append(tabs, a)
			}
		}
		if len(tabs) != 3 {
			t.Fatalf("variant=%v: %d tabs", variant, len(tabs))
		}
		inset := float32(0)
		if variant == TabsSegmented {
			inset = 2
		}
		gap := float32(4)
		if variant != TabsUnderline {
			gap = 2
		}
		want := (300 - 2*inset - 2*gap) / 3
		for _, a := range tabs {
			if d := a.Bounds.W - want; d < -1 || d > 1 {
				t.Errorf("variant=%v: tab width %v, want %v", variant, a.Bounds.W, want)
			}
		}
		if last := tabs[2].Bounds; last.X+last.W < 300-inset-1 {
			t.Errorf("variant=%v: tabs end at %v, short of 300", variant, last.X+last.W)
		}
		if variant != TabsSegmented {
			continue
		}
		selected.Set(2)
		tt.Frame()
		tt.Advance(tabsIndicatorDuration)
		tt.Frame()
		tt.Advance(tabsIndicatorDuration)
		tt.Frame()
		img := tt.Image()
		y := int(list.Y + list.H - 5)
		at := func(a ui.AccessInfo) color.RGBA { return img.RGBAAt(int(a.Bounds.X+a.Bounds.W/2), y) }
		trackAt := at(tabs[0])
		if at(tabs[2]) == trackAt {
			t.Errorf("thumb not under the chosen last tab")
		}
		if at(tabs[1]) != trackAt {
			t.Errorf("thumb still under the middle tab")
		}
	}
}

func TestTabsFillUntracked(t *testing.T) {
	tt := ui.NewTester(func() {
		TabsWith(ui.NewSignal(0), TabsOptions{Variant: TabsSegmented, Fill: true}, "A", "B")
	}, 200, 60)
	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
}
