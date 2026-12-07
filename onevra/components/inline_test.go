package components

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestRichTextComposition(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{160, 480} {
			build := func(rich func(...ui.Span) ui.Element) *ui.Tester {
				return ui.NewTester(func() {
					c := ui.Current()
					c.SetTheme(theme.Palette(dark))
					rich(ui.Span{Text: "Hello ", Style: s.FontWeight(600)}, ui.Span{Text: "世界 ", Style: s.Of(s.TextColor(s.Palette.Accent), s.Underline(true))},
						ui.Span{Text: "italic ", Style: s.Of(s.Italic(true), s.Background(s.Palette.Surface))}).
						FontSize(18).Children(func() {
						Text("with ")
						Button("a link", ButtonLink)
						Text(" and wrapping text.")
					})
				}, width, 200)
			}
			got, want := build(RichText), build(ui.RichText)
			if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
				t.Fatal("inline composition differs from the text engine")
			}
		}
	}
}

func TestBadge(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for tone := BadgeNeutral; tone <= BadgeDanger; tone++ {
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				Badge("New", BadgeOptions{Tone: tone, Icon: lucide.Check()}).Label("status")
			}, 200, 100)
			r, ok := tt.Find("status")
			if !ok || r.W <= 0 || r.H <= 0 || r.W >= 200 || !tt.HasText("New") {
				t.Fatalf("missing badge: rect=%v found=%v texts=%v", r, ok, tt.Texts())
			}
		}
	}
}

func TestBadgeMorph(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		text := "9"
		tt := ui.NewTester(func() {
			Badge(text).Label("count")
		}, 300, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: reduce})
		tt.Frame()
		narrow, _ := tt.Find("count")
		text = "1,234 items"
		tt.Frame()
		during, _ := tt.Find("count")
		tt.Advance(time.Second)
		tt.Frame()
		wide, _ := tt.Find("count")
		if wide.W <= narrow.W || !tt.HasText(text) || tt.HasText("9") {
			t.Fatalf("settled badge: %v → %v, texts=%v", narrow, wide, tt.Texts())
		}
		if moving := during.W < wide.W; moving == reduce {
			t.Fatalf("reduce motion %v: width %v during, %v settled", reduce, during.W, wide.W)
		}
	}
}

func TestBreadcrumbsActivation(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		chosen, changes := -1, 0
		tt := ui.NewTester(func() {
			ui.Column().Disabled(disabled).Children(func() {
				b := Breadcrumbs([]string{"Home", "Library", "Current"}, &chosen)
				if b.Changed() {
					changes++
				}
			})
		}, 300, 100)
		for range 2 {
			if err := tt.Click("Home"); err != nil {
				t.Fatal(err)
			}
		}
		if disabled {
			if chosen != -1 || changes != 0 {
				t.Fatal("disabled navigation")
			}
		} else if chosen != 0 || changes != 2 {
			t.Fatalf("activation: %d/%d", chosen, changes)
		}
		if err := tt.Click("Current"); err != nil {
			t.Fatal(err)
		}
		if changes > 2 {
			t.Fatal("current item navigated")
		}
	}
}

func TestBreadcrumbsOverflow(t *testing.T) {
	items := []string{"Home"}
	for i := 1; i < 19; i++ {
		items = append(items, fmt.Sprintf("Level %d", i))
	}
	items = append(items, "Current")
	for _, width := range []int{400, 2400} {
		chosen, changes := -1, 0
		tt := ui.NewTester(func() {
			if Breadcrumbs(items, &chosen).Changed() {
				changes++
			}
		}, width, 100)
		_, more := tt.Find("Show hidden path")
		_, middle := tt.Find("Level 9")
		if width > 400 {
			if more || !middle {
				t.Fatal("wide path collapsed")
			}
			continue
		}
		_, home := tt.Find("Home")
		last, current := tt.Find("Current")
		_, nearest := tt.Find("Level 18")
		if !more || middle || !home || !current || !nearest || last.X+last.W > float32(width) {
			t.Fatalf("collapsed: more %v, middle %v, ends %v/%v, nearest %v, last %v", more, middle, home, current, nearest, last)
		}
		if err := tt.Click("Show hidden path"); err != nil {
			t.Fatal(err)
		}
		menu := tt.Menu()
		if len(menu) == 0 || menu[0] != "Level 1" || !slices.Contains(menu, "Level 9") || slices.Contains(menu, "Level 18") {
			t.Fatalf("menu %v", menu)
		}
		if err := tt.ChooseMenuItem("Level 9"); err != nil {
			t.Fatal(err)
		}
		if chosen != 9 || changes != 1 {
			t.Fatalf("chose %d/%d", chosen, changes)
		}
	}
}

