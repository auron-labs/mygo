package components

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func newCarouselState() *CarouselState {
	return &CarouselState{Index: ui.NewSignal(0), Playing: ui.NewSignal(false)}
}

func carouselTester(state *CarouselState, options CarouselOptions, changes *int) *ui.Tester {
	options.Label = "Suites"
	if options.Count == 0 {
		options.Count = 5
	}
	options.Slide = func(i int) {
		ui.Box().Style(s.Width(s.Fill), s.Height(120)).Label(fmt.Sprintf("slide %d", i))
	}
	return ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.Palette(false))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Carousel(state, options).OnChange(func() {
				if changes != nil {
					*changes++
				}
			})
		})
	}, 600, 400)
}

func settleCarousel(tt *ui.Tester) {
	for range 4 {
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
	}
}

// centered reports whether slide i rests in the middle of the 600-DIP view.
func centered(tt *ui.Tester, i int) bool {
	r, ok := tt.Find(fmt.Sprintf("slide %d", i))
	return ok && math.Abs(float64(r.X+r.W/2-300)) < 1
}

func TestCarouselCentersTheActiveSlide(t *testing.T) {
	state := newCarouselState()
	tt := carouselTester(state, CarouselOptions{}, nil)
	settleCarousel(tt)
	first, _ := tt.Find("slide 0")
	if !centered(tt, 0) || first.W != 340 {
		t.Fatalf("first slide not centered at its widest: %+v", first)
	}
	// The neighbor peeks in, shrunk around its own center one step away.
	next, _ := tt.Find("slide 1")
	// It shows clipped by the view's edge, from its left at a tenth smaller.
	if math.Abs(float64(next.X-(300+356-340*.9/2))) > 1 || next.W >= first.W {
		t.Fatalf("neighbor not a smaller slide one step right: %+v", next)
	}
	// Slides take at most 80% of a narrow carousel.
	tt.Resize(300, 400)
	settleCarousel(tt)
	if r, _ := tt.Find("slide 0"); r.W != 240 || math.Abs(float64(r.X+r.W/2-150)) > 1 {
		t.Fatalf("narrow carousel slide: %+v", r)
	}
}

func TestCarouselArrowsMoveAndAnnounce(t *testing.T) {
	state := newCarouselState()
	changes := 0
	tt := carouselTester(state, CarouselOptions{}, &changes)
	settleCarousel(tt)
	if err := tt.Click("Next slide"); err != nil {
		t.Fatal(err)
	}
	settleCarousel(tt)
	if state.Index.Peek() != 1 || changes != 1 || !centered(tt, 1) {
		t.Fatalf("next: index %d, %d changes, centered %v", state.Index.Peek(), changes, centered(tt, 1))
	}
	if !slices.Contains(tt.Announcements(), "2 of 5") {
		t.Fatalf("announcements %q", tt.Announcements())
	}
	if err := tt.Click("Previous slide"); err != nil {
		t.Fatal(err)
	}
	// The previous arrow stays at the first slide, doing nothing.
	_ = tt.Click("Previous slide")
	settleCarousel(tt)
	if state.Index.Peek() != 0 || !centered(tt, 0) {
		t.Fatalf("previous: index %d", state.Index.Peek())
	}
	// The indicators are tabs after the slide area.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	settleCarousel(tt)
	if state.Index.Peek() != 4 || !centered(tt, 4) {
		t.Fatalf("indicator: index %d", state.Index.Peek())
	}
}

func TestCarouselFollowsTheApplication(t *testing.T) {
	state := newCarouselState()
	changes := 0
	tt := carouselTester(state, CarouselOptions{}, &changes)
	settleCarousel(tt)
	state.Index.Set(4)
	settleCarousel(tt)
	if !centered(tt, 4) || changes != 0 {
		t.Fatalf("application index: centered %v, %d changes", centered(tt, 4), changes)
	}
	state.Index.Set(9)
	tt.Frame()
	if state.Index.Peek() != 4 {
		t.Fatalf("index not held within the slides: %d", state.Index.Peek())
	}
}

