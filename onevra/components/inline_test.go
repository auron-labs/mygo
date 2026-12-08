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
	spans := []ui.Span{{Text: "Hello ", Style: s.FontWeight(600)}, {Text: "世界 ", Style: s.Of(s.TextColor(s.Palette.Accent), s.Underline(true))},
		{Text: "italic ", Style: s.Of(s.Italic(true), s.Background(s.Palette.Surface))}}
	for _, dark := range []bool{false, true} {
		for _, width := range []float32{160, 480} {
			build := func(rich func() ui.Element) *ui.Tester {
				return ui.NewTester(func() {
					ui.Current().SetTheme(theme.Palette(dark))
					ui.RichText(func() {
						rich()
						Text("with ")
						Button("a link", ButtonLink)
						Text(" and wrapping text.")
					}).Style(s.FontSize(18))
				}, width, 200)
			}
			got := build(func() ui.Element { return RichText(spans...) })
			want := build(func() ui.Element { return ui.Spans(spans) })
			if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
				t.Fatal("inline composition differs from the text engine")
			}
			if !got.HasText("a link") || !got.HasText("Hello") {
				t.Fatalf("inline text missing: %v", got.Texts())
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
		text := ui.NewSignal("9")
		tt := ui.NewTester(func() {
			Badge(text).Label("count")
		}, 300, 100)
		tt.SetPreferences(ui.Preferences{ReduceMotion: reduce})
		tt.Frame()
		narrow, _ := tt.Find("count")
		text.Set("1,234 items")
		tt.Frame()
		during, _ := tt.Find("count")
		tt.Advance(time.Second)
		tt.Frame()
		wide, _ := tt.Find("count")
		if wide.W <= narrow.W || !tt.HasText(text.Peek()) || tt.HasText("9") {
			t.Fatalf("settled badge: %v → %v, texts=%v", narrow, wide, tt.Texts())
		}
		if moving := during.W < wide.W; moving == reduce {
			t.Fatalf("reduce motion %v: width %v during, %v settled", reduce, during.W, wide.W)
		}
	}
}

func TestBreadcrumbsActivation(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		chosen, changes := ui.NewSignal(-1), 0
		tt := ui.NewTester(func() {
			ui.Column().Disabled(disabled).Children(func() {
				Breadcrumbs([]string{"Home", "Library", "Current"}, chosen).OnChange(func() { changes++ })
			})
		}, 300, 100)
		tt.Frame()
		for range 2 {
			if err := tt.Click("Home"); err != nil {
				t.Fatal(err)
			}
		}
		if disabled {
			if chosen.Peek() != -1 || changes != 0 {
				t.Fatal("disabled navigation")
			}
		} else if chosen.Peek() != 0 || changes != 2 {
			t.Fatalf("activation: %d/%d", chosen.Peek(), changes)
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
	for _, width := range []float32{400, 2400} {
		chosen, changes := ui.NewSignal(-1), 0
		tt := ui.NewTester(func() {
			Breadcrumbs(items, chosen).OnChange(func() { changes++ })
		}, width, 100)
		tt.Frame()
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
		if !more || middle || !home || !current || !nearest || last.X+last.W > width {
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
		if chosen.Peek() != 9 || changes != 1 {
			t.Fatalf("chose %d/%d", chosen.Peek(), changes)
		}
	}
}

func TestBreadcrumbsLayoutStable(t *testing.T) {
	var heights, widths []float32
	for _, items := range [][]string{{"Home"}, {"Home", "Current"}} {
		chosen := ui.NewSignal(-1)
		var h float32
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Align(s.Start)).Children(func() {
				Breadcrumbs(items, chosen).DrawOver(func(_ *ui.Painter, r ui.Rect) { h = r.H })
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
		value, changes := ui.NewSignal(0), 0
		tt := ui.NewTester(func() {
			ui.Column().Disabled(disabled).Children(func() {
				Rating(value, 5).Label("rating").OnChange(func() { changes++ })
			})
		}, 300, 100)
		r, _ := tt.Find("rating")
		tt.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if !disabled && (value.Peek() != 1 || changes != 1) {
			t.Fatalf("click: %d/%d", value.Peek(), changes)
		}
		tt.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + r.H/2})
		if value.Peek() != 0 {
			t.Fatal("selected star did not clear")
		}
		tt.Key(0, ui.KeyEnd)
		if !disabled && value.Peek() != 5 {
			t.Fatal("End")
		}
		tt.Key(0, ui.KeyRight)
		if !disabled && changes != 3 {
			t.Fatal("clamped change")
		}
		tt.Key(0, ui.KeyLeft)
		if !disabled && value.Peek() != 4 {
			t.Fatal("Left")
		}
		tt.Key(0, ui.KeyHome)
		if value.Peek() != 0 || disabled && changes != 0 {
			t.Fatal("Home or disabled input")
		}
	}
}

func TestRatingBounds(t *testing.T) {
	for _, maximum := range []int{-1, 0, 5} {
		value, changes := ui.NewSignal(10), 0
		ui.NewTester(func() {
			Rating(value, maximum).OnChange(func() { changes++ })
		}, 200, 100)
		if changes != 0 {
			t.Fatal("clamping reported user input")
		}
		if value.Peek() != max(0, maximum) {
			t.Fatal("not clamped")
		}
	}
}

// Compare against independently composed drawing commands so omitting the
// selected outline or drawing it in the unselected color is a regression.
func TestRatingSelectedStroke(t *testing.T) {
	for _, dark := range []bool{false, true} {
		got := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			Rating(ui.NewSignal(1), 1)
		}, 100, 100)
		want := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.Palette(dark))
			t := c.Theme()
			ui.Box().Style(s.Width(t.Rem(1.5)), s.Height(t.Rem(1.5))).Draw(func(p *ui.Painter, r ui.Rect) {
				path := ratingStar(r)
				p.FillPath(path, s.Palette.Warning)
				p.StrokePath(path, 1.2, s.Palette.Warning)
			})
		}, 100, 100)
		got.MoveTo(ui.Point{X: 90, Y: 90})
		want.MoveTo(ui.Point{X: 90, Y: 90})
		if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
			t.Fatal("selected stroke must match fill")
		}
	}
}
