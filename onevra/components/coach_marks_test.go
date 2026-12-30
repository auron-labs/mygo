package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// coachTester shows a tour of three steps: a button at the top left, one far
// down a scroll view, and one without a target.
func coachTester(open *ui.Signal[bool], finished *[]bool, clicks *int) *ui.Tester {
	return ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		var first, deep ui.Element
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start)).Children(func() {
			Button("Create", ButtonSecondary).OnClick(func() { *clicks++ }).Ref(&first)
			ui.ScrollView().Style(s.Height(300), s.Width(s.Fill), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Height(900), s.NoShrink(true))
				Button("Export", ButtonSecondary).Ref(&deep)
			})
		})
		CoachMarks(open, []CoachStep{
			{Target: func() ui.Element { return first }, Title: "Make one", Text: "Starts a project."},
			{Target: func() ui.Element { return deep }, Title: "Take it out", Side: ui.SideTop},
			{Title: "That is all"},
		}, CoachMarksOptions{OnFinish: func(done bool) { *finished = append(*finished, done) }})
	}, 700, 500)
}

func TestCoachMarksWalksThroughItsSteps(t *testing.T) {
	open := ui.NewSignal(false)
	var finished []bool
	var clicks int
	tt := coachTester(open, &finished, &clicks)
	if tt.HasText("Make one") {
		t.Fatal("shows while closed")
	}
	open.Set(true)
	tt.Advance(2 * time.Second)
	target, _ := tt.Find("Create")
	tip, ok := tt.Find("Make one")
	if !ok || tip.Y < target.Y+target.H {
		t.Fatalf("tip %+v is not below its target %+v", tip, target)
	}
	if !tt.HasText("1 of 3") || tt.HasText("Back") {
		t.Fatalf("first step: %q", tt.Texts())
	}
	// The spotlight keeps the target's surroundings lit and dims the rest.
	img := tt.Image()
	lit, dimmed := img.RGBAAt(int(target.X+target.W)+3, int(target.Y+target.H/2)), img.RGBAAt(690, 10)
	if int(lit.R) < int(dimmed.R)+60 {
		t.Fatalf("beside the target %v, away from it %v", lit, dimmed)
	}
	tt.ClickAt(ui.Point{X: target.X + target.W/2, Y: target.Y + target.H/2})
	if clicks != 0 || !open.Peek() {
		t.Fatal("the window under the tour took a press")
	}
	// Tab goes round the tip's buttons, never to the window under it.
	for _, want := range []string{"Skip", "Next", "Skip", "Next"} {
		if tt.Key(0, ui.KeyTab); !tt.Focused(want) {
			t.Fatalf("Tab did not go to %s", want)
		}
	}
	// Next has the focus, and keeps it from step to step.
	tt.Key(0, ui.KeyEnter)
	tt.Advance(2 * time.Second)
	target, _ = tt.Find("Export")
	tip, ok = tt.Find("Take it out")
	if !ok || target.Y+target.H > 500 || tip.Y > target.Y {
		t.Fatalf("second step: tip %+v, target %+v", tip, target)
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Make one") {
		t.Fatalf("back: %q", tt.Texts())
	}
	for range 2 {
		tt.Key(0, ui.KeyEnter)
		tt.Advance(2 * time.Second)
	}
	if !tt.HasText("That is all") || tt.HasText("Skip") {
		t.Fatalf("last step: %q", tt.Texts())
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if open.Peek() || len(finished) != 1 || !finished[0] || tt.HasText("That is all") {
		t.Fatalf("open %v, finished %v", open.Peek(), finished)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestCoachMarksSkipsAndStartsOver(t *testing.T) {
	open := ui.NewSignal(true)
	var finished []bool
	var clicks int
	tt := coachTester(open, &finished, &clicks)
	tt.Advance(time.Second)
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if open.Peek() || len(finished) != 1 || finished[0] {
		t.Fatalf("Escape: open %v, finished %v", open.Peek(), finished)
	}
	open.Set(true)
	tt.Advance(time.Second)
	if !tt.HasText("Make one") {
		t.Fatalf("reopened: %q", tt.Texts())
	}
}

// The spotlight stays on a target that moves as the window resizes.
func TestCoachMarksFollowsItsTarget(t *testing.T) {
	var target ui.Element
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() { Button("Profile", ButtonSecondary).Ref(&target) })
		CoachMarks(ui.NewSignal(true), []CoachStep{{Target: func() ui.Element { return target }, Title: "You"}}, CoachMarksOptions{})
	}, 900, 400)
	tt.Advance(2 * time.Second)
	before, _ := tt.Find("You")
	tt.Resize(500, 400)
	tt.Advance(2 * time.Second)
	after, ok := tt.Find("You")
	if !ok || after.X > before.X-300 || after.X < 0 {
		t.Fatalf("tip went from %+v to %+v", before, after)
	}
}
