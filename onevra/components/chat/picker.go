package chat

import (
	"strings"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// Option is one Picker choice. ID is stable and nonempty. Group gathers
// consecutive options under a heading; Detail is trailing secondary text,
// such as a context size, and Description a muted second line. Leading
// replaces Image, which replaces Icon; when any option has one, the others
// keep its space.
type Option struct {
	ID, Label, Detail, Description, Group string
	Icon                                  func() *ui.SVG
	Image                                 ui.ImageSource
	Leading                               func(size float32)
}

// PickerState retains whether the popover is open and its search text.
type PickerState struct {
	Open  bool
	Query string
}

// PickerOptions describes a chip-triggered choice, such as a model, reasoning
// level or branch. Label is the trigger text and accessible name; Icon,
// Image and Leading lead it as in ChipOptions. SearchLabel enables filtering
// once there are more than Searchable options (default 8); EmptyText shows
// when nothing matches. Width defaults to 260.
type PickerOptions struct {
	Label, SearchLabel, EmptyText string
	Icon                          func() *ui.SVG
	Image                         ui.ImageSource
	Leading                       func(size float32)
	Options                       []Option
	Selected                      string
	Width                         float32
	Searchable                    int
}

// PickerResult reports the trigger and a frame-local choice.
type PickerResult struct {
	Trigger ui.Element
	Chosen  string
}

// Picker shows a Chip that opens a popover of grouped, optionally searchable
// options with a check on the selection. Choosing closes the popover; the
// application applies and persists the choice.
func Picker(state *PickerState, options PickerOptions) PickerResult {
	c := ui.Current()
	t := c.Theme()
	trigger := Chip(options.Label, ChipOptions{Icon: options.Icon, Image: options.Image, Leading: options.Leading, Caret: true})
	if state.Open {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		trigger.Background(overlayStrong(t))
	}
	// TODO(mygo 1.0): this handler changes state.Open, state.Query, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	trigger.OnClick(func() {
		state.Open, state.Query = !state.Open, ""
	})
	var chosen string
	width := options.Width
	if width <= 0 {
		width = 260
	}
	threshold := options.Searchable
	if threshold <= 0 {
		threshold = 8
	}
	components.Popover(trigger, &state.Open, func(panel ui.Element) {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		panel.Label(options.Label).Width(width).Padding(0).Gap(0).Children(func() {
			if options.SearchLabel != "" && len(options.Options) > threshold {
				ui.Row().Style(s.Width(s.Fill), s.Padding(8, 8, 0, 8)).Children(func() {
					components.TextBox(&state.Query, components.TextBoxOptions{LeadingIcon: lucide.Search()}).
						FillWidth().AutoFocus().Label(options.SearchLabel).Placeholder(options.SearchLabel)
				})
			}
			query := strings.ToLower(strings.TrimSpace(state.Query))
			var visible []Option
			leading := false
			for _, o := range options.Options {
				leading = leading || o.Leading != nil || o.Image != nil || o.Icon != nil
				if query == "" || strings.Contains(strings.ToLower(o.Label+" "+o.Group+" "+o.Detail+" "+o.ID), query) {
					visible = append(visible, o)
				}
			}
			if len(visible) == 0 {
				components.Text(options.EmptyText).FontSize(12.5).TextColor(tertiary(t)).Padding(12)
				return
			}
			// The list scrolls edge to edge; its padding insets the rows.
			components.ScrollView(components.ScrollViewOptions{}).FillWidth().MaxHeight(348).Padding(4).Gap(1).Children(func() {
				group := ""
				for i, o := range visible {
					if o.Group != "" && (i == 0 || o.Group != group) {
						components.Text(o.Group).FontSize(11.5).FontWeight(500).TextColor(tertiary(t)).Padding(8, 8, 3, 8)
					}
					group = o.Group
					if pickerRow(o, o.ID == options.Selected, leading) {
						chosen = o.ID
						state.Open = false
					}
				}
			})
		})
	})
	return PickerResult{Trigger: trigger, Chosen: chosen}
}

func pickerRow(o Option, selected, leading bool) bool {
	c := ui.Current()
	t := c.Theme()
	b := ui.ButtonBase().Key(o.ID).Label(o.Label).Selected(selected).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(6, 8), s.Radius(6), s.Justify(s.Start), s.Align(s.Center), s.Gap(8), s.Background(s.Transparent), s.TextColor(s.Palette.
		Text))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() || b.Focused() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(overlay(t))
	}
	b.Children(func() {
		switch {
		case o.Leading != nil:
			o.Leading(16)
		case o.Image != nil:
			ui.Image(o.Image).Fit(ui.Contain).Style(s.Width(16), s.Height(16), s.Radius(3), s.NoShrink(true))
		case o.Icon != nil:
			ui.Row().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				components.Icon(o.Icon).Size(13, 13).TextColor(secondary(t))
			})
		case leading:
			ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true))
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			components.Text(o.Label).MinWidth(0).SingleLine().Ellipsis("…").FontSize(13)
			if o.Description != "" {
				components.Text(o.Description).MinWidth(0).Wrap().FontSize(11.5).TextColor(tertiary(t))
			}
		})
		if o.Detail != "" {
			components.Text(o.Detail).Shrink(0).FontSize(11.5).TextColor(tertiary(t))
		}
		mark := ui.Box().Style(s.Width(12), s.Height(12), s.NoShrink(true))
		if selected {
			mark.Children(func() { components.Icon(lucide.Check).Size(12, 12).TextColor(s.Palette.Accent) })
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	return b.Clicked()
}
