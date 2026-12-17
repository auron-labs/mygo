package components

import (
	"reflect"
	"strings"
	"testing"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func TestMatchRanges(t *testing.T) {
	for _, c := range []struct {
		name, text, query string
		all, cs           bool
		want              [][2]int
	}{
		{"first only", "Foo foo FOO", "foo", false, false, [][2]int{{0, 3}}},
		{"all", "Foo foo FOO", "foo", true, false, [][2]int{{0, 3}, {4, 7}, {8, 11}}},
		{"case sensitive", "Foo foo FOO", "foo", true, true, [][2]int{{4, 7}}},
		{"no overlap", "aaaa", "aa", true, false, [][2]int{{0, 2}, {2, 4}}},
		{"empty query", "abc", "  ", true, false, nil},
		{"trimmed query", "a b", " b ", false, false, [][2]int{{2, 3}}},
		{"folding changes byte length", "İstanbul ǅ ß", "stanbul", true, false, [][2]int{{2, 9}}},
		{"multibyte offsets", "ÀBC straße", "STRASSE", true, false, nil},
		{"multibyte match", "ÀBC àbc", "àbc", true, false, [][2]int{{0, 4}, {5, 9}}},
		{"kelvin sign", "\u212a k", "k", true, false, [][2]int{{0, 3}, {4, 5}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := MatchRanges(c.text, c.query, c.all, c.cs)
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("MatchRanges(%q, %q) = %v, want %v", c.text, c.query, got, c.want)
			}
			for _, r := range got {
				_ = c.text[r[0]:r[1]]
			}
		})
	}
}

func TestSnippet(t *testing.T) {
	body := "The quick brown fox jumps over the lazy dog and keeps running far away"
	before, match, after, ok := Snippet(body, "LAZY", 12)
	if !ok || match != "lazy" {
		t.Fatalf("Snippet = %q %q %q %v", before, match, after, ok)
	}
	if !strings.HasPrefix(before, "…") || !strings.HasSuffix(after, "…") {
		t.Fatalf("cut ends are not marked: %q %q", before, after)
	}
	if before != "…over the " || after != " dog and…" {
		t.Fatalf("window: %q %q", before, after)
	}

	before, match, after, ok = Snippet("short lazy text", "lazy", 40)
	if !ok || before != "short " || match != "lazy" || after != " text" {
		t.Fatalf("whole body fits: %q %q %q", before, match, after)
	}

	before, _, _, ok = Snippet("nothing here", "zzz", 5)
	if ok || before != "nothing here" {
		t.Fatalf("no match: %q %v", before, ok)
	}

	before, match, after, ok = Snippet("日本語のテキストを検索します", "テキスト", 2)
	if !ok || match != "テキスト" || before != "…語の" || after != "を検…" {
		t.Fatalf("multibyte cut: %q %q %q", before, match, after)
	}
}

func TestHighlightedTextFollowsItsInputs(t *testing.T) {
	query := ui.NewSignal("bar")
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		HighlightedText("foo bar baz bar", query, HighlightOptions{All: true})
	}, 300, 60)
	if got := strings.Join(tt.Texts(), ""); got != "foo bar baz bar" {
		t.Fatalf("shows %q", tt.Texts())
	}
	if !tt.HasText("bar") {
		t.Fatalf("match not shown apart: %q", tt.Texts())
	}
	query.Set("")
	if !tt.HasText("foo bar baz bar") {
		t.Fatalf("empty query shows %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestHighlightedTextTakesFunctions(t *testing.T) {
	tt := ui.NewTester(func() {
		HighlightedText(func() string { return "İstanbul" }, "stan")
	}, 300, 60)
	if got := strings.Join(tt.Texts(), ""); got != "İstanbul" {
		t.Fatalf("shows %q", tt.Texts())
	}
}
