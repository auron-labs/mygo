package components

import (
	"fmt"
	"strings"
	"sync"
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// SpinnerVariant selects the appearance of an indeterminate activity indicator.
type SpinnerVariant int

const (
	// SpinnerRing uses the same track and rotating arc as ProgressRing.
	SpinnerRing SpinnerVariant = iota
	// SpinnerSpokes uses twelve fading spokes, like MyGo's built-in spinner.
	SpinnerSpokes
)

// Spinner creates an indicator of work of unknown length. Name it with Label
// for accessibility. Both variants default to a theme-scaled diameter and stay
// circular and centered in non-square layouts. Reduced Motion freezes activity.
// Spokes use the theme's muted text color unless overridden with TextColor.
// Unknown variants use SpinnerRing.
func Spinner(variant SpinnerVariant) ui.Element {
	c := ui.Current()
	if variant != SpinnerSpokes {
		return ProgressRing(-1).Style(s.NoShrink(true))
	}
	t := c.Theme()
	// MyGo's icon primitive resolves TextColor and owns rendering; its animation
	// primitive keeps the twelve-step turn within the window's normal lifecycle.
	// TODO(mygo 1.0): .Size(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := Icon(spinnerSpokesIcon).Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.NoShrink(true), s.TextColor(s.Palette.
		TextMuted)).Role(ui.RoleProgress).Range(0, 1, -1)
	if !c.Preferences().ReduceMotion {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		phase := e.Loop("onevra.spinner", 900*time.Millisecond, ui.Linear)
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		e.Rotate(float32(int(phase*12)) * 30)
	}
	return e
}

// Spoke geometry and fading follow MyGo's indicator (MIT; see LICENSE.mygo).
// Parse one reusable mask, rather than preparing an SVG in every build pass.
var spinnerSpokesIcon = sync.OnceValue(func() *ui.SVG {
	var svg strings.Builder
	svg.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="-50 -50 100 100" fill="none" stroke="currentColor" stroke-width="9">`)
	for i := range 12 {
		age := (12 - i) % 12
		alpha := 1 - float32(age)/12*0.85
		fmt.Fprintf(&svg, `<path d="M0 -22V-46" transform="rotate(%d)" stroke-opacity="%g"/>`, i*30, alpha)
	}
	svg.WriteString(`</svg>`)
	return ui.MustParseSVG([]byte(svg.String()))
})
