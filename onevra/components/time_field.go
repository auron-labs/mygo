package components

import (
	"strconv"
	"strings"
	"time"

	"github.com/auron-labs/mygo/i18n"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/ui"
)

// TimeFieldOptions configures TimeField. The zero value steps by one minute
// and writes times in the user's hour cycle.
type TimeFieldOptions struct {
	// Step is the minutes Up and Down move the time by; zero or less means 1.
	Step int
	// Layout forces a 12-hour or 24-hour display; the default follows the
	// user's regional formats. Typing accepts either whatever the layout.
	Layout TimeLayout
}

// TimeLayout is the hour cycle a TimeField writes.
type TimeLayout uint8

const (
	// TimeLayoutAuto follows the user's regional formats.
	TimeLayoutAuto TimeLayout = iota
	// TimeLayout12 writes 1:07 PM.
	TimeLayout12
	// TimeLayout24 writes 13:07.
	TimeLayout24
)

// civilTime is time.Date made deterministic at DST changes: a wall time the
// zone skips moves forward by the gap, and one it repeats is the earlier
// instant.
func civilTime(year int, month time.Month, day, hour, minute, second, nanosecond int, loc *time.Location) time.Time {
	t := time.Date(year, month, day, hour, minute, second, nanosecond, loc)
	wall := time.Date(year, month, day, hour, minute, second, nanosecond, time.UTC)
	// The offsets in play are those of the zone period t falls in and of its
	// neighbours.
	_, offset := t.Zone()
	offsets := []int{offset}
	start, end := t.ZoneBounds()
	if !start.IsZero() {
		_, o := start.Add(-time.Nanosecond).Zone()
		offsets = append(offsets, o)
	}
	if !end.IsZero() {
		_, o := end.Zone()
		offsets = append(offsets, o)
	}
	var best time.Time
	for _, o := range offsets {
		instant := wall.Add(-time.Duration(o) * time.Second)
		local := instant.In(loc)
		if local.Year() == year && local.Month() == month && local.Day() == day &&
			local.Hour() == hour && local.Minute() == minute && local.Second() == second &&
			(best.IsZero() || instant.Before(best)) {
			best = instant
		}
	}
	if !best.IsZero() {
		return best.In(loc)
	}
	// In a gap the smallest offset, the one before it, gives the later instant.
	low := offsets[0]
	for _, o := range offsets {
		low = min(low, o)
	}
	return wall.Add(-time.Duration(low) * time.Second).In(loc)
}

// ParseClock reads a time of day as typed: 7:48am, 7:48 AM, 7.48 pm, 19:48,
// 7pm, 0748 or 7. A bare number is an hour, or hour and minutes from three
// digits. It reports false for text that is not a valid time.
func ParseClock(text string) (hour, minute int, ok bool) {
	text = strings.ToLower(strings.Join(strings.Fields(text), ""))
	text = strings.NewReplacer("a.m.", "am", "p.m.", "pm", ".", ":").Replace(text)
	meridiem := byte(0)
	for _, suffix := range []string{"am", "pm", "a", "p"} {
		if strings.HasSuffix(text, suffix) {
			meridiem = suffix[0]
			text = strings.TrimSuffix(text, suffix)
			break
		}
	}
	hh, mm, split := strings.Cut(text, ":")
	if !split {
		switch {
		case len(text) <= 2:
			hh, mm = text, "0"
		case len(text) <= 4:
			hh, mm = text[:len(text)-2], text[len(text)-2:]
		default:
			return 0, 0, false
		}
	}
	h, err1 := strconv.Atoi(hh)
	m, err2 := strconv.Atoi(mm)
	if err1 != nil || err2 != nil || hh == "" || mm == "" || len(hh) > 2 || len(mm) > 2 || h < 0 || m < 0 || m > 59 ||
		hh[0] == '+' || hh[0] == '-' || mm[0] == '+' || mm[0] == '-' {
		return 0, 0, false
	}
	switch {
	case meridiem != 0:
		if h < 1 || h > 12 {
			return 0, 0, false
		}
		h %= 12
		if meridiem == 'p' {
			h += 12
		}
	case h > 23:
		return 0, 0, false
	}
	return h, m, true
}

// TimeField is a text field for the time of day in value, with a clock icon.
// Typing accepts what ParseClock reads and updates value as soon as it
// parses, keeping its date, seconds and location; text that does not parse
// stays while the field has focus and shows as invalid, then the field
// returns to the time on blur or Enter. Up and Down move by Step minutes,
// wrapping within the day. The returned control's OnChange runs when the user
// changes the time. Label names the field.
func TimeField(value *ui.Signal[time.Time], opts ...TimeFieldOptions) *TimeControl {
	if value == nil {
		panic("components.TimeField: nil time")
	}
	if len(opts) > 1 {
		panic("components.TimeField: at most one options value required")
	}
	var o TimeFieldOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	step := max(o.Step, 1)
	region, locale := formats()
	cycle := region.HourCycle
	switch o.Layout {
	case TimeLayout12:
		cycle = 12
	case TimeLayout24:
		cycle = 24
	}
	format := func(t time.Time) string {
		return i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: "jm", HourCycle: cycle})
	}
	out := &TimeControl{}
	text := ui.NewSignal(format(value.Peek()))
	// An external change rewrites the text, but not the typing that caused it.
	ui.Watch(value.Get, func(v, _ time.Time) {
		if h, m, ok := ParseClock(text.Peek()); !ok || h != v.Hour() || m != v.Minute() {
			text.Set(format(v))
		}
	})
	apply := func(hour, minute int) {
		if timePickerSet(value, hour, minute) && out.onChange != nil {
			out.onChange()
		}
	}
	input := TextBox(text, TextBoxOptions{LeadingIcon: lucide.Clock(), Keyboard: ui.KeyboardNumber})
	input.OnChange(func() {
		if h, m, ok := ParseClock(text.Peek()); ok {
			apply(h, m)
		}
	})
	restore := func() { text.Set(format(value.Peek())) }
	input.OnSubmit(restore)
	input.OnFocus(func(in bool) {
		if !in {
			restore()
		}
	})
	move := func(delta int) {
		current := value.Peek()
		minutes := ((current.Hour()*60+current.Minute()+delta)%1440 + 1440) % 1440
		apply(minutes/60, minutes%60)
		restore()
	}
	input.OnShortcut(0, ui.KeyUp, func() { move(step) })
	input.OnShortcut(0, ui.KeyDown, func() { move(-step) })
	input.Element.Invalid(func() bool { _, _, ok := ParseClock(text.Get()); return !ok })
	out.Element = input.Element
	return out
}
