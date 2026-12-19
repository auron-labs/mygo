package text

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// streamed returns the text of a reply streamed in steps of about 40
// characters, up to about n: prose with punctuation, numbers, and a long
// word now and then.
func streamed(n int) []string {
	words := strings.Fields("The quick brown fox jumps over the lazy dog, and then (as it happens) some 42 more words follow: wrapping, re-wrapping and streaming text into a panel. Internationalization isn't hard; it's merely tedious!")
	var b strings.Builder
	var steps []string
	for i := 0; b.Len() < n; i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(words[i%len(words)])
		if b.Len()-len(lastOf(steps)) >= 40 {
			steps = append(steps, b.String())
		}
	}
	return steps
}

func lastOf(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[len(s)-1]
}

// BenchmarkLayoutGrowing lays a paragraph out as it grows by about 40
// characters a step up to about 20,000, at a fixed width, into a layout of
// its own (LayoutInto), as a text streaming into a panel does each frame:
// one op is the whole stream.
func BenchmarkLayoutGrowing(b *testing.B) {
	steps := streamed(20000)
	s := Shared()
	b.ReportAllocs()
	for b.Loop() {
		var l Layout
		for _, t := range steps {
			s.LayoutInto(&l, Params{Text: t, Style: Style{Size: 14}, Width: 420, KeepSpaces: true})
		}
	}
}

// A text growing at its end, laid out again into its layout, lays out as
// it does anew, its lines before its end kept as they were.
func TestLayoutGrowing(t *testing.T) {
	long := "https://example.com/a/very/long/path/that/does/not/fit/on/one/line/at/all?q=1"
	cases := []struct {
		name  string
		steps []string
		p     Params
		kept  bool // whether lines are kept from step to step
	}{
		{"prose", streamed(3000), Params{Width: 300}, true},
		{"kept spaces", streamed(3000), Params{Width: 300, KeepSpaces: true}, true},
		{"centered", streamed(2000), Params{Width: 260, Align: Center}, true},
		{"justified", streamed(2000), Params{Width: 260, Justify: true}, true},
		{"indented", streamed(2000), Params{Width: 260, Indent: 30}, true},
		{"whole words", grow("lorem ipsum "+long+" dolor sit amet ", 2000, 7), Params{Width: 200, NoBreakWords: true}, true},
		{"long words", grow("lorem ipsum "+long+" dolor sit amet ", 2000, 7), Params{Width: 200}, true},
		{"paragraphs", grow("Some words in a paragraph that wraps over lines.\n\nAnother one, shorter.\r\n", 2000, 11), Params{Width: 180}, true},
		{"soft hyphens", grow("extra­ordinary circum­stances in­deed ", 1500, 5), Params{Width: 150}, true},
		{"mixed scripts", grow("hello 世界 ça va? こんにちは, Привет мир! ", 1500, 9), Params{Width: 170}, true},
		{"right to left", grow("hello world and שלום עולם again ", 1200, 9), Params{Width: 170}, false},
		{"spans", streamed(1500), Params{Width: 240, Spans: EncodeSpans([]Span{{End: 30}, {End: 60, Weight: 700}, {End: 1 << 30, Italic: true}})}, true},
	}
	s := newSystem()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// owned is laid out again in place (LayoutInto), shared from the
			// layout of the step before (LayoutFrom).
			var owned Layout
			var shared *Layout
			ownedKept, sharedKept := false, false
			for i, text := range c.steps {
				p := c.p
				p.Text, p.Style = text, Style{Size: 14}
				ownedFirst, sharedFirst := firstGlyph(&owned), firstGlyph(shared)
				s.LayoutInto(&owned, p)
				shared = s.LayoutFrom(shared, p)
				ownedKept = ownedKept || ownedFirst != nil && firstGlyph(&owned) == ownedFirst
				sharedKept = sharedKept || sharedFirst != nil && firstGlyph(shared) == sharedFirst
				var want Layout
				s.LayoutInto(&want, p)
				if msg := layoutDiff(&owned, &want); msg != "" {
					t.Fatalf("step %d (%d runes), laid out in place: %s", i, len(want.Runes), msg)
				}
				if msg := layoutDiff(shared, &want); msg != "" {
					t.Fatalf("step %d (%d runes), laid out from the step before: %s", i, len(want.Runes), msg)
				}
			}
			if ownedKept != c.kept || sharedKept != c.kept {
				t.Errorf("lines kept from step to step: %v in place, %v from the step before, want %v", ownedKept, sharedKept, c.kept)
			}
		})
	}
}

// A paragraph of one span grows by tails of other scripts, punctuation and
// emoji, each of which lays out as it does anew, whatever the line it is
// laid out again from starts with.
func TestLayoutGrowingByTails(t *testing.T) {
	s := newSystem()
	cases := []string{
		strings.Repeat("订单状态为 pending 时，用户可以通过 App 修改收货地址和联系方式。", 6),
		strings.Repeat("中文 hello ABC 说明 小组第1次提交。", 10),
		"订单发货之前，用户可以在订单详情页面修改收货地址和联系方式。",
		"Before dispatch you can change the shipping address on the order details page. ",
		"订单状态为 pending 时，用户可以通过 App 修改收货地址和联系方式。",
		"Hello 123 中文！测试 AV office 12.5% 中文，word-break test... ",
		"a veryveryverylongwordwithnospaces and more text. ",
	}
	for _, width := range []float32{110, 237.5, 327, 791} {
		for _, row := range cases {
			p := Params{Text: strings.Repeat(row, 10), Width: width, Style: Style{Size: 16}}
			var prev *Layout
			for step, tail := range []string{"", row, row, " 123", "hello", " world", "中文标点，", "继续测试。", "  office", "！", "🙂", "é", " שלום"} {
				p.Text += tail
				p.Spans = EncodeSpans([]Span{{End: utf8.RuneCountInString(p.Text)}})
				got := s.LayoutFrom(prev, p)
				var want Layout
				s.LayoutInto(&want, p)
				if msg := layoutDiff(got, &want); msg != "" {
					t.Fatalf("width %v, %.20q, step %d: %s", width, row, step, msg)
				}
				prev = got
			}
		}
	}
}

// firstGlyph returns the first glyph of the first of three lines or more
// of l, nil for none.
func firstGlyph(l *Layout) *Glyph {
	if l == nil || len(l.Lines) <= 2 || len(l.Lines[0].Glyphs) == 0 {
		return nil
	}
	return &l.Lines[0].Glyphs[0]
}

// grow returns steps of a text repeating unit up to about n bytes, step
// bytes at a time.
func grow(unit string, n, step int) []string {
	full := []rune(strings.Repeat(unit, n/len(unit)+1))
	var steps []string
	for k := step; k < len(full) && len(string(full[:k])) < n; k += step {
		steps = append(steps, string(full[:k]))
	}
	return steps
}

// layoutDiff tells how two layouts differ.
func layoutDiff(a, b *Layout) string {
	if a.Width != b.Width || a.Height != b.Height || a.Truncated != b.Truncated || len(a.Lines) != len(b.Lines) {
		return fmt.Sprintf("size %vx%v in %d lines, want %vx%v in %d", a.Width, a.Height, len(a.Lines), b.Width, b.Height, len(b.Lines))
	}
	if !slices.Equal(a.Runes, b.Runes) {
		return "runes differ"
	}
	for i := range a.Lines {
		x, y := a.Lines[i], b.Lines[i]
		if !reflect.DeepEqual(x, y) {
			return fmt.Sprintf("line %d is %+v, want %+v", i, x, y)
		}
	}
	return ""
}
