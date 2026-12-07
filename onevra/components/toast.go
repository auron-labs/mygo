package components

import (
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

// ToastContent is optional ui.Toast.Data for content slots. Leading replaces
// the type's status icon, for example with an image or a progress indicator; it
// runs synchronously while Toasts builds the toast.
type ToastContent struct {
	Leading func()
}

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
// height to top placements itself.
type ToastOptions struct {
	Placement ToastPlacement
	Inset     float32
}

// Toasts builds the window's MyGo toasts in the Onevra style, replacing MyGo's
// default look, and returns the viewport. Applications show and close toasts
// with MyGo's Context.Toast, ToastAction, AddToast and CloseToast; MyGo owns the
// queue, timing, pausing, Escape dismissal and announcements.
//
// Shell calls Toasts after its content with ShellOptions.Toasts, so
// applications call it only in standalone hosts; the first options value
// applies. A view that builds its own ToastViewportBase earlier in the frame
// keeps its look. Toasts stack at the top center by default, each with an
// optional action and a close button named by the "onevra.closeToast" message.
// Older toasts tuck behind the newest one, each peeking out a little further
// and drawn a little smaller, and fan out while the pointer rests on the stack
// or the keyboard focus is in it. Where the pointer cannot hover, they stay
// fanned out, so every toast and its controls remain reachable.
func Toasts(options ...ToastOptions) ui.Element {
	c := ui.Current()
	var o ToastOptions
	if len(options) > 0 {
		o = options[0]
	}
	t := c.Theme()
	closeLabel := localized().CloseToast
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	margin, inset := t.Space(4), max(0, o.Inset)
	top := o.Placement.Top()
	// dir points from the placement's edge into the window.
	dir, origin := float32(-1), float32(0)
	if top {
		dir, origin = 1, 1
	}
	gap, peek := t.Space(2), t.Space(3.5)
	padY, border := t.Space(3), float32(1)
	spring := ui.Snappy
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	motion := ui.ElementTransition{
		Animation: &spring, Size: true,
		Enter: &ui.Motion{Y: -dir * t.Space(16)}, Exit: &ui.Motion{Scale: .96},
	}
	return ui.ToastViewportBase(func(viewport ui.Element, toasts []ui.Toast) {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
		viewport.AlignItems(o.Placement.align())
		if top {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
			viewport.Justify(s.Start).Padding(margin+inset, margin, margin, margin)
		} else {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			viewport.Padding(margin, margin, margin+inset, margin)
		}
		// The stack takes the pointer across the gaps between fanned-out
		// toasts, so that crossing them keeps the stack open. A pointer that
		// cannot hover cannot open it, so there the stack stays open and
		// every toast keeps its content, action and close button reachable.
		// TODO(mygo 1.0): .Width(min(max(0, width-2*margin), t.Space(90))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		stack := ui.Box().Key("onevra.toasts").Style(s.Width(min(max(0, width-2*margin), t.Space(90))))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		expanded := !c.Preferences().Hover() || stack.Hovered() || stack.FocusWithin()
		n := len(toasts)
		roots := make([]ui.Element, n)
		// Each toast's own height comes from the previous frame's layout of
		// its content, which a tucked toast's fixed height does not change.
		heights := make([]float32, n)
		stack.Children(func() {
			// Older toasts come first, under the newer ones.
			for i, toast := range toasts {
				// TODO(mygo 1.0): ui.ToastBase is gone: ToastViewportBase's toast function gets each toast's ToastParts, and c.AddToast adds one
				parts := ui.ToastBase(toast)
				// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color}) in the element's Style, given a signal or a function of the state; an element's shadows, outer and inset, are one s.Shadow(first, more…), in their order
				// TODO(mygo 1.0): .Border is an attribute now: put s.BorderWidth(…), s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Clip is an attribute now: put s.Overflow(s.Clip) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Right is an attribute now: put s.Right(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Absolute is an attribute now: put s.Position(s.Absolute) in the element's Style, given a signal or a function of the state
				roots[i] = parts.Root.Absolute().Left(0).Right(0).Clip().
					Padding(padY, t.Space(2), padY, t.Space(4)).Radius(t.Radius*1.5).
					Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)}).TextColor(s.Palette.Text).Border(border, s.Palette.Border).
					Shadow(0, t.Space(1), t.Space(4), 0, s.RGBA(0, 0, 0, .14)).
					Transition(motion).TransformOrigin(.5, origin)
				if top {
					roots[i].Top(0)
				} else {
					roots[i].Bottom(0)
				}
				fade := float32(0)
				if i < n-1 && !expanded {
					fade = 1
				}
				roots[i].Children(func() {
					content := toastContent(parts, toast, closeLabel, fade, spring)
					if h := content.LayoutBounds().H; h > 0 {
						heights[i] = h + 2*padY + 2*border
					}
				})
			}
		})
		// Tucked toasts take the newest one's height, or until a toast that
		// just arrived has been laid out, the next newest's.
		var front float32
		for i := n - 1; i >= 0 && front == 0; i-- {
			front = heights[i]
		}
		stackHeight := front + peek*float32(max(0, n-1))
		var offset float32
		for i := n - 1; i >= 0; i-- {
			depth := float32(n - 1 - i)
			pose := s.Transform{Y: dir * offset}
			offset += heights[i] + gap
			if depth > 0 && !expanded {
				pose = s.Transform{Y: dir * peek * depth, Scale: 1 - .05*depth}
				if front > 0 {
					roots[i].Height(front)
				}
			}
			roots[i].AnimatePose(pose, spring)
		}
		if expanded {
			stackHeight = max(0, offset-gap)
		}
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		stack.Height(stackHeight)
	})
}

// toastContent builds the toast's content in a row, which fades out while the
// toast is tucked behind another, and returns the row.
func toastContent(parts ui.ToastParts, toast ui.Toast, closeLabel string, fade float32, a ui.Animation) ui.Element {
	c := ui.Current()
	t := c.Theme()
	align := s.Center
	if toast.Description != "" {
		align = s.Start
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade fade was left out)
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return ui.Row().Style(s.NoShrink(true), s.Align(align), s.Gap(t.Space(3))).AnimatePose(s.Transform{}, a).Children(func() {
		toastLeading(toast)
		// TODO(mygo 1.0): .Gap(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(t.Space(.5))).Children(func() {
			Text(toast.Title).FontWeight(500)
			if toast.Description != "" {
				Text(toast.Description).FontSize(t.FontSize - 1).TextColor(s.Palette.TextMuted)
			}
		})
		if toast.Action != "" {
			styleButton(parts.ActionButton(), ButtonSecondary).Style(s.NoShrink(true)).
				Label(toast.Action).Children(func() { Text(toast.Action).SingleLine() })
		}
		size := max(t.Space(6), TouchMin())
		// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		styleButton(parts.CloseButton(), ButtonGhost).Label(closeLabel).
			Style(s.Width(size), s.Height(size), s.Padding(0), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Children(func() {
			// TODO(mygo 1.0): .Size(t.Rem(.875)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			Icon(lucide.X).Style(s.Width(t.Rem(.875)), s.Height(t.Rem(.875)))
		})
	})
}

func toastLeading(toast ui.Toast) {
	c := ui.Current()
	if content, ok := toast.Data.(ToastContent); ok && content.Leading != nil {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(content.Leading)
		return
	}
	t := c.Theme()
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
	size := t.Rem(1.125)
	// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	Icon(icon).Style(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(color)).Role(ui.RoleNone)
}
