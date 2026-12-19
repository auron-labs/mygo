package components

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestClassifyLogLine(t *testing.T) {
	for text, want := range map[string]LogLevel{
		"ERROR: boom": LogError, "panic: nil": LogError, "::error file=a": LogError, "❌ failed": LogError,
		"Warning: slow": LogWarning, "WARN disk": LogWarning, "::warning::x": LogWarning,
		"listening on :80": LogDefault,
	} {
		if got := ClassifyLogLine(text); got != want {
			t.Errorf("ClassifyLogLine(%q) = %d, want %d", text, got, want)
		}
	}
}

func newLogLines(l []LogLine) *ui.Signal[[]LogLine] {
	return ui.NewSignalFunc(l, func(a, b []LogLine) bool { return false })
}

func logLines(n int) []LogLine {
	lines := make([]LogLine, n)
	for i := range lines {
		lines[i] = LogLine{Text: fmt.Sprintf("line %d", i)}
	}
	return lines
}

func TestLogViewEmptyAndCopyAll(t *testing.T) {
	lines := newLogLines(nil)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		LogView(LogViewOptions{Lines: lines.Get, Header: true, Title: "Build"})
	}, 400, 300)
	if _, ok := tt.Find("No output"); !ok {
		t.Fatal("empty view does not say so")
	}
	lines.Set([]LogLine{{Text: "a"}, {Text: "b", Time: "10:00"}})
	tt.Advance(time.Second)
	if _, ok := tt.Find("No output"); ok {
		t.Fatal("empty text stays with lines")
	}
	if err := tt.Click("Copy all"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "a\nb" {
		t.Fatalf("clipboard = %q", got)
	}
}

func TestLogViewFollow(t *testing.T) {
	lines := newLogLines(logLines(100))
	follow := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.DarkPalette())
		LogView(LogViewOptions{Lines: lines.Get, Follow: follow, Header: true})
	}, 400, 300)
	tt.Advance(time.Second)
	if _, ok := tt.Find("line 99"); !ok {
		t.Fatal("end not shown")
	}
	tt.Scroll(ui.Point{X: 200, Y: 150}, 0, -2000)
	tt.Advance(time.Second)
	if follow.Peek() {
		t.Fatal("scrolling away did not stop following")
	}
	lines.Set(logLines(101))
	tt.Advance(time.Second)
	if _, ok := tt.Find("line 100"); ok {
		t.Fatal("view followed the end after scrolling away")
	}
	follow.Set(true)
	tt.Advance(time.Second)
	if _, ok := tt.Find("line 100"); !ok {
		t.Fatal("follow did not return to the end")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestLogViewSizesToContent(t *testing.T) {
	lines := newLogLines(logLines(2))
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		ui.Column().Children(func() {
			LogView(LogViewOptions{Lines: lines.Get, MaxHeight: 100})
			ui.Text("below")
		})
	}, 400, 400)
	short, _ := tt.Find("below")
	lines.Set(logLines(200))
	tt.Advance(time.Second)
	long, _ := tt.Find("below")
	if long.Y <= short.Y || long.Y > 110 {
		t.Fatalf("below at %v then %v, want growth up to MaxHeight 100", short.Y, long.Y)
	}
}

func TestLogViewFollowsLinesAtTheirIndex(t *testing.T) {
	lines := ui.NewSignalFunc([]LogLine{{Text: "one"}, {Text: "two"}}, slices.Equal)
	tt := ui.NewTester(func() {
		LogView(LogViewOptions{Lines: lines.Get})
	}, 300, 200)
	// A capped log drops its oldest line as a new one arrives.
	lines.Set([]LogLine{{Text: "two"}, {Text: "three"}})
	tt.Advance(time.Second)
	if tt.HasText("one") || !tt.HasText("two") || !tt.HasText("three") {
		t.Fatalf("log shows %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
