package components

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// HighlightOptions tunes how HighlightedText marks matches.
type HighlightOptions struct {
	// All marks every occurrence of the query; by default only the first.
	All bool
	// CaseSensitive requires the query's letter case to match.
	CaseSensitive bool
	// Wrap lets the text wrap onto several lines instead of ending in an
	// ellipsis on one.
	Wrap bool
	// Color of the matched text. The zero value is the theme accent.
	Color s.Color
	// Weight of the matched text. Zero is 600.
	Weight s.Weight
}

// HighlightedText shows text with the occurrences of query emphasized, as in a
// filtered list, tree, picker or result row. The text takes the inherited
// font, size and color; matches are drawn in the accent color and a heavier
// weight. Surrounding whitespace in the query is ignored, and an empty query
// shows the text plain. Text and query may each be a string, or a function,
// signal or memo giving one, which the element follows.
func HighlightedText[T, Q badgeText](text T, query Q, options ...HighlightOptions) ui.Element {
	if len(options) > 1 {
		panic("components.HighlightedText: at most one options value")
	}
	var o HighlightOptions
	if len(options) == 1 {
		o = options[0]
	}
	if o.Weight == 0 {
		o.Weight = 600
	}
	label, q := badgeLabel(text), badgeLabel(query)
	type input struct{ text, query string }
	e := ui.RichText(func() {
		ui.DynamicOn(func() input { return input{label(), q()} }, func(in input) {
			at := 0
			for _, r := range MatchRanges(in.text, in.query, o.All, o.CaseSensitive) {
				if r[0] > at {
					ui.Text(in.text[at:r[0]])
				}
				ui.Text(in.text[r[0]:r[1]]).Style(s.FontWeight(o.Weight), themed(func(t *ui.Theme) s.Attr {
					if o.Color.IsSet() {
						return s.TextColor(o.Color)
					}
					return s.TextColor(t.Accent)
				}))
				at = r[1]
			}
			if at < len(in.text) || at == 0 {
				ui.Text(in.text[at:])
			}
		})
	})
	if o.Wrap {
		return e.Style(s.MinWidth(0))
	}
	return e.Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
}

// MatchRanges returns the byte ranges of text that match query, without
// overlap: every occurrence when all is set, otherwise the first. Letters are
// compared one rune at a time under Unicode simple case folding, so matching
// never splits a rune. Whitespace around the query is ignored; an empty query
// matches nothing.
func MatchRanges(text, query string, all, caseSensitive bool) [][2]int {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}
	var out [][2]int
	for i := 0; i < len(text); {
		n := matchAt(text[i:], query, caseSensitive)
		if n == 0 {
			_, size := utf8.DecodeRuneInString(text[i:])
			i += size
			continue
		}
		out = append(out, [2]int{i, i + n})
		if !all {
			break
		}
		i += n
	}
	return out
}

// matchAt returns the byte length of the prefix of text that matches query
// rune for rune, or 0.
func matchAt(text, query string, caseSensitive bool) int {
	n := 0
	for _, q := range query {
		t, size := utf8.DecodeRuneInString(text[n:])
		if size == 0 || !sameRune(t, q, caseSensitive) {
			return 0
		}
		n += size
	}
	return n
}

func sameRune(a, b rune, caseSensitive bool) bool {
	if a == b {
		return true
	}
	if caseSensitive {
		return false
	}
	for f := unicode.SimpleFold(a); f != a; f = unicode.SimpleFold(f) {
		if f == b {
			return true
		}
	}
	return false
}

// Snippet cuts the part of body around the first match of query: context runes
// on each side, trimmed to word boundaries where one is near, and marked with
// "…" where the body continues. Matching follows MatchRanges. ok is false when
// the query does not occur, with the whole body in before.
func Snippet(body, query string, context int) (before, match, after string, ok bool) {
	r := MatchRanges(body, query, false, false)
	if len(r) == 0 {
		return body, "", "", false
	}
	start, end := r[0][0], r[0][1]
	from, to := start, end
	for k := 0; k < context && from > 0; k++ {
		_, size := utf8.DecodeLastRuneInString(body[:from])
		from -= size
	}
	for k := 0; k < context && to < len(body); k++ {
		_, size := utf8.DecodeRuneInString(body[to:])
		to += size
	}
	if from > 0 {
		// Start at a word: after the first space of the cut, if one is inside.
		if i := strings.IndexFunc(body[from:start], unicode.IsSpace); i >= 0 {
			_, size := utf8.DecodeRuneInString(body[from+i:])
			from += i + size
		}
	}
	if to < len(body) {
		// End at a word: before the last space of the cut, if one is inside.
		if i := strings.LastIndexFunc(body[end:to], unicode.IsSpace); i >= 0 {
			to = end + i
		}
	}
	before = strings.TrimLeftFunc(body[from:start], unicode.IsSpace)
	after = strings.TrimRightFunc(body[end:to], unicode.IsSpace)
	if from > 0 {
		before = "…" + before
	}
	if to < len(body) {
		after += "…"
	}
	return before, body[start:end], after, true
}
