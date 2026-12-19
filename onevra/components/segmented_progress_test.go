package components

import (
	"image/color"
	"testing"
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func pixel(tt *ui.Tester, x, y int) color.RGBA {
	r, g, b, a := tt.Image().At(x, y).RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

func TestSegmentedProgressFollowsDone(t *testing.T) {
	done := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			SegmentedProgress(done, SegmentedProgressOptions{Total: 4, Current: true, CurrentTone: BadgeWarning}).Label("steps")
		})
	}, 200, 40)
	r, ok := tt.Find("steps")
	if !ok || r.W <= 0 {
		t.Fatal("missing indicator")
	}
	y := int(r.Y + r.H/2)
	at := func(i int) color.RGBA { return pixel(tt, int(r.X+r.W*(float32(i)+.5)/4), y) }
	first := func() [4]color.RGBA { return [4]color.RGBA{at(0), at(1), at(2), at(3)} }
	before := first()
	if before[2] != before[3] || before[0] == before[1] || before[1] == before[2] {
		t.Fatalf("done, current and track segments should differ: %v", before)
	}
	done.Set(3)
	tt.Advance(time.Second)
	after := first()
	if after[0] != after[1] || after[1] != after[2] || after[2] == after[3] {
		t.Fatalf("three segments should be filled: %v", after)
	}
	if after[0] != before[0] {
		t.Fatal("completed segments keep their color")
	}
	tt.Untracked()
}

func TestSegmentedProgressClampsAndEmpty(t *testing.T) {
	for _, tc := range []struct {
		done  int
		total int
	}{{-3, 3}, {9, 3}, {0, 0}, {2, -1}} {
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				SegmentedProgress(tc.done, SegmentedProgressOptions{Total: tc.total, Current: true}).Label("steps")
			})
		}, 200, 40)
		if tt.Image() == nil {
			t.Fatal("missing rendering")
		}
	}
}

func TestProgressWithThresholds(t *testing.T) {
	value := ui.NewSignal(0.2)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ProgressWith(value, ProgressOptions{Thresholds: []ProgressThreshold{{0.6, BadgeWarning}, {0.9, BadgeDanger}}}).Style(s.Width(100)).Label("cpu")
		})
	}, 200, 40)
	r, _ := tt.Find("cpu")
	probe := func() color.RGBA { return pixel(tt, int(r.X+2), int(r.Y+r.H/2)) }
	low := probe()
	value.Set(0.95)
	tt.Advance(time.Second)
	high := probe()
	value.Set(0.7)
	tt.Advance(time.Second)
	mid := probe()
	if low == mid || mid == high || low == high {
		t.Fatalf("fill should change tone with value: %v %v %v", low, mid, high)
	}
	tt.Untracked()
}
