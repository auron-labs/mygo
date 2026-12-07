package components

import (
	"fmt"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TimeControl exposes layout and a frame-local time change. Keep this handle
// when applying Element layout methods, which return ui.Element.
type TimeControl struct {
	ui.Element
	changed bool
}

// Changed reports a confirmed time change, not opening or draft navigation.
func (t *TimeControl) Changed() bool { return t.changed }

type timePickerState struct {
	hour, minute int
	last         time.Time
	reveal       bool
}

func (s *timePickerState) reset(value time.Time) {
	s.hour, s.minute, s.last, s.reveal = value.Hour(), value.Minute(), value, true
}

func timePickerSet(value *time.Time, hour, minute int) bool {
	next := time.Date(value.Year(), value.Month(), value.Day(), hour, minute, value.Second(), value.Nanosecond(), value.Location())
	if next.Equal(*value) {
		return false
	}
	*value = next
	return true
}

// TimePicker displays a leading clock icon and a 24-hour HH:mm value. Its fixed
// popup contains independently scrolling hour (left) and minute (right) columns
// without scrollbars. Choosing an hour moves focus to minutes; choosing a minute
// confirms without closing the popup.
// Up/Down and Home/End move the focused column's draft cursor; Left/Right switch
// columns; Enter/Space activates it. Escape/outside press discards the draft.
// Opening reveals the current hour and minute. External changes reset the draft.
// Confirmation preserves the date, seconds, nanoseconds and location, subject to
// time.Date's normalization of nonexistent/ambiguous local times at DST changes.
// Key or disable a parent before construction; Label names the trigger.
func TimePicker(value *time.Time) *TimeControl {
	c := ui.Current()
	words := localized()
	if value == nil {
		panic("components.TimePicker: nil time")
	}
	t := c.Theme()
	out := &TimeControl{Element: pickerTrigger(lucide.Clock())}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(out.Element, "time-open", func() bool { return false })
	st := ui.Local(out.Element, "time-draft", func() timePickerState {
		s := timePickerState{}
		s.reset(*value)
		return s
	})
	if out.IsDisabled() {
		*open = false
	} else if out.Clicked() {
		*open = !*open
		if *open {
			st.reset(*value)
		}
	}
	if st.last != *value {
		st.reset(*value)
	}
	Popover(out.Element, open, func(panel ui.Element) {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Row is an attribute now: put s.Direction(s.Horizontal) in the element's Style, given a signal or a function of the state
		panel.Row().Width(t.Space(48)).Height(t.Space(64)).Padding(t.Space(2)).Gap(t.Space(2)).Label(words.ChooseTime)
		var columns [2]ui.Element
		focus := -1
		confirm := false
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for index, label := range []string{words.Hours, words.Minutes} {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Key(index).Style(style.Width(0), style.Grow(1), style.Height(style.Fill), style.Gap(t.Space(2))).Children(func() {
				Text(label).SingleLine().TextColor(style.Palette.TextMuted).FillWidth().TextAlign(style.Center)
				current, count := &st.hour, 24
				if index == 1 {
					current, count = &st.minute, 60
				}
				column := ScrollView(ScrollViewOptions{}).Scrollbars(false).
					Style(style.Width(style.Fill), style.Grow(1)).Focusable().Role(ui.RoleList).Label(label)
				columns[index] = column
				if index == 0 {
					column.AutoFocus()
				}
				before := *current
				activate := func() {
					if index == 0 {
						focus = 1
					} else {
						confirm = true
					}
				}
				// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
				if !column.IsDisabled() {
					// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
					switch {
					case column.Shortcut(0, ui.KeyUp):
						*current = max(0, *current-1)
					case column.Shortcut(0, ui.KeyDown):
						*current = min(count-1, *current+1)
					case column.Shortcut(0, ui.KeyHome):
						*current = 0
					case column.Shortcut(0, ui.KeyEnd):
						*current = count - 1
					case column.Shortcut(0, ui.KeyLeft):
						focus = 0
					case column.Shortcut(0, ui.KeyRight):
						focus = 1
					case column.Shortcut(0, ui.KeyEnter), column.Shortcut(0, ui.KeySpace):
						activate()
					}
				}
				column.Value(fmt.Sprintf("%02d", *current))
				column.Children(func() {
					for n := range count {
						selected := n == *current
						// TODO(mygo 1.0): .MinHeight(max(t.Space(8), TouchMin())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						row := ui.Box().Style(style.Width(style.Fill), style.MinHeight(max(t.Space(8), TouchMin())), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)).
							Role(ui.RoleListItem).Label(fmt.Sprintf("%s %02d", label, n)).Selected(selected)
						// TODO(mygo 1.0): this handler changes *current, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						row.OnClick(func() {
							*current = n
							column.Focus()
							activate()
						})
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						if selected {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							row.Background(style.Palette.Accent).TextColor(style.Palette.AccentText)
							column.ActiveDescendant(row)
							if st.reveal || before != *current {
								// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
								row.ScrollIntoView()
							}
						} else if !row.IsDisabled() && row.Hovered() {
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							row.Background(style.Palette.SurfaceHover)
						}
						row.Children(func() { Text(fmt.Sprintf("%02d", n)).FontFeatures("tnum") })
					}
				})
			})
		}
		st.reveal = false
		if focus >= 0 {
			columns[focus].Focus()
		}
		if confirm {
			out.changed = timePickerSet(value, st.hour, st.minute)
			st.last = *value
		}
	})
	out.Children(func() { Text(value.Format("15:04")).SingleLine().FontFeatures("tnum") })
	out.Expanded(*open).Value(value.Format("15:04"))
	return out
}
