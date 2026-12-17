package components

import (
	"fmt"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TimeControl exposes layout and a change handler. Keep this handle when
// applying Element layout methods, which return ui.Element.
type TimeControl struct {
	ui.Element
	onChange func()
}

// OnChange runs fn after a time is confirmed, not on opening or draft
// navigation.
func (t *TimeControl) OnChange(fn func()) *TimeControl {
	t.onChange = fn
	return t
}

// timePickerSet moves value to hour and minute, reporting whether it changed.
func timePickerSet(value *ui.Signal[time.Time], hour, minute int) bool {
	current := value.Peek()
	next := civilTime(current.Year(), current.Month(), current.Day(), hour, minute, current.Second(), current.Nanosecond(), current.Location())
	if next.Equal(current) {
		return false
	}
	value.Set(next)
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
// civilTime's resolution of nonexistent and ambiguous local times at DST changes.
// Disable a parent before construction; Label names the trigger.
func TimePicker(value *ui.Signal[time.Time]) *TimeControl {
	if value == nil {
		panic("components.TimePicker: nil time")
	}
	c := ui.Current()
	words := localized()
	out := &TimeControl{Element: pickerTrigger(lucide.Clock())}
	open := ui.NewSignal(false)
	hour, minute := ui.NewSignal(0), ui.NewSignal(0)
	reset := func() {
		current := value.Peek()
		hour.Set(current.Hour())
		minute.Set(current.Minute())
	}
	// External changes reset the draft.
	ui.Watch(value.Get, func(time.Time, time.Time) { reset() })
	out.OnClick(func() {
		if !open.Peek() {
			reset()
		}
		open.Set(!open.Peek())
	})

	// Whether an element is disabled shows only as it paints: a disabled
	// picker closes its popup.
	out.Draw(func(p *ui.Painter, _ ui.Rect) {
		if p.Disabled() && open.Peek() {
			c.Post(func() { open.Set(false) })
		}
	})
	Popover(out.Element, open, func(panel ui.Element) {
		panel.Label(words.ChooseTime).Style(
			s.Direction(s.Horizontal),
			themed(func(t *ui.Theme) s.Attr {
				return s.Of(s.Width(t.Space(48)), s.Height(t.Space(64)), s.Padding(t.Space(2)), s.Gap(t.Space(2)))
			}))
		var columns [2]ui.Element
		confirm := func() {
			if timePickerSet(value, hour.Peek(), minute.Peek()) && out.onChange != nil {
				out.onChange()
			}
		}
		for index, label := range []string{words.Hours, words.Minutes} {
			current, count := hour, 24
			if index == 1 {
				current, count = minute, 60
			}
			activate := func() {
				if index == 0 {
					columns[1].Focus()
				} else {
					confirm()
				}
			}
			ui.Column().Style(s.Width(0), s.Grow(1), s.Height(s.Fill), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(2)) })).Children(func() {
				Text(label).Style(s.SingleLine(true), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.TextAlign(s.Center))
				column := ScrollView(ScrollViewOptions{}).Scrollbars(false).
					Style(s.Width(s.Fill), s.Grow(1)).Focusable().Role(ui.RoleList).Label(label)
				columns[index] = column
				if index == 0 {
					column.AutoFocus()
				}
				column.OnShortcut(0, ui.KeyUp, func() { current.Set(max(0, current.Peek()-1)) })
				column.OnShortcut(0, ui.KeyDown, func() { current.Set(min(count-1, current.Peek()+1)) })
				column.OnShortcut(0, ui.KeyHome, func() { current.Set(0) })
				column.OnShortcut(0, ui.KeyEnd, func() { current.Set(count - 1) })
				column.OnShortcut(0, ui.KeyLeft, func() { columns[0].Focus() })
				column.OnShortcut(0, ui.KeyRight, func() { columns[1].Focus() })
				column.OnShortcut(0, ui.KeyEnter, activate)
				column.OnShortcut(0, ui.KeySpace, activate)
				column.Value(func() string { return fmt.Sprintf("%02d", current.Get()) })
				column.Children(func() {
					rows := make([]ui.Element, count)
					for n := range count {
						rows[n] = ui.Box().Role(ui.RoleListItem).Label(fmt.Sprintf("%s %02d", label, n)).
							Selected(func() bool { return current.Get() == n }).
							Style(
								s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								themed(func(t *ui.Theme) s.Attr {
									return s.Of(s.MinHeight(max(t.Space(8), TouchMin())), s.Radius(t.Radius))
								})).
							OnClick(func() {
								current.Set(n)
								column.Focus()
								activate()
							})
						rows[n].Children(func() { Text(fmt.Sprintf("%02d", n)).Style(s.FontFeatures("tnum")) })
					}
					// The column follows the draft, and opens on it.
					ui.Watch(current.Get, func(n, _ int) {
						column.ActiveDescendant(rows[n])
						rows[n].ScrollIntoView(ui.ScrollIntoViewOptions{})
					})
				})
			})
		}
	})
	out.Children(func() {
		ui.Text(func() string { return value.Get().Format("15:04") }).Style(s.SingleLine(true), s.FontFeatures("tnum"))
	})
	out.Expanded(open).Value(func() string { return value.Get().Format("15:04") })
	return out
}
