package components

import (
	"time"

	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SkeletonOptions shapes a Skeleton placeholder: Lines of text, 3 when zero
// and clamped to 1–6, after an optional round Avatar. Label names the loading
// status; empty uses "Loading content" from Onevra's catalog.
type SkeletonOptions struct {
	Lines  int
	Avatar bool
	Label  string
}

// skeletonPulse is one dimming beat of a block; each block starts its beat
// skeletonStagger after the one above, so the blocks pulse in a calm wave.
const (
	skeletonPulse   = 1800 * time.Millisecond
	skeletonStagger = 90 * time.Millisecond
)

// Skeleton creates a pulsing placeholder of text lines for content whose
// shape is known. It fills the available width; lines are proportions of it.
// It is a loading status named by options.Label; the blocks themselves are not
// exposed. Only drawing animates. Reduced Motion stops the pulse.
func Skeleton(options SkeletonOptions) ui.Element {
	c := ui.Current()
	lines := options.Lines
	if lines == 0 {
		lines = 3
	}
	lines = max(1, min(lines, 6))
	label := options.Label
	if label == "" {
		label = l10n.In(c.Locale()).Text("loadingContent")
	}
	e := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(4)) })).
		Role(ui.RoleStatus).Label(label)
	e.Children(func() {
		index := 0
		if options.Avatar {
			skeletonBlock(index, true).Style(s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(9)), s.Height(t.Space(9))) }))
			index++
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(3)), s.Padding(t.Space(1), 0, 0, 0)) })).Children(func() {
			for i := range lines {
				width, height := float32(100), float32(3)
				if i == 0 {
					width, height = 48, 4
				}
				if i == lines-1 {
					width = 72
				}
				skeletonBlock(index+i, false).Style(s.Width(s.Percent(width)), themed(func(t *ui.Theme) s.Attr { return s.Height(t.Space(height)) }))
			}
		})
	})
	return e
}

// SkeletonContent shows a Skeleton while loading and content once it is not.
// The placeholder fades out as the content fades in, rising into place, and
// the container's height springs between them; later size changes of the
// content follow with the same spring. Reduced Motion swaps with fades and no
// movement. The application owns loading, a bool or a signal or memo of one,
// and builds content synchronously.
func SkeletonContent[V ui.BoolValue](loading V, options SkeletonOptions, content func()) ui.Element {
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), ui.Animate(&ui.Transition{Animation: ui.Smooth, Size: true}))
	// Clip only while the height moves, so focus rings stay visible at rest.
	moving := e.Transitioning()
	e.Style(s.Dynamic(func() s.Attr {
		if moving.Get() {
			return s.Overflow(s.ClipY)
		}
		return s.Attr{}
	}))
	e.Children(func() {
		ui.Show(loading, func() {
			Skeleton(options).Style(
				s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseInOut}, Opacity: true}))
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0),
				s.Enter(s.Opacity(0), s.Y(4)), s.Exit(s.Opacity(0)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true})).Children(content)
		})
	})
	return e
}

// skeletonBlock draws one placeholder shape: a rounded line, or a circle for
// the avatar. Its pulse follows the clock, so skeletons on screen beat together.
func skeletonBlock(index int, round bool) ui.Element {
	return ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		radius := p.Theme().Radius
		if round {
			radius = min(r.W, r.H) / 2
		}
		opacity := float32(1)
		if !p.ReduceMotion() {
			p.AnimationFrame()
			opacity = skeletonOpacity(p.Now(), index)
		}
		p.Fill(r, s.Palette.Border.Alpha(opacity), radius)
	})
}

// skeletonOpacity dims a block from opaque to about half and back over one
// beat, easing in and out of each half, as uiarc's skeleton pulse does.
func skeletonOpacity(now time.Time, index int) float32 {
	elapsed := now.UnixMilli() - (time.Duration(index) * skeletonStagger).Milliseconds()
	period := skeletonPulse.Milliseconds()
	phase := float32((elapsed%period+period)%period) / float32(period)
	dim := 1 - 2*phase
	if dim < 0 {
		dim = -dim
	}
	return 1 - .48*ui.EaseInOut(1-dim)
}
