package ui

import (
	"strings"
	"testing"

	"github.com/auron-labs/mygo/style"
)

// growingSteps returns a reply streamed in steps of about 40 characters,
// up to about n.
func growingSteps(n int) []string {
	words := strings.Fields("The quick brown fox jumps over the lazy dog, and then (as it happens) some 42 more words follow: wrapping, re-wrapping and streaming text into a panel.")
	var b strings.Builder
	var steps []string
	last := 0
	for i := 0; b.Len() < n; i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(words[i%len(words)])
		if b.Len()-last >= 40 {
			steps = append(steps, b.String())
			last = b.Len()
		}
	}
	return steps
}

// benchGrowing streams a reply of about 20,000 characters into a text of a
// panel 420 DIPs wide, a frame each step: one op is the whole stream.
func benchGrowing(b *testing.B, view func(reply *Signal[string]) func()) {
	steps := growingSteps(20000)
	reply := NewSignal("")
	t := NewTester(func() {
		Column().Style(style.Width(style.Px(420))).Children(view(reply))
	}, 420, 800)
	b.ReportAllocs()
	for b.Loop() {
		for _, s := range steps {
			reply.Set(s)
			t.Frame()
		}
		reply.Set("")
		t.Frame()
	}
}

func BenchmarkTextGrowing(b *testing.B) {
	benchGrowing(b, func(reply *Signal[string]) func() {
		return func() { Text(reply) }
	})
}

func BenchmarkRichTextGrowing(b *testing.B) {
	benchGrowing(b, func(reply *Signal[string]) func() {
		return func() {
			RichText(func() {
				Text("Agent: ").Style(style.FontWeight(style.Bold))
				Text(reply)
			})
		}
	})
}
