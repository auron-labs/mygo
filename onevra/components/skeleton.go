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
	t := c.Theme()
	reduced := c.Preferences().ReduceMotion
	lines := options.Lines
	if lines == 0 {
		lines = 3
	}
	lines = max(1, min(lines, 6))
	label := options.Label
	if label == "" {
		label = l10n.In(c.Locale()).Text("loadingContent")
	}
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(t.Space(4))).
		Role(ui.RoleStatus).Label(label)
	e.Children(func() {
		index := 0
		if options.Avatar {
			// TODO(mygo 1.0): .Size(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			skeletonBlock(index, reduced, true).Style(s.Width(t.Space(9)), s.Height(t.Space(9)), s.NoShrink(true))
			index++
		}
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(3)), s.Padding(t.Space(1), 0, 0, 0)).Children(func() {
			for i := range lines {
				width, height := float32(100), t.Space(3)
				if i == 0 {
					width, height = 48, t.Space(4)
				}
				if i == lines-1 {
					width = 72
				}
				// TODO(mygo 1.0): .Height(height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				skeletonBlock(index+i, reduced, false).Style(s.Width(s.Percent(width)), s.Height(height))
			}
		})
	})
	return e
}

// SkeletonContent shows a Skeleton while loading and content once it is not.
// The placeholder fades out as the content fades in, rising into place, and
// the container's height springs between them; later size changes of the
// content follow with the same spring. Reduced Motion swaps with fades and no
// movement. The application owns loading and builds content synchronously.
func SkeletonContent(loading bool, options SkeletonOptions, content func()) ui.Element {
	e := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), ui.Animate(&ui.Transition{Animation: ui.Smooth, Size: true}))
	// Clip only while the height moves, so focus rings stay visible at rest.
	// TODO(mygo 1.0): .Transitioning() returns a ui.Reader[bool] in 1.0: read it with Get in a binding
	if e.Transitioning() {
		// TODO(mygo 1.0): .ClipY is an attribute now: put s.Overflow(s.ClipY) in the element's Style, given a signal or a function of the state
		e.ClipY()
	}
	e.Children(func() {
		if loading {
			// TODO(mygo 1.0): Skeleton no longer takes a context: give the key to the element it makes with .Key
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			Skeleton(options).Transition(ui.ElementTransition{
				Colors: true, Duration: 150 * time.Millisecond, Ease: ui.EaseInOut,
				Enter: &ui.Motion{}, Exit: &ui.Motion{},
			})
			return
		}
		ui.Column().Key("onevra.skeleton.content").Style(s.Width(s.Fill), s.MinWidth(0)).Transition(ui.ElementTransition{
			Colors: true, Duration: 250 * time.Millisecond, Ease: ui.EaseOut,
			Enter: &ui.Motion{Y: 4}, Exit: &ui.Motion{},
		}).Children(content)
	})
	return e
}

// skeletonBlock draws one placeholder shape: a rounded line, or a circle for
// the avatar. Its pulse follows the clock, so skeletons on screen beat together.
func skeletonBlock(index int, reduced, round bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		radius := t.Radius
		if round {
			radius = min(r.W, r.H) / 2
		}
		opacity := float32(1)
		if !reduced {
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
