package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func snippetTester(build func()) *ui.Tester {
	return ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(8)).Children(build)
	}, 420, 160)
}

func TestCopyButtonCopiesAndReverts(t *testing.T) {
	var got []string
	tt := snippetTester(func() {
		CopyButton(func() string { return "hello" }, CopyButtonOptions{
			For: time.Second, OnCopy: func(text string) { got = append(got, text) },
		})
	})
	if _, ok := tt.Find("Copy"); !ok {
		t.Fatal("no Copy button")
	}
	tt.Click("Copy")
	if len(got) != 1 || got[0] != "hello" {
		t.Fatalf("copied %q", got)
	}
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("button does not say it copied")
	}
	tt.Advance(500 * time.Millisecond)
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("reverted early")
	}
	tt.Advance(600 * time.Millisecond)
	if _, ok := tt.Find("Copy"); !ok {
		t.Fatal("did not revert")
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestCopyButtonWritesClipboard(t *testing.T) {
	tt := snippetTester(func() { CopyButton(func() string { return "from clipboard" }) })
	tt.Click("Copy")
	if got := tt.Clipboard(); got != "from clipboard" {
		t.Fatalf("clipboard %q", got)
	}
	tt.Advance(time.Second)
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("default hold is shorter than a second")
	}
	tt.Advance(time.Second)
	if _, ok := tt.Find("Copy"); !ok {
		t.Fatal("did not revert")
	}
}

func TestCopyButtonRestartsHold(t *testing.T) {
	tt := snippetTester(func() {
		CopyButton(func() string { return "x" }, CopyButtonOptions{For: time.Second, OnCopy: func(string) {}})
	})
	tt.Click("Copy")
	tt.Advance(800 * time.Millisecond)
	tt.Click("Copied")
	tt.Advance(800 * time.Millisecond)
	if _, ok := tt.Find("Copied"); !ok {
		t.Fatal("first click's timer reverted the second")
	}
	tt.Advance(300 * time.Millisecond)
	if _, ok := tt.Find("Copy"); !ok {
		t.Fatal("did not revert")
	}
}

func TestCodeSnippetCopiesPlainText(t *testing.T) {
	var got string
	tt := snippetTester(func() {
		CodeSnippet([]SnippetPart{{Text: "brew install "}, {Text: "<package>", Placeholder: true}},
			SnippetOptions{Prefix: "$ ", Copy: CopyButtonOptions{OnCopy: func(text string) { got = text }}})
	})
	tt.Click("Copy")
	if got != "brew install <package>" {
		t.Fatalf("copied %q", got)
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestCodeSnippetWrapGrowsTaller(t *testing.T) {
	long := "go run ./cmd/tool --flag=value --another-flag=another-value --third-flag=third-value --fourth"
	height := func(wrap bool) float32 {
		var box ui.Element
		tt := snippetTester(func() {
			box = CodeSnippetText(long, SnippetOptions{Wrap: wrap})
			box.Label("snippet")
		})
		r, ok := tt.Find("snippet")
		if !ok {
			t.Fatal("no snippet")
		}
		return r.H
	}
	if one, many := height(false), height(true); many <= one {
		t.Fatalf("wrapped %v is not taller than single line %v", many, one)
	}
}
