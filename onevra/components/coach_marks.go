package components

import (
	"time"

	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CoachStep is a stop of CoachMarks.
type CoachStep struct {
	// Target is the element the spotlight shows, which scrolls into view. The
	// tip shows in the middle of the window while the target is not there: its
	// zero value, or an element that is hidden or gone. It is asked for each
	// frame, so it may name an element made after the steps.
	Target func() ui.Element
	Title  string
	Text   string
	// Padding is the room the spotlight leaves around the target in DIPs;
	// zero is 6, and a negative one none.
	Padding float32
	// Radius rounds the spotlight; zero follows the theme.
	Radius float32
	// Side is where the tip goes if it has room there, else opposite it.
	Side ui.Side
}

// CoachMarksOptions configures CoachMarks.
type CoachMarksOptions struct {
	// Step is the step shown, from 0, for an application that moves or
	// remembers it. Nil starts at the first each time the tour opens.
	Step *ui.Signal[int]
	// OnFinish runs as the user ends the tour: completed says they went
	// through its last step, rather than skipping it.
	OnFinish func(completed bool)
}

// coachMotion glides the spotlight and its tip from one target to the next.
var coachMotion = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond}}

// CoachMarks guides the user through steps while open is true: it dims the
// window but for a spotlight on each step's target, with a tip beside it that
// has the way on, back and out. The window takes no other input meanwhile.
// Escape skips the tour, as its Skip button does.
//
//	var search ui.Element
//	components.IconButton(lucide.Search(), "Search", components.IconButtonPlain).Ref(&search)
//	components.CoachMarks(open, []components.CoachStep{
//		{Target: func() ui.Element { return search }, Title: "Find anything", Text: "Search notes, people and commands."},
//	}, components.CoachMarksOptions{})
func CoachMarks(open *ui.Signal[bool], steps []CoachStep, options CoachMarksOptions) {
	if len(steps) == 0 {
		return
	}
	ui.Show(open, func() {
		at := options.Step
		if at == nil {
			at = ui.NewSignal(0)
		}
		coachTour(open, at, steps, options.OnFinish)
	})
}

func coachTour(open *ui.Signal[bool], at *ui.Signal[int], steps []CoachStep, onFinish func(bool)) {
	index := func() int { return min(max(at.Get(), 0), len(steps)-1) }
	finish := func(completed bool) {
		open.Set(false)
		if onFinish != nil {
			onFinish(completed)
		}
	}
	size := ui.Current().Size()
	// spot is the box to light up: a point in the middle of the window without
	// a target to show.
	locate := func() ui.Rect {
		step := steps[index()]
		var r ui.Rect
		if step.Target != nil {
			r = step.Target().Bounds()
		}
		if r.W <= 0 || r.H <= 0 {
			window := size.Get()
			return ui.Rect{X: window.Width / 2, Y: window.Height / 2}
		}
		pad := step.Padding
		if pad == 0 {
			pad = 6
		}
		pad = max(pad, 0)
		return ui.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
	}
	spot := ui.NewSignal(ui.Untrack(locate))
	// The targets move with the layout, which this follows.
	ui.AfterFrame(func() { spot.Set(ui.Untrack(locate)) })
	ui.Effect(func() {
		if step := steps[index()]; step.Target != nil {
			step.Target().ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
	})
	x := ui.AnimateTo(func() float32 { return spot.Get().X }, coachMotion)
	y := ui.AnimateTo(func() float32 { return spot.Get().Y }, coachMotion)
	w := ui.AnimateTo(func() float32 { return spot.Get().W }, coachMotion)
	h := ui.AnimateTo(func() float32 { return spot.Get().H }, coachMotion)

	ui.Overlay(func() {
		var light ui.Element
		dim := ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond}, Opacity: true}),
			s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		// The dim is the modal layer, which the tip is attached over. Both take
		// presses, to leave the focus on the tip's button: a press that hits
		// nothing drops it.
		dim.OnClick(func() {}).KeepFocus()
		dim.OverlayShortcut(0, ui.KeyEscape, func() { finish(false) })
		dim.Modal().Children(func() {
			light = ui.Box().Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr {
				return s.Of(s.Left(x.Get()), s.Top(y.Get()), s.Width(max(w.Get(), 0)), s.Height(max(h.Get(), 0)))
			}))
		})
		dim.Draw(func(p *ui.Painter, r ui.Rect) {
			hole := ui.Rect{X: r.X + x.Peek(), Y: r.Y + y.Peek(), W: w.Peek(), H: h.Peek()}
			var path ui.Path
			path.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
			if hole.W > 1 && hole.H > 1 {
				radius := steps[ui.Untrack(index)].Radius
				if radius == 0 {
					radius = p.Theme().Radius * 1.5
				}
				roundedPath(&path, hole, radius)
			}
			p.FillPath(path.FillRule(ui.EvenOdd), s.RGBA(0, 0, 0, .5))
		})
		ui.Effect(func() {
			x.Get()
			y.Get()
			w.Get()
			h.Get()
			dim.Repaint()
		})
		// Another side needs another panel: a placement is fixed as it is made.
		ui.DynamicOn(func() ui.Side { return steps[index()].Side }, func(side ui.Side) {
			ui.AttachTo(light, ui.Placement{Side: side, Align: s.Center, Offset: 10, EdgeMargin: 12}, func(panel ui.Element) {
				coachTip(panel, at, index, steps, finish)
			})
		})
	})
}

