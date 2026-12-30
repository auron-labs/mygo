package components

import (
	"slices"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Toast types for ui.Toast.Type select a colored leading status icon. Other
// types, including the empty one, show no icon.
const (
	ToastInfo    = "info"
	ToastSuccess = "success"
	ToastWarning = "warning"
	ToastError   = "error"
)

// ToastPlacement selects the window edge and side where toasts stack. The zero
// value stacks at the top center. Top placements put the newest toast first,
// nearest the top edge, and stack older ones downward; bottom placements put it
// last, nearest the bottom edge.
type ToastPlacement int

const (
	ToastTop ToastPlacement = iota
	ToastTopStart
	ToastTopEnd
	ToastBottom
	ToastBottomStart
	ToastBottomEnd
)

// Top reports whether p places toasts at the top edge.
func (p ToastPlacement) Top() bool { return p >= ToastTop && p <= ToastTopEnd }

func (p ToastPlacement) align() s.Alignment {
	switch p {
	case ToastBottomStart, ToastTopStart:
		return s.Start
	case ToastBottomEnd, ToastTopEnd:
		return s.End
	}
	return s.Center
}

// ToastOptions customizes where Toasts places the window's toasts. The zero
// value stacks at the top center. Inset adds DIPs at the placement's edge beyond
// the standard margin, for example to clear a title bar; Shell adds its header
// height to top placements itself. Countdown draws a line along the bottom of
// each toast that has an action, such as Undo, running out with the time left
// to choose it; it rests while the pointer or the focus holds the toasts, and
// a toast that stays until closed shows none.
type ToastOptions struct {
	Placement ToastPlacement
	Inset     float32
	Countdown bool
}

// Toasts builds the window's MyGo toasts in the Onevra style, replacing MyGo's
// default look, and returns when the viewport is made. Applications show and
// close toasts with MyGo's Context.Toast, ToastAction, AddToast and CloseToast;
// MyGo owns the queue, timing, pausing, Escape dismissal and announcements.
//
// Shell calls Toasts after its content with ShellOptions.Toasts, so
// applications call it only in standalone hosts, once. It replaces any
// viewport made before it. Toasts stack at the top center by default, each with
// an optional action and a close button named by the "onevra.closeToast"
// message. Older toasts tuck behind the newest one, each peeking out a little
// further and drawn a little smaller, and fan out while the pointer rests on
// the stack or the keyboard focus is in it. Where the pointer cannot hover,
// they stay fanned out, so every toast and its controls remain reachable.
func Toasts(options ...ToastOptions) {
	var o ToastOptions
	if len(options) > 0 {
		o = options[0]
	}
	c := ui.Current()
	size := c.Size()
	top := o.Placement.Top()
	// dir points from the placement's edge into the window.
	dir, origin := float32(-1), float32(0)
	if top {
		dir, origin = 1, 1
	}
	theme := func() *ui.Theme { return ui.Current().Theme() }
	gap := func() float32 { return theme().Space(2) }
	peek := func() float32 { return theme().Space(3.5) }
	padY, border := func() float32 { return theme().Space(3) }, float32(1)
	// slots are the toasts showing, the newest last.
	slots := ui.NewSignalFunc[[]*toastSlot](nil, nil).OwnedWrite()
	// height is a toast's own height, from its content's last layout, which a
	// tucked toast's fixed height does not change.
	height := func(sl *toastSlot) float32 {
		if h := sl.content.Get().Height; h > 0 {
			return h + 2*padY() + 2*border
		}
		return 0
	}
	// front is the newest toast's height, or until one that just arrived has
	// been laid out, the next newest's: tucked toasts take it.
	front := func() float32 {
		list := slots.Get()
		for i := len(list) - 1; i >= 0; i-- {
			if h := height(list[i]); h > 0 {
				return h
			}
		}
		return 0
	}
	// depth is how many toasts are newer than sl; offset how far a fanned
	// toast sits from the edge.
	depth := func(sl *toastSlot) float32 {
		list := slots.Get()
		return float32(max(0, len(list)-1-slices.Index(list, sl)))
	}
	offset := func(sl *toastSlot) float32 {
		list := slots.Get()
		var off float32
		for _, newer := range list[slices.Index(list, sl)+1:] {
			off += height(newer) + gap()
		}
		return off
	}
	collapsedStack := func() float32 {
		return front() + peek()*float32(max(0, len(slots.Get())-1))
	}
	expandedStack := func() float32 {
		var total float32
		for _, sl := range slots.Get() {
			total += height(sl) + gap()
		}
		return max(0, total-gap())
	}
	ui.ToastViewportBase(func(v ui.Element) {
		// The stack takes the pointer across the gaps between fanned-out
		// toasts, so that crossing them keeps the stack open. A pointer that
		// cannot hover cannot open it, so there the stack stays open and
		// every toast keeps its content, action and close button reachable.
		v.Group()
		v.Style(
			s.Position(s.Absolute),
			s.Dynamic(func() s.Attr {
				t := theme()
				margin, inset := t.Space(4), max(0, o.Inset)
				room := size.Get().Width
				width := min(max(0, room-2*margin), t.Space(90))
				attrs := s.Of(s.Width(width))
				switch o.Placement.align() {
				case s.Start:
					attrs = s.Of(attrs, s.Left(margin))
				case s.End:
					attrs = s.Of(attrs, s.Right(margin))
				default:
					attrs = s.Of(attrs, s.Left((room-width)/2))
				}
				if top {
					return s.Of(attrs, s.Top(margin+inset))
				}
				return s.Of(attrs, s.Bottom(margin+inset))
			}),
			fanned(func() (s.Attr, s.Attr) { return s.Height(collapsedStack()), s.Height(expandedStack()) }, s.Hover, s.FocusWithin),
		)
	}, func(parts ui.ToastParts) {
		closeLabel := localized().CloseToast
		me := &toastSlot{}
		parts.Root.Children(func() {
			content := toastContent(parts, closeLabel)
			me.content = content.Size()
			// A tucked toast shows its edge alone.
			shown := func() (s.Attr, s.Attr) { return s.Opacity(min(1, 1-depth(me))), s.Opacity(1) }
			content.Style(fanned(shown, s.GroupHover, s.GroupFocusWithin))
			if o.Countdown && parts.Action != "" && parts.Timeout >= 0 {
				toastCountdown(parts).Style(fanned(shown, s.GroupHover, s.GroupFocusWithin))
			}
		})
		slots.Set(append(slices.Clone(slots.Peek()), me))
		ui.OnCleanup(func() {
			slots.Set(slices.DeleteFunc(slices.Clone(slots.Peek()), func(sl *toastSlot) bool { return sl == me }))
		})
		look := func() (tucked, open s.Attr) {
			d, f := depth(me), front()
			tucked = s.Of(s.Y(dir*peek()*d), s.Scale(1-.05*d), s.Height(s.Auto))
			if d > 0 && f > 0 {
				tucked = s.Of(tucked, s.Height(f))
			}
			return tucked, s.Of(s.Y(dir*offset(me)), s.Scale(1), s.Height(s.Auto))
		}
		parts.Root.Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Overflow(s.Clip), s.Origin(.5, origin),
			s.TextColor(s.Palette.Text), s.BorderWidth(border), s.BorderColor(s.Palette.Border),
			themed(func(t *ui.Theme) s.Attr {
				return s.Of(
					s.Padding(t.Space(3), t.Space(2), t.Space(3), t.Space(4)), s.Radius(t.Radius*1.5),
					s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(4), Color: s.RGBA(0, 0, 0, .14)}),
					s.Enter(s.Y(-dir*t.Space(16))), s.Exit(s.Scale(.96)))
			}),
			ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true}),
			fanned(look, s.GroupHover, s.GroupFocusWithin),
		).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)})
		if top {
			parts.Root.Style(s.Top(0))
		} else {
			parts.Root.Style(s.Bottom(0))
		}
	})
}

