package components

import (
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestTagInput(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tags := ui.NewSignalFunc([]string{"design", "motion"}, slices.Equal)
		changes := 0
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(theme.Palette(dark))
			ui.Column().Style(s.Gap(8), s.Padding(8)).Children(func() {
				TagInput(tags).Label("Topics").Placeholder("Add a topic").OnChange(func() { changes++ }).Style(s.Width(300))
				Button("Outside", ButtonOutline)
			})
		}, 400, 200)
		want := func(expected ...string) {
			t.Helper()
			tt.Frame()
			if got := tags.Peek(); !slices.Equal(got, expected) {
				t.Fatalf("tags %q, want %q", got, expected)
			}
		}
		draft := func() string {
			info, _ := tt.AccessNamed("Topics")
			return info.Value
		}
		// picked returns the tag the ring settles on, "" for none.
		picked := func() string {
			t.Helper()
			tt.Advance(time.Second)
			for _, tag := range tags.Peek() {
				label, labelFound := tt.Find(tag)
				button, buttonFound := tt.Find("Remove " + tag)
				if !labelFound || !buttonFound {
					t.Fatalf("tag %q is missing", tag)
				}
				// Scan only the pill's edges, beyond its text and button, so
				// neither a text caret on the same row nor glyphs' tinted
				// edges (ClearType's on Windows) pass for the ring.
				accent, y, end := theme.Palette(dark).Accent, button.Y+button.H/2, button.X+button.W
				left, _ := accentSpan(tt, accent, y, int(label.X)-12, int(label.X))
				_, right := accentSpan(tt, accent, y, int(end), int(end)+9)
				if left < 0 && right < 0 {
					continue
				}
				if left < label.X-12 || left > label.X-8 || right < button.X+button.W || right > button.X+button.W+8 {
					t.Fatalf("ring spans %v-%v around the picked tag %v and its button %v", left, right, label, button)
				}
				return tag
			}
			return ""
		}
		if err := tt.Click("Topics"); err != nil {
			t.Fatal(err)
		}
		tt.Type("tokens")
		tt.Key(0, ui.KeyEnter)
		want("design", "motion", "tokens")
		if changes != 1 || draft() != "" {
			t.Fatalf("Enter: changes %d, draft %q", changes, draft())
		}

		// A duplicate keeps the draft for correction.
		tt.Type("Design")
		tt.Key(0, ui.KeyEnter)
		want("design", "motion", "tokens")
		if draft() != "Design" {
			t.Fatalf("duplicate: draft %q", draft())
		}
		tt.Key(textShortcutModifier(), ui.KeyA)
		tt.Key(0, ui.KeyBackspace)

		// Commas add each part, as typed or pasted.
		tt.Type("a, b,c")
		want("design", "motion", "tokens", "a", "b")
		if draft() != "c" {
			t.Fatalf("comma draft %q", draft())
		}

		// Backspace edits the draft, then picks the last tag, then removes it.
		tt.Key(0, ui.KeyBackspace)
		tt.Key(0, ui.KeyBackspace)
		want("design", "motion", "tokens", "a", "b")
		if got := picked(); got != "b" {
			t.Fatalf("picked %q", got)
		}
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, ui.KeyLeft)
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if got := picked(); got != "a" {
			t.Fatalf("arrows picked %q", got)
		}
		tt.Key(0, ui.KeyDelete)
		want("design", "motion", "tokens", "b")
		tt.Key(0, ui.KeyBackspace)
		tt.Key(0, ui.KeyEscape)
		tt.Key(0, ui.KeyBackspace)
		want("design", "motion", "tokens", "b")
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if got := picked(); got != "" {
			t.Fatalf("Right past the last tag kept %q", got)
		}

		// Typing clears a pick; leaving the field commits the draft.
		tt.Key(0, ui.KeyBackspace)
		tt.Type("x")
		tt.Frame()
		if got := picked(); got != "" {
			t.Fatalf("typing kept the pick %q", got)
		}
		if err := tt.Click("Outside"); err != nil {
			t.Fatal(err)
		}
		want("design", "motion", "tokens", "b", "x")

		// Clicking a tag picks it in the field, and clicking again clears it.
		if err := tt.Click("tokens"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if got := picked(); got != "tokens" || !tt.Focused("Topics") {
			t.Fatalf("click picked %q", got)
		}
		if err := tt.Click("tokens"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if got := picked(); got != "" {
			t.Fatalf("second click kept %q", got)
		}

		// The remove button removes its tag and returns focus to the field.
		if err := tt.Click("Remove motion"); err != nil {
			t.Fatal(err)
		}
		want("design", "tokens", "b", "x")
		if !tt.Focused("Topics") {
			t.Fatal("remove did not focus the field")
		}
		announced := tt.Announcements()
		for _, text := range []string{"Added tokens", "design is already added", "b selected. Press Backspace to remove it.", "Removed motion"} {
			if !slices.Contains(announced, text) {
				t.Fatalf("missing announcement %q in %q", text, announced)
			}
		}
	}
}

func TestTagInputHeight(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"one"}, slices.Equal)
	var field *TagInputControl
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.Palette(false))
		ui.Column().Style(s.Gap(8), s.Padding(8)).Children(func() {
			TextBox(ui.NewSignal(""), TextBoxOptions{}).Label("Box").Style(s.Width(240))
			field = TagInput(tags).Label("Tags")
			field.Style(s.Width(240))
		})
	}, 300, 300)
	tt.Frame()
	box, _ := tt.Find("Box")
	if single := field.LayoutBounds().H; single != box.H {
		t.Fatalf("one row is %v high, TextBox %v", single, box.H)
	}
	single := field.LayoutBounds().H
	tags.Set([]string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta"})
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if h := field.LayoutBounds().H; h <= single {
		t.Fatalf("wrapped field kept height %v", h)
	}
}

// accentSpan returns the outermost columns on row y drawn close to accent,
// where the pick ring's border crosses it.
func accentSpan(tt *ui.Tester, accent s.Color, y float32, start, end int) (left, right float32) {
	img := tt.Image()
	left, right = -1, -1
	r, g, b := accent.R, accent.G, accent.B
	for x := start; x < end; x++ {
		p := img.RGBAAt(x, int(y))
		d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
		if d(p.R, r)+d(p.G, g)+d(p.B, b) < 60 {
			if left < 0 {
				left = float32(x)
			}
			right = float32(x)
		}
	}
	return left, right
}