func coachTip(panel ui.Element, at *ui.Signal[int], index func() int, steps []CoachStep, finish func(completed bool)) {
	c := ui.Current()
	words := func(key string) string { return localized().messages.Text(key) }
	step := func() CoachStep { return steps[index()] }
	last := func() bool { return index() == len(steps)-1 }
	panel.OnClick(func() {}).KeepFocus()
	panel.Role(ui.RoleDialog).Label(func() string { return step().Title })
	panel.Style(
		s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Width(t.Space(76)), s.MaxWidth(max(0, c.Size().Get().Width-24)), s.Padding(t.Space(4)), s.Gap(t.Space(1.5)), s.Radius(t.Radius*1.5),
				s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(5), Color: s.RGBA(0, 0, 0, .2)}))
		}),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond}, Opacity: true}),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
	).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.96)})
	ui.Text(func() string { return step().Title }).Style(s.FontWeight(600))
	ui.Show(func() bool { return step().Text != "" }, func() {
		ui.Text(func() string { return step().Text }).Style(s.TextColor(s.Palette.TextMuted))
	})
	button := func(variant ButtonVariant, label func() string) ui.Element {
		return styleButton(ui.ButtonBase(), variant).Label(label).Children(func() {
			ui.Text(label).Style(s.SingleLine(true)).Unselectable()
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), themed(func(t *ui.Theme) s.Attr {
		return s.Of(s.Gap(t.Space(2)), s.Margin(t.Space(2), 0, 0))
	})).Children(func() {
		if len(steps) > 1 {
			ui.Text(func() string {
				return localized().messages.Format("coachStep", map[string]any{"step": index() + 1, "count": len(steps)})
			}).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.85)) }))
		}
		ui.Spacer()
		// Next stays in place, with the focus, as the others come and go.
		var next ui.Element
		ui.Show(func() bool { return !last() }, func() {
			button(ButtonGhost, func() string { return words("coachSkip") }).OnClick(func() { finish(false) })
		})
		ui.Show(func() bool { return index() > 0 }, func() {
			button(ButtonSecondary, func() string { return words("goBack") }).OnClick(func() {
				at.Set(ui.Untrack(index) - 1)
				if at.Peek() == 0 {
					// Back goes, and with it the focus it has.
					next.Focus()
				}
			})
		})
		next = button(ButtonPrimary, func() string {
			if last() {
				return localized().HoldDone
			}
			return words("coachNext")
		}).OnClick(func() {
			if ui.Untrack(last) {
				finish(true)
				return
			}
			at.Set(ui.Untrack(index) + 1)
		}).AutoFocus()
	})
	ui.Watch(index, func(i, _ int) {
		label := steps[i].Title
		if steps[i].Text != "" {
			label += ". " + steps[i].Text
		}
		c.Announce(localized().messages.Format("stepperAnnounce", map[string]any{"step": i + 1, "count": len(steps), "label": label}))
	})
}

// roundedPath adds r, its corners rounded by radius, to path.
func roundedPath(path *ui.Path, r ui.Rect, radius float32) {
	radius = min(radius, r.W/2, r.H/2)
	// How far a cubic's handles reach to draw a quarter of a circle.
	k := radius * .5523
	x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
	path.MoveTo(x0+radius, y0).LineTo(x1-radius, y0).CubeTo(x1-radius+k, y0, x1, y0+radius-k, x1, y0+radius).
		LineTo(x1, y1-radius).CubeTo(x1, y1-radius+k, x1-radius+k, y1, x1-radius, y1).
		LineTo(x0+radius, y1).CubeTo(x0+radius-k, y1, x0, y1-radius+k, x0, y1-radius).
		LineTo(x0, y0+radius).CubeTo(x0, y0+radius-k, x0+radius-k, y0, x0+radius, y0).Close()
}
