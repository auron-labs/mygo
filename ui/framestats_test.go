package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/auron-labs/mygo/style"
)

func TestFrameStatsSetting(t *testing.T) {
	for _, tc := range []struct {
		v         string
		threshold time.Duration
		on        bool
	}{
		{"", 0, false},
		{"0", 0, false},
		{"off", 0, false},
		{"1", 8 * time.Millisecond, true},
		{"true", 8 * time.Millisecond, true},
		{"4", 4 * time.Millisecond, true},
		{"16.5", 16500 * time.Microsecond, true},
		{"all", 0, true},
		{"fast", 8 * time.Millisecond, true},
	} {
		threshold, on := frameStatsSetting(tc.v)
		if threshold != tc.threshold || on != tc.on {
			t.Errorf("MYGO_FRAME_STATS=%q: %v, %v; want %v, %v", tc.v, threshold, on, tc.threshold, tc.on)
		}
	}
}

// With MYGO_FRAME_STATS set, a frame logs how long its parts took, what
// it laid out and painted, how it was drawn and what the process
// allocated; frames under the threshold log nothing.
func TestFrameStats(t *testing.T) {
	var logged []string
	defer func(f func(...any)) { frameLog = f }(frameLog)
	frameLog = func(v ...any) { logged = append(logged, v[0].(string)) }

	count := NewSignal(0)
	tt := NewTester(func() {
		Button("Go").OnClick(func() { count.Set(count.Peek() + 1) })
		Text(func() string { return strings.Repeat("Hello ", count.Get()+1) }).Style(style.TextColor(style.Palette.Accent))
	}, 200, 100)
	tt.e.fstats = newFrameStats(0)
	if err := tt.Click("Go"); err != nil || count.Peek() != 1 {
		t.Fatal(err, count.Peek())
	}
	tt.Frame()
	if len(logged) == 0 {
		t.Fatal("no frame logged")
	}
	// The frame that showed the click: it shaped the text anew and painted.
	line := ""
	for _, l := range logged {
		if strings.Contains(l, " 1 shaped") && !strings.Contains(l, " 0 painted") {
			line = l
		}
	}
	if line == "" {
		t.Fatalf("no frame logged shaping the text: %q", logged)
	}
	for _, want := range []string{"animation ", "layout ", "measured", "paint ", "painted", "present ", "(drawn in memory)", "bindings ran", "allocations", "KB", "text layouts"} {
		if !strings.Contains(line, want) {
			t.Errorf("%q lacks %q", line, want)
		}
	}
	// Frames under the threshold are not logged.
	logged = nil
	tt.e.fstats = newFrameStats(time.Hour)
	count.Set(2)
	tt.Frame()
	if len(logged) > 0 {
		t.Errorf("a fast frame logged %q", logged)
	}
}

// OnSlowFrame tells of a frame over the threshold, by phase, with or
// without MYGO_FRAME_STATS, which alone logs.
func TestOnSlowFrame(t *testing.T) {
	var logged int
	defer func(f func(...any)) { frameLog = f }(frameLog)
	frameLog = func(...any) { logged++ }
	defer OnSlowFrame(0, nil)

	var sleep time.Duration
	var measured Element
	tt := NewTester(func() {
		measured = Box().Measure(func(_, _ float32) (float32, float32) {
			time.Sleep(sleep)
			return 10, 10
		})
	}, 200, 100)
	tt.e.fstats = nil

	var got []FrameTiming
	record := func(f FrameTiming) { got = append(got, f) }
	OnSlowFrame(time.Hour, record)
	measured.Relayout()
	tt.Frame()
	if len(got) != 0 {
		t.Fatalf("a fast frame called the hook: %+v", got)
	}

	sleep = 60 * time.Millisecond
	OnSlowFrame(50*time.Millisecond, record)
	measured.Relayout()
	tt.Frame()
	OnSlowFrame(0, nil)
	if len(got) != 1 {
		t.Fatalf("the hook was called %d times, want once", len(got))
	}
	f := got[0]
	if f.Layout < sleep || f.Total < f.Animate+f.Layout+f.Paint+f.Present || f.Start.IsZero() || f.Path != "drawn in memory" {
		t.Errorf("frame timing %+v", f)
	}
	if logged != 0 {
		t.Errorf("%d frames logged without MYGO_FRAME_STATS", logged)
	}

	measured.Relayout()
	tt.Frame()
	if len(got) != 1 {
		t.Error("a removed hook was called")
	}
}

// A frame whose OnFrame function took long is slow, though the function
// changed nothing for the frame to lay out or paint, and its time is the
// frame's Animate.
func TestOnSlowFrameCountsOnFrame(t *testing.T) {
	defer func(f func(...any)) { frameLog = f }(frameLog)
	frameLog = func(...any) {}
	defer OnSlowFrame(0, nil)
	const sleep = 60 * time.Millisecond
	var loop *FrameLoop
	slow := false
	tt := NewTester(func() {
		loop = OnFrame(func(Frame) bool {
			if slow {
				time.Sleep(sleep)
			}
			return false
		})
	}, 200, 100)
	var got []FrameTiming
	OnSlowFrame(50*time.Millisecond, func(f FrameTiming) { got = append(got, f) })
	slow = true
	loop.Start()
	tt.Frame()
	if len(got) != 1 {
		t.Fatalf("the hook was called %d times, want once", len(got))
	}
	if f := got[0]; f.Animate < sleep || f.Total < f.Animate {
		t.Errorf("frame timing %+v", f)
	}
}