func TestBreadcrumbsLayoutStable(t *testing.T) {
	var heights, widths []float32
	for _, items := range [][]string{{"Home"}, {"Home", "Current"}} {
		chosen := -1
		var h float32
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() {
				Breadcrumbs(items, &chosen).DrawOver(func(_ *ui.Painter, r ui.Rect) { h = r.H })
			})
		}, 300, 100)
		home, ok := tt.Find("Home")
		if !ok {
			t.Fatal("missing Home")
		}
		heights, widths = append(heights, h), append(widths, home.W)
	}
	// Matching padding places current and linked Home text identically; the
	// current item's heavier weight alone may widen its glyphs slightly.
	if d := widths[0] - widths[1]; heights[0] == 0 || heights[0] != heights[1] || d < -1 || d > 1 {
		t.Fatalf("heights %v, Home widths %v", heights, widths)
	}
}

func TestRatingInput(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		value, changes := 0, 0
		tt := ui.NewTester(func() {
			ui.Column().Disabled(disabled).Children(func() {
				r := Rating(&value, 5)
				r.Label("rating")
				if r.Changed() {
					changes++
				}
			})
		}, 300, 100)
		r, _ := tt.Find("rating")
		tt.ClickAt(r.X+10, r.Y+r.H/2)
		if !disabled && (value != 1 || changes != 1) {
			t.Fatalf("click: %d/%d", value, changes)
		}
		tt.ClickAt(r.X+10, r.Y+r.H/2)
		if value != 0 {
			t.Fatal("selected star did not clear")
		}
		tt.Key(0, ui.KeyEnd)
		if !disabled && value != 5 {
			t.Fatal("End")
		}
		tt.Key(0, ui.KeyRight)
		if !disabled && changes != 3 {
			t.Fatal("clamped change")
		}
		tt.Key(0, ui.KeyLeft)
		if !disabled && value != 4 {
			t.Fatal("Left")
		}
		tt.Key(0, ui.KeyHome)
		if value != 0 || disabled && changes != 0 {
			t.Fatal("Home or disabled input")
		}
	}
}

func TestRatingBounds(t *testing.T) {
	for _, maximum := range []int{-1, 0, 5} {
		value := 10
		ui.NewTester(func() {
			r := Rating(&value, maximum)
			if r.Changed() {
				t.Fatal("clamping reported user input")
			}
		}, 200, 100)
		if value != max(0, maximum) {
			t.Fatal("not clamped")
		}
	}
}

// Compare against independently composed drawing commands so omitting the
// selected outline or drawing it in the unselected color is a regression.
func TestRatingSelectedStroke(t *testing.T) {
	for _, dark := range []bool{false, true} {
		value := 1
		got := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			Rating(&value, 1)
		}, 100, 100)
		want := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			t := c.Theme()
			// TODO(mygo 1.0): .Size(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Rem(1.5)), s.Height(t.Rem(1.5))).Draw(func(p *ui.Painter, r ui.Rect) {
				path := ratingStar(r)
				p.FillPath(path, s.Palette.Warning)
				p.StrokePath(path, 1.2, s.Palette.Warning)
			})
		}, 100, 100)
		got.Move(90, 90)
		want.Move(90, 90)
		if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
			t.Fatal("selected stroke must match fill")
		}
	}
}
