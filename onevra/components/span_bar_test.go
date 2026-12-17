package components

import (
	"testing"

	"github.com/auron-labs/mygo/ui"
)

func TestLayoutSpansSharesScale(t *testing.T) {
	spans := []Span{{Value: 10}, {Value: 30}}
	// Against a shared total of 100 the bar is partly filled; rows with the
	// same lengths draw equally long.
	got := layoutSpans(spans, 100, false, 200, 2, 1)
	want := []spanRect{{0, 20}, {21, 60}}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("segment %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	// With no total the segments fill the bar.
	got = layoutSpans(spans, 0, false, 200, 2, 0)
	if end := got[1].x + got[1].w; end != 200 {
		t.Fatalf("bar ends at %v, want 200", end)
	}
}

func TestLayoutSpansMinSegmentAndInvalid(t *testing.T) {
	spans := []Span{{Value: 0.1}, {Value: 0}, {Value: -3}, {Value: 99.9}}
	got := layoutSpans(spans, 100, false, 100, 2, 1)
	if got[0].w != 2 {
		t.Fatalf("tiny segment is %v wide, want 2", got[0].w)
	}
	if got[1].w != 0 || got[2].w != 0 {
		t.Fatalf("empty segments draw: %+v %+v", got[1], got[2])
	}
	if end := got[3].x + got[3].w; end > 100 {
		t.Fatalf("segment overflows the bar: ends at %v", end)
	}
}

func TestLayoutSpansOffsets(t *testing.T) {
	spans := []Span{{Start: 10, Value: 20}, {Start: 50, Value: 25}}
	got := layoutSpans(spans, 0, true, 150, 2, 1)
	// The scale is the furthest end, 75, so 2 DIPs per unit.
	want := []spanRect{{20, 40}, {100, 50}}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("segment %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestFormatShare(t *testing.T) {
	for _, tc := range []struct {
		part, total float64
		want        string
	}{
		{42, 100, "42%"},
		{0.1, 100, "<1%"},
		{0, 100, "0%"},
		{5, 0, "0%"},
		{150, 100, "100%"},
	} {
		if got := formatShare("en", tc.part, tc.total); got != tc.want {
			t.Errorf("%v of %v: got %q, want %q", tc.part, tc.total, got, tc.want)
		}
	}
}

func TestSpanBarFollowsSegments(t *testing.T) {
	value := ui.NewSignal(25.0)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			SpanBar(func() []Span { return []Span{{Value: value.Get(), Label: "Build"}} },
				SpanBarOptions{Total: func() float64 { return 100 }, ShowShare: true, Name: "Time"})
		})
	}, 240, 40)
	if !tt.HasText("25%") {
		t.Fatalf("shows %q", tt.Texts())
	}
	value.Set(50)
	tt.Advance(0)
	if !tt.HasText("50%") {
		t.Fatalf("shows %q after change", tt.Texts())
	}
	if _, ok := tt.Find("Time: Build"); !ok {
		t.Fatal("bar is not labelled with its segments")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}