func TestCarouselDragging(t *testing.T) {
	state := newCarouselState()
	tt := carouselTester(state, CarouselOptions{}, nil)
	settleCarousel(tt)
	drag := func(from, to float32, steps int, per time.Duration) {
		tt.MoveTo(ui.Point{X: from, Y: 60})
		tt.Press(ui.Point{X: from, Y: 60}, 0)
		for i := 1; i <= steps; i++ {
			tt.Advance(per)
			tt.MoveTo(ui.Point{X: from + (to-from)*float32(i)/float32(steps), Y: 60})
		}
		// Held still before letting go: no flick.
		if per > 0 {
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
		}
		tt.Release(ui.Point{X: to, Y: 60})
		settleCarousel(tt)
	}
	// A slow drag short of half a step settles back.
	drag(400, 300, 10, 30*time.Millisecond)
	if state.Index.Peek() != 0 || !centered(tt, 0) {
		t.Fatalf("short drag moved to %d", state.Index.Peek())
	}
	// Past half a step, it moves on.
	drag(500, 250, 10, 30*time.Millisecond)
	if state.Index.Peek() != 1 || !centered(tt, 1) {
		t.Fatalf("long drag rests on %d", state.Index.Peek())
	}
	// A quick flick moves a slide however short.
	tt.MoveTo(ui.Point{X: 400, Y: 60})
	tt.Press(ui.Point{X: 400, Y: 60}, 0)
	for i := 1; i <= 4; i++ {
		tt.Advance(8 * time.Millisecond)
		tt.MoveTo(ui.Point{X: 400 - float32(i)*15, Y: 60})
	}
	tt.Release(ui.Point{X: 340, Y: 60})
	settleCarousel(tt)
	if state.Index.Peek() != 2 {
		t.Fatalf("flick rests on %d", state.Index.Peek())
	}
	// A click on a neighbor centers it.
	tt.ClickAt(ui.Point{X: 80, Y: 60})
	settleCarousel(tt)
	if state.Index.Peek() != 1 || !centered(tt, 1) {
		t.Fatalf("clicked neighbor: %d", state.Index.Peek())
	}
}

func TestCarouselSwipe(t *testing.T) {
	state := newCarouselState()
	tt := carouselTester(state, CarouselOptions{}, nil)
	settleCarousel(tt)
	for range 10 {
		tt.Advance(10 * time.Millisecond)
		tt.Scroll(ui.Point{X: 300, Y: 60}, 25, 0)
	}
	settleCarousel(tt)
	if state.Index.Peek() != 1 || !centered(tt, 1) {
		t.Fatalf("swipe rests on %d", state.Index.Peek())
	}
	// A vertical scroll leaves the slides alone.
	tt.Scroll(ui.Point{X: 300, Y: 60}, 0, 200)
	settleCarousel(tt)
	if state.Index.Peek() != 1 {
		t.Fatalf("vertical scroll moved to %d", state.Index.Peek())
	}
}

func TestCarouselKeyboard(t *testing.T) {
	state := newCarouselState()
	tt := carouselTester(state, CarouselOptions{}, nil)
	settleCarousel(tt)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Slides") {
		t.Fatal("Tab does not focus the slide area")
	}
	tt.Key(0, ui.KeyRight)
	if state.Index.Peek() != 1 {
		t.Fatalf("right arrow: %d", state.Index.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if state.Index.Peek() != 4 {
		t.Fatalf("End: %d", state.Index.Peek())
	}
	tt.Key(0, ui.KeyHome)
	settleCarousel(tt)
	if state.Index.Peek() != 0 || !centered(tt, 0) {
		t.Fatalf("Home: %d", state.Index.Peek())
	}
}

func TestCarouselRotation(t *testing.T) {
	state := newCarouselState()
	state.Playing.Set(true)
	tt := carouselTester(state, CarouselOptions{Count: 3, Interval: time.Second}, nil)
	tt.Frame()
	run := tt.Advance
	run(1100 * time.Millisecond)
	if state.Index.Peek() != 1 {
		t.Fatalf("rotation after an interval: %d", state.Index.Peek())
	}
	// Hovering holds the slide.
	tt.MoveTo(ui.Point{X: 300, Y: 60})
	run(1500 * time.Millisecond)
	if state.Index.Peek() != 1 {
		t.Fatalf("rotated while hovered: %d", state.Index.Peek())
	}
	tt.MoveTo(ui.Point{X: 300, Y: 390})
	run(2100 * time.Millisecond)
	if state.Index.Peek() != 0 {
		t.Fatalf("rotation wraps to the first slide: %d", state.Index.Peek())
	}
	if err := tt.Click("Pause slide rotation"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 300, Y: 390})
	run(2 * time.Second)
	if state.Playing.Peek() || state.Index.Peek() != 0 {
		t.Fatalf("paused: playing %v, index %d", state.Playing.Peek(), state.Index.Peek())
	}
	if _, ok := tt.Find("Start slide rotation"); !ok {
		t.Fatal("no play control while paused")
	}
	// Reduced Motion leaves out rotation.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if _, ok := tt.Find("Start slide rotation"); ok {
		t.Fatal("play control shown with Reduced Motion")
	}
}

func TestCarouselSingleSlide(t *testing.T) {
	state := newCarouselState()
	tt := carouselTester(state, CarouselOptions{Count: 1, Interval: time.Second}, nil)
	settleCarousel(tt)
	if !centered(tt, 0) {
		t.Fatal("single slide not centered")
	}
	for _, name := range []string{"Next slide", "Start slide rotation", "Choose a slide"} {
		if _, ok := tt.Find(name); ok {
			t.Fatalf("single slide shows %q", name)
		}
	}
}

func TestCarouselReadsNothingWhileBuilding(t *testing.T) {
	tt := carouselTester(newCarouselState(), CarouselOptions{Interval: time.Second}, nil)
	settleCarousel(tt)
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
