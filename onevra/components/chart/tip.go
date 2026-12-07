package chart

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// tipSource remembers whether the pointer or the keyboard made a plot's
// selection last.
type tipSource struct {
	x, y          float32
	over, pointer bool
	index         int
}

// tip shows the selection in a tooltip beside the pointer while the pointer
// chose it over area, or beside the element mark places in area while the
// keyboard chose it and area has the focus. Call it among area's children,
// after the plot's selection handling.
func tip(area ui.Element, opts Options, selection Selection, mark func() ui.Element) {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	src := ui.Local(area, "onevra.chart.tip", func() tipSource { return tipSource{index: -1} })
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	x, y, over := area.PointerPosition()
	moved := over && (!src.over || x != src.x || y != src.y)
	switch {
	case moved:
		src.pointer = true
	case selection.Index != src.index:
		src.pointer = false
	}
	src.x, src.y, src.over, src.index = x, y, over, selection.Index
	if selection.Index < 0 || (src.pointer && !over) || (!src.pointer && !area.Focused()) {
		return
	}
	var anchor ui.Element
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if src.pointer {
		// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		anchor = ui.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(0), s.Height(0))
	} else {
		anchor = mark()
	}
	anchor.PassThrough()
	t := c.Theme()
	ui.Overlay(func() {
		// TODO(mygo 1.0): .MarginStart(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MarginStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Shadow(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .AttachTo is not in 1.0: see docs/ui/migration.md
		ui.Column().Style(s.Position(s.Absolute), s.MarginStart(t.Space(3)), s.MinWidth(t.Space(30)), s.MaxWidth(t.Space(80)), s.Padding(t.Space(2), t.Space(2.5)), s.Gap(t.Space(1)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.TextColor(s.Palette.
			Text), s.FontSize(t.FontSize-1), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(1), Blur: t.Space(4), Spread: 0, Color: s.RGBA(0, 0, 0, .14)})).PassThrough(true).Role(ui.RoleTooltip).
			AttachTo(anchor, s.AnchorEnd, s.AnchorStart).
			Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)}).
			Children(func() {
				if opts.Detail != nil {
					opts.Detail(selection)
					return
				}
				components.Text(selection.Label).Bold()
				for _, v := range selection.Values {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1.5))).Children(func() {
						swatch(v.Color)
						components.Text(v.Label).TextColor(s.Palette.TextMuted).MinWidth(0).Shrink(1).NoWrap().Ellipsis("…")
						ui.Box().Style(s.Grow(1))
						components.Text(format(opts, v.Value)).Bold().NoWrap()
					})
				}
			})
	})
}
