package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SegmentedProgressOptions configures a SegmentedProgress.
type SegmentedProgressOptions struct {
	// Total is the number of segments. Required: below one, nothing is drawn.
	Total int
	// Current marks the segment after the completed ones, in CurrentTone.
	Current bool
	// Tone colors the completed segments. The zero value, BadgeNeutral, is
	// the accent.
	Tone BadgeTone
	// CurrentTone colors the current segment. The zero value is the accent.
	CurrentTone BadgeTone
	// Height of the segments in pixels. Zero is the theme-scaled default.
	Height float32
}

// segmentedValue is what a segment count takes: a number, or a function,
// signal or memo giving one, which the bar follows.
type segmentedValue interface {
	~int | func() int | *ui.Signal[int] | *ui.Memo[int]
}

// SegmentedProgress creates a row of Total equal segments with a small gap:
// the first done are filled, the next is the current one when options ask,
// and the rest show the track. done is clamped to [0, Total]. Name the
// indicator with Label for accessibility.
func SegmentedProgress[V segmentedValue](done V, options SegmentedProgressOptions) ui.Element {
	var read func() int
	switch x := any(done).(type) {
	case int:
		read = func() int { return x }
	case func() int:
		read = x
	case *ui.Signal[int]:
		read = x.Get
	case *ui.Memo[int]:
		read = x.Get
	}
	count := func() int { return min(max(read(), 0), max(options.Total, 0)) }
	row := ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Gap(t.Space(1)), s.MinHeight(options.segmentHeight(t)))
		})).Role(ui.RoleProgress).Range(0, float64(max(options.Total, 0)), func() float64 { return float64(count()) })
	row.Children(func() {
		for i := range max(options.Total, 0) {
			ui.Box().Style(
				s.Grow(1), s.Basis(0), s.MinWidth(0),
				themed(func(t *ui.Theme) s.Attr {
					h := options.segmentHeight(t)
					tone, face := options.Tone, s.Palette.Border
					switch n := count(); {
					case i < n:
						face = progressSegmentColor(t, tone)
					case i == n && options.Current:
						face = progressSegmentColor(t, options.CurrentTone)
					}
					return s.Of(s.Height(h), s.Radius(h/2), s.Background(face))
				}),
				ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true})).Role(ui.RoleNone)
		}
	})
	return row
}

func (o SegmentedProgressOptions) segmentHeight(t *ui.Theme) float32 {
	if o.Height > 0 {
		return o.Height
	}
	return t.Space(1.5)
}

// progressSegmentColor returns a segment's color: the accent for the zero tone.
func progressSegmentColor(t *ui.Theme, tone BadgeTone) s.Color {
	if tone == BadgeNeutral {
		return t.Accent
	}
	return progressToneColor(t, tone)
}