// toastSlot is a toast showing: what its content's layout says of its height.
type toastSlot struct {
	content ui.Reader[ui.Size]
}

// fanned is the style of an element of the toast stack: tucked while the
// stack is, open while it is hovered or holds the focus, or always where the
// pointer cannot hover. styles gives the two looks as they are now, read
// again as what they read changes, as the attributes of a state are
// constants. hover and within are the state styles of whose stack it
// follows: the element's own, or its group's.
func fanned(styles func() (tucked, open s.Attr), hover, within func(...s.Attr) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr {
		tucked, open := styles()
		if !ui.Current().Preferences().Hover() {
			return open
		}
		return s.Of(tucked, hover(open), within(open))
	})
}

// toastCountdown draws the toast's remaining time along its bottom edge. It
// states how long the action stays, so it keeps moving under Reduced Motion.
func toastCountdown(parts ui.ToastParts) ui.Element {
	var left ui.ToastTime
	// from is when the painted time last ran on; zero until it is painted.
	var from time.Time
	line := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0), s.Height(2)).AccessHidden(true)
	line.Draw(func(p *ui.Painter, r ui.Rect) {
		remaining := left.Left
		if left.Running {
			if from.IsZero() {
				from = p.Now()
			}
			remaining = max(0, remaining-p.Now().Sub(from))
			p.AnimationFrame()
		}
		w := r.W * float32(remaining) / float32(left.Total)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, badgeTint(p.Theme(), toastTone(parts.Type)), 0)
	})
	parts.OnTime(func(now ui.ToastTime) {
		left, from = now, time.Time{}
		line.Repaint()
	})
	return line
}

