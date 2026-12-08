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
	Image                                 ui.Reader[ui.ImageSource]
	Leading                               func(size float32)
}

// PickerState retains whether the popover is open and its search text. Its
// zero value is closed and empty; the signals are made when the picker is
// first built.
type PickerState struct {
	Open  *ui.Signal[bool]
	Query *ui.Signal[string]
}

func (p *PickerState) init() {
	if p.Open == nil {
		p.Open = ui.NewSignal(false)
	}
	if p.Query == nil {
		p.Query = ui.NewSignal("")
	}
}

// PickerOptions describes a chip-triggered choice, such as a model, reasoning
// level or branch. Label is the trigger text and accessible name; Icon,
// Image and Leading lead it as in ChipOptions. SearchLabel enables filtering
// once there are more than Searchable options (default 8); EmptyText shows
// when nothing matches. Width defaults to 260. OnChoose gets the ID of the
// option chosen, after the popover closes; the application applies and
// persists it.
type PickerOptions struct {
	Label, SearchLabel, EmptyText string
	Icon                          func() *ui.SVG
	Image                         ui.Reader[ui.ImageSource]
	Leading                       func(size float32)
	Options                       []Option
	Selected                      string
	Width                         float32
	Searchable                    int
	OnChoose                      func(id string)
}

// PickerResult holds the trigger.
type PickerResult struct {
	Trigger ui.Element
}

// Picker shows a Chip that opens a popover of grouped, optionally searchable
// options with a check on the selection. Choosing closes the popover.
func Picker(state *PickerState, options PickerOptions) PickerResult {
	state.init()
	trigger := Chip(options.Label, ChipOptions{Icon: options.Icon, Image: options.Image, Leading: options.Leading, Caret: true})
	trigger.Style(openFace(state.Open.Get))
	trigger.OnClick(func() {
		state.Query.Set("")
		state.Open.Update(func(open bool) bool { return !open })
	})
	width := options.Width
	if width <= 0 {
		width = 260
	}
	threshold := options.Searchable
	if threshold <= 0 {
		threshold = 8
	}
	choose := func(id string) {
		state.Open.Set(false)
		if options.OnChoose != nil {
			options.OnChoose(id)
		}
	}
	components.Popover(trigger, state.Open, func(panel ui.Element) {
		panel.Label(options.Label).Style(s.Width(width), s.Padding(0), s.Gap(0)).Children(func() {
			if options.SearchLabel != "" && len(options.Options) > threshold {
				ui.Row().Style(s.Width(s.Fill), s.Padding(8, 8, 0, 8)).Children(func() {
					components.TextBox(state.Query, components.TextBoxOptions{LeadingIcon: lucide.Search()}).
						AutoFocus().Label(options.SearchLabel).Placeholder(options.SearchLabel).Style(s.Width(s.Fill))
				})
			}
			ui.Dynamic(func() { pickerList(options, state.Query.Get(), choose) })
		})
	})
	return PickerResult{Trigger: trigger}
}

// pickerList shows the options matching query, with the empty text when
// none does.
func pickerList(options PickerOptions, query string, choose func(id string)) {
	query = strings.ToLower(strings.TrimSpace(query))
	var visible []Option
	leading := false
	for _, o := range options.Options {
		leading = leading || o.Leading != nil || o.Image != nil || o.Icon != nil
		if query == "" || strings.Contains(strings.ToLower(o.Label+" "+o.Group+" "+o.Detail+" "+o.ID), query) {
			visible = append(visible, o)
		}
	}
	if len(visible) == 0 {
		components.Text(options.EmptyText).Style(s.FontSize(12.5), s.Padding(12), colored(tertiary))
		return
	}
	// The list scrolls edge to edge; its padding insets the rows.
	components.ScrollView(components.ScrollViewOptions{}).Style(s.Width(s.Fill), s.MaxHeight(348), s.Padding(4), s.Gap(1)).Children(func() {
		group := ""
		for i, o := range visible {
			if o.Group != "" && (i == 0 || o.Group != group) {
				components.Text(o.Group).Style(s.FontSize(11.5), s.FontWeight(500), s.Padding(8, 8, 3, 8), colored(tertiary))
			}
			group = o.Group
			pickerRow(o, o.ID == options.Selected, leading, choose)
		}
	})
}

func pickerRow(o Option, selected, leading bool, choose func(id string)) {
	b := ui.ButtonBase().Key(o.ID).Label(o.Label).Selected(selected).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(6, 8), s.Radius(6), s.Justify(s.Start), s.Align(s.Center), s.Gap(8),
		s.Background(s.Transparent), s.TextColor(s.Palette.Text),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Hover(s.Background(overlay(t))), s.Focused(s.Background(overlay(t))))
		}))
	b.OnClick(func() { choose(o.ID) })
	b.Children(func() {
		switch {
		case o.Leading != nil:
			o.Leading(16)
		case o.Image != nil:
			imageOf(o.Image).Fit(ui.Contain).Style(s.Width(16), s.Height(16), s.Radius(3), s.NoShrink(true))
		case o.Icon != nil:
			ui.Row().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				glyphOf(o.Icon, 13, secondary)
			})
		case leading:
			ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true))
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			components.Text(o.Label).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.FontSize(13))
			if o.Description != "" {
				components.Text(o.Description).Style(s.MinWidth(0), s.FontSize(11.5), colored(tertiary))
			}
		})
		if o.Detail != "" {
			components.Text(o.Detail).Style(s.Shrink(0), s.FontSize(11.5), colored(tertiary))
		}
		mark := ui.Box().Style(s.Width(12), s.Height(12), s.NoShrink(true))
		if selected {
			mark.Children(func() { glyphOf(lucide.Check, 12, nil).Style(s.TextColor(s.Palette.Accent)) })
		}
	})
}
