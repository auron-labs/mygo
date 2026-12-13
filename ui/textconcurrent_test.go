package ui

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/auron-labs/mygo/internal/text"
	"github.com/auron-labs/mygo/style"
)

// Text is measured and shaped on other goroutines, through the shared
// text system, while a window drawing with that system lays out and
// paints, and their layouts' carets are used on several goroutines at
// once, as the system shares the layouts of the same text: under the race
// detector, nothing races.
func TestShapeTextOnOtherGoroutines(t *testing.T) {
	words := strings.Repeat("A long document is laid out on a worker while the window paints. ", 20)
	reply := NewSignal("")
	tt := newTesterWith(func(h *testHost) { h.text = text.Shared() }, func() {
		Column().Style(style.Width(style.Px(400))).Children(func() {
			Text(reply)
			RichText(func() {
				Text("Agent: ").Style(style.FontWeight(style.Bold))
				Text(reply).Style(style.Italic(true))
			})
			Text("A label")
		})
	}, 400, 600)

	var wg sync.WaitGroup
	for g := range 4 {
		wg.Go(func() {
			for i := range 40 {
				doc := fmt.Sprintf("%d.%d %s", g%2, i, words[:200+i*20])
				l := ShapeRichText([]Span{{Text: "Heading ", Style: style.FontWeight(style.Bold)}, {Text: doc}}, style.FontSize(15), 320)
				if l.Height <= 0 || len(l.Lines) == 0 {
					t.Errorf("a paragraph measured %v high", l.Height)
					return
				}
				l.CaretAt(text.CaretPosition{Index: len(l.Runes) / 2})
				l.SelectionRanges(text.CaretPosition{Index: 3}, text.CaretPosition{Index: len(l.Runes) - 3})
				ShapeText(doc, style.FontSize(13), 280)
				ShapeRichTextWith([]Span{{Text: doc}}, style.FontSize(14), TextShape{Width: 300, Justify: true})
				Shape("Label", Font{Size: 13})
				same := ShapeText("A label", style.Of(style.FontSize(14)), 0)
				same.CaretAt(text.CaretPosition{Index: 3})
				same.MoveCaret(text.CaretPosition{Index: 3}, 1)
				Font{Size: 13}.Metrics()
			}
		})
	}
	for i := range 60 {
		reply.Set(words[:40+i*20])
		tt.Frame()
		label := ShapeText("A label", style.Of(style.FontSize(14)), 0)
		label.CaretAt(text.CaretPosition{Index: i % 7})
		label.AppendSelection(nil, 1, 5, false)
	}
	wg.Wait()
}