// toastTone is the badge tone of a toast's type, accent without one.
func toastTone(kind string) BadgeTone {
	switch kind {
	case ToastSuccess:
		return BadgeSuccess
	case ToastWarning:
		return BadgeWarning
	case ToastError:
		return BadgeDanger
	}
	return BadgeAccent
}

// toastContent builds the toast's content in a row and returns it.
func toastContent(parts ui.ToastParts, closeLabel string) ui.Element {
	align := s.Center
	if parts.Description != "" {
		align = s.Start
	}
	return ui.Row().Style(
		s.NoShrink(true), s.Align(align),
		themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(3)) }),
		ui.Animate(&ui.Transition{Animation: ui.Snappy}),
	).Children(func() {
		toastLeading(parts.Toast)
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(.5)) })).Children(func() {
			Text(parts.Title).Style(s.FontWeight(s.Medium))
			if parts.Description != "" {
				Text(parts.Description).Style(s.TextColor(s.Palette.TextMuted), themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.FontSize - 1) }))
			}
		})
		if parts.Action != "" {
			styleButton(parts.ActionButton(), ButtonSecondary).Style(s.NoShrink(true)).
				Children(func() { Text(parts.Action).Style(s.SingleLine(true)) })
		}
		size := func() float32 { return max(ui.Current().Theme().Space(6), TouchMin()) }
		styleButton(parts.CloseButton(), ButtonGhost).Label(closeLabel).
			Style(s.Width(size), s.Height(size), s.Padding(0), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Children(func() {
			Icon(lucide.X).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(.875)), s.Height(t.Rem(.875))) }))
		})
	})
}

// toastLeading shows the type's status icon.
// TODO(mygo 1.0): needs ui.Toast.Data, to carry the content slot that replaced the icon (the old ToastContent.Leading)
func toastLeading(toast ui.Toast) {
	var icon func() *ui.SVG
	var color s.Color
	switch toast.Type {
	case ToastInfo:
		icon, color = lucide.Info, s.Palette.Accent
	case ToastSuccess:
		icon, color = lucide.CircleCheck, s.Palette.Success
	case ToastWarning:
		icon, color = lucide.TriangleAlert, s.Palette.Warning
	case ToastError:
		icon, color = lucide.CircleX, s.Palette.Danger
	default:
		return
	}
	Icon(icon).Style(
		s.NoShrink(true), s.TextColor(color),
		themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1.125)), s.Height(t.Rem(1.125))) }),
	).Role(ui.RoleNone)
}
