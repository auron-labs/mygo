package components

import (
	"math"

	"github.com/auron-labs/mygo/ui"
)

// Orientation describes the arrangement of a control's parts, such as a
// Split's panes, not its divider line, or a Stepper's steps.
type Orientation uint8

const (
	Horizontal Orientation = iota // Left and right panes; steps in a row.
	Vertical                      // Top and bottom panes; steps in a column.
)

// SplitOptions configures a two-pane resizable layout.
type SplitOptions struct {
	// Orientation defaults to Horizontal, including for unrecognized values.
	Orientation Orientation
	// Minimum pane sizes in DIPs. Zero uses 40 DIPs, the least ui's Split keeps; negative or
	// nonfinite values are invalid. When both minima cannot fit, they shrink
	// proportionally. Layout constraints do not overwrite the preferred size.
	FirstMin, SecondMin float32
	// Default, when positive, is the size of the first pane that
	// double-clicking the divider restores, within the effective limits: DIPs
	// for Split and a share from 0 to 100 for SplitPercent. Negative or
	// nonfinite values are invalid.
	Default float32
}

// SplitControl exposes the layout element. Keep this handle to call OnChange
// after Element layout methods, which return ui.Element.
type SplitControl struct {
	ui.Element
}

// OnChange runs fn after an input-driven size change, not a layout
// constraint.
func (s *SplitControl) OnChange(fn func()) *SplitControl {
	s.Element.OnChange(fn)
	return s
}

// Split arranges two clipped panes separated by a one-DIP line. size is the
// application-owned preferred width (Horizontal) or height (Vertical) of the
// first pane and must be nonnil and finite. Give the split a bounded size.
// Orientation is fixed once the split is built; applications that switch it
// build the split anew.
//
//	Split(&width, files, editor).Style(s.Width(s.Fill), s.Height(s.Fill))
//	Split(&height, preview, console, SplitOptions{Orientation: Vertical})
//
// A transparent handle captures pointer drags. Tab focuses the divider
// between the panes; axis arrow keys move it. Double-clicking the divider restores SplitOptions.Default
// when set. Nil builders leave their panes empty.
func Split(size *ui.Signal[float32], first, second func(), options ...SplitOptions) *SplitControl {
	return split("components.Split", size, false, first, second, options)
}

// SplitPercent is Split with size the share of the room, from 0 to 100, that
// the first pane takes, so both panes grow and shrink with the split in
// proportion. The minima still apply and are not written back, so the
// preferred share returns when there is room again. SplitOptions.Default is a
// share.
//
//	SplitPercent(&percent, files, editor).Style(s.Width(s.Fill), s.Height(s.Fill))
//	SplitPercent(&percent, preview, console, SplitOptions{Orientation: Vertical})
func SplitPercent(size *ui.Signal[float32], first, second func(), options ...SplitOptions) *SplitControl {
	return split("components.SplitPercent", size, true, first, second, options)
}

func split(name string, size *ui.Signal[float32], percent bool, first, second func(), options []SplitOptions) *SplitControl {
	if len(options) > 1 {
		panic(name + ": at most one options value")
	}
	o := SplitOptions{}
	if len(options) == 1 {
		o = options[0]
	}
	finite := func(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
	if size == nil || !finite(size.Peek()) || !finite(o.FirstMin) || !finite(o.SecondMin) || o.FirstMin < 0 || o.SecondMin < 0 {
		panic(name + ": the value must be nonnil and finite; minima must be finite and nonnegative")
	}
	if !finite(o.Default) || o.Default < 0 {
		panic(name + ": the default must be finite and nonnegative")
	}
	// ui's split makes the panes with these builders, which it does not skip.
	if first == nil {
		first = func() {}
	}
	if second == nil {
		second = func() {}
	}
	vertical := o.Orientation == Vertical
	var el *ui.SplitElement
	switch {
	case vertical && percent:
		el = ui.SplitVerticalPercent(size, first, second)
	case vertical:
		el = ui.SplitVertical(size, first, second)
	case percent:
		el = ui.SplitPercent(size, first, second)
	default:
		el = ui.Split(size, first, second)
	}
	if o.Default > 0 {
		el.Reset(o.Default)
	}
	el.Limits(ui.SplitLimits{FirstMin: o.FirstMin, SecondMin: o.SecondMin})
	// TODO(mygo 1.0): needs the divider's element (SplitElement.Divider) to name it (Label), focus it (AutoFocus), give it Home and End, and keep its line Border-colored while hovered or dragged
	return &SplitControl{Element: el.Element}
}
