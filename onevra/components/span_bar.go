package components

import (
	"math"
	"strings"

	"github.com/auron-labs/mygo/i18n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Span is one segment of a SpanBar, in the units of the bar's scale.
type Span struct {
	// Start is the segment's offset on the scale. In a stacked bar it is the
	// space left after the previous segment, so zero follows it directly.
	Start float64
	// Value is the segment's length on the scale. Zero, negative and
	// non-finite values draw nothing.
	Value float64
	// Tone picks the segment's color unless Color is set.
	Tone BadgeTone
	// Color overrides Tone when set.
	Color s.Color
	// Label names the segment for assistive technology and the tooltip.
	Label string
}

// SpanBarOptions configures a SpanBar. The zero value is a stacked bar on a
// scale of the segments' sum.
type SpanBarOptions struct {
	// Total is the length of the scale, shared by every row that gives the
	// same value. Zero or less scales to the segments' sum (stacked) or to
	// the furthest end (Offsets).
	Total func() float64
	// Offsets places each segment at its Start on the scale, as a waterfall
	// row, instead of stacking them one after another.
	Offsets bool
	// Height is the bar's thickness in DIPs (default 6).
	Height float32
	// MinSegment is the narrowest a segment draws, in DIPs, so that a small
	// non-zero one stays visible (default 2; negative means no minimum).
	MinSegment float32
	// Gap is the space between stacked segments in DIPs (default 1;
	// negative means none).
	Gap float32
	// Radius rounds each segment (default 2).
	Radius float32
	// Track draws a muted track behind the segments across the full scale.
	Track bool
	// ShowShare adds a caption after the bar with the segments' sum as a
	// share of Total, as "42%" or "<1%".
	ShowShare bool
	// Name labels the whole bar for assistive technology, before its
	// segments.
	Name string
}

// spanRect is where a segment draws along the bar, in DIPs from its start.
type spanRect struct{ x, w float32 }

// spanScale is the length of the scale: total, or when that is not positive
// the spans' sum (stacked) or furthest end (offsets).
func spanScale(spans []Span, total float64, offsets bool) float64 {
	if total > 0 && !math.IsInf(total, 0) {
		return total
	}
	total = 0
	var cursor float64
	for _, sp := range spans {
		if !validSpan(sp) {
			continue
		}
		if offsets {
			total = max(total, sp.Start+sp.Value)
		} else {
			cursor += sp.Start + sp.Value
			total = cursor
		}
	}
	return total
}

// layoutSpans places spans on a bar width DIPs long. The scale is spanScale's. Spans that draw nothing yield a zero-width rect at their index.
func layoutSpans(spans []Span, total float64, offsets bool, width, minSegment, gap float32) []spanRect {
	out := make([]spanRect, len(spans))
	total = spanScale(spans, total, offsets)
	if total <= 0 || width <= 0 {
		return out
	}
	scale := float64(width) / total
	var cursor float32
	for i, sp := range spans {
		if !validSpan(sp) {
			continue
		}
		x := float32(sp.Start * scale)
		if !offsets {
			x += cursor
		}
		x = min(x, width)
		w := min(max(float32(sp.Value*scale), minSegment), width-x)
		if w <= 0 {
			continue
		}
		out[i] = spanRect{x, w}
		cursor = x + w + gap
	}
	return out
}

func validSpan(sp Span) bool {
	return sp.Value > 0 && !math.IsInf(sp.Value, 0) && !math.IsNaN(sp.Start) && !math.IsInf(sp.Start, 0) && sp.Start >= 0
}

// spanSum is the length of the segments that draw, for the share caption.
func spanSum(spans []Span) float64 {
	var sum float64
	for _, sp := range spans {
		if validSpan(sp) {
			sum += sp.Value
		}
	}
	return sum
}

// formatShare writes part as a share of total, "<1%" when it is above zero
// but would round to nothing.
func formatShare(locale string, part, total float64) string {
	pct := func(f float64) string {
		return i18n.FormatNumber(locale, f, i18n.NumberOptions{Percent: true, MaxFractionDigits: 0})
	}
	if part <= 0 || total <= 0 || math.IsNaN(part) || math.IsNaN(total) {
		return pct(0)
	}
	if f := part / total; f < 0.005 {
		return "<" + pct(0.01)
	} else {
		return pct(min(f, 1))
	}
}

// SpanBar creates a compact strip for table and list cells that shows
// durations or shares as segments on a scale rows can share: give every row
// the same Total and equal lengths draw equally long. Segments stack from the
// start, or sit at their offsets in a waterfall row with Options.Offsets.
// Segments is read reactively, so a function over signals updates the bar.
//
// The segments' labels become the bar's accessible label and tooltip.
func SpanBar(segments func() []Span, opts SpanBarOptions) ui.Element {
	height := opts.Height
	if height <= 0 {
		height = 6
	}
	minSegment := opts.MinSegment
	switch {
	case minSegment == 0:
		minSegment = 2
	case minSegment < 0:
		minSegment = 0
	}
	gap := opts.Gap
	switch {
	case gap == 0:
		gap = 1
	case gap < 0:
		gap = 0
	}
	radius := opts.Radius
	if radius == 0 {
		radius = 2
	}
	total := func() float64 {
		if opts.Total == nil {
			return 0
		}
		return opts.Total()
	}
	locale := ui.Untrack(func() string {
		if l := ui.Current().Locale(); l != "" {
			return l
		}
		return "en"
	})
	description := func() string {
		var labels []string
		for _, sp := range segments() {
			if sp.Label != "" && validSpan(sp) {
				labels = append(labels, sp.Label)
			}
		}
		return strings.Join(labels, ", ")
	}
	name := func() string {
		if d := description(); opts.Name != "" && d != "" {
			return opts.Name + ": " + d
		} else if opts.Name != "" {
			return opts.Name
		} else {
			return d
		}
	}

	build := func(grow bool) ui.Element {
		bar := ui.Box().Style(s.Width(s.Fill), s.MinWidth(16), s.Height(height), s.NoShrink(true), s.Overflow(s.Clip))
		if grow {
			bar.Style(s.Grow(1))
		}
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			spans := segments()
			t := p.Theme()
			if opts.Track {
				p.Fill(r, t.Background.Mix(t.Text, .1), radius)
			}
			rects := layoutSpans(spans, total(), opts.Offsets, r.W, minSegment, gap)
			for i, sp := range spans {
				if rects[i].w > 0 {
					p.Fill(ui.Rect{X: r.X + rects[i].x, Y: r.Y, W: rects[i].w, H: r.H}, spanColor(t, sp), radius)
				}
			}
		})
		ui.Effect(func() {
			segments()
			total()
			bar.Repaint()
		})
		bar.Label(name)
		Tooltip(bar, description)
		return bar
	}
	if !opts.ShowShare {
		return build(false)
	}
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
		build(true)
		ui.Text(func() string {
			sum := spanSum(segments())
			return formatShare(locale, sum, spanScale(segments(), total(), opts.Offsets))
		}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true)).Unselectable()
	})
}

// spanColor is the fill of a segment.
func spanColor(t *ui.Theme, sp Span) s.Color {
	if sp.Color.IsSet() {
		return sp.Color
	}
	switch sp.Tone {
	case BadgeAccent:
		return t.Accent
	case BadgeSuccess:
		return t.Success
	case BadgeWarning:
		return t.Warning
	case BadgeDanger:
		return t.Danger
	}
	return t.TextMuted
}
