package components

import (
	"fmt"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CalendarControl exposes layout on Element and the date changes of its user.
// Keep this handle to call OnChange after applying Element methods, which
// return ui.Element.
type CalendarControl struct {
	ui.Element
	onChange []func()
	// onChoose runs as a day is picked, even the one already chosen.
	onChoose func()
}

// OnChange runs fn after the user selects another date, not as the cursor
// moves.
func (c *CalendarControl) OnChange(fn func()) *CalendarControl {
	c.onChange = append(c.onChange, fn)
	return c
}

func (c *CalendarControl) changed() {
	for _, fn := range c.onChange {
		fn()
	}
}

func calendarDay(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

func calendarMonth(d time.Time, delta int) time.Time {
	first := time.Date(d.Year(), d.Month()+time.Month(delta), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(d.Day(), last)-1)
}

// calendarWithDay returns value on day, keeping its time of day and location.
func calendarWithDay(value, day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), value.Hour(), value.Minute(), value.Second(), value.Nanosecond(), value.Location())
}

type calendarView uint8

const (
	calendarDays calendarView = iota
	calendarMonths
	calendarYears
)

type calendarState struct {
	cursor *ui.Signal[time.Time]
	view   *ui.Signal[calendarView]
	last   time.Time
}

func calendarYearStart(year int) int { return year - ((year%12 + 12) % 12) }

func (st *calendarState) page(delta int) {
	months := 1
	switch st.view.Peek() {
	case calendarMonths:
		months = 12
	case calendarYears:
		months = 144
	}
	st.cursor.Set(calendarMonth(st.cursor.Peek(), delta*months))
}

// key moves the cursor, or the page of a month or year grid, for a key
// pressed in the calendar, and reports whether it took the key. Selecting a
// date is left to the caller.
func (st *calendarState) key(k ui.Key, choose func(time.Time)) bool {
	cursor := st.cursor.Peek()
	if view := st.view.Peek(); view != calendarDays {
		delta := 0
		switch k {
		case ui.KeyLeft:
			delta = -1
		case ui.KeyRight:
			delta = 1
		case ui.KeyUp:
			delta = -3
		case ui.KeyDown:
			delta = 3
		case ui.KeyPageUp:
			st.page(-1)
		case ui.KeyPageDown:
			st.page(1)
		case ui.KeyEnter, ui.KeySpace:
			st.view.Set(view - 1)
		default:
			return false
		}
		if view == calendarYears {
			delta *= 12
		}
		if delta != 0 {
			st.cursor.Set(calendarMonth(cursor, delta))
		}
		return true
	}
	switch k {
	case ui.KeyLeft:
		st.cursor.Set(cursor.AddDate(0, 0, -1))
	case ui.KeyRight:
		st.cursor.Set(cursor.AddDate(0, 0, 1))
	case ui.KeyUp:
		st.cursor.Set(cursor.AddDate(0, 0, -7))
	case ui.KeyDown:
		st.cursor.Set(cursor.AddDate(0, 0, 7))
	case ui.KeyPageUp:
		st.cursor.Set(calendarMonth(cursor, -1))
	case ui.KeyPageDown:
		st.cursor.Set(calendarMonth(cursor, 1))
	case ui.KeyHome:
		st.cursor.Set(cursor.AddDate(0, 0, 1-cursor.Day()))
	case ui.KeyEnd:
		st.cursor.Set(time.Date(cursor.Year(), cursor.Month()+1, 0, 0, 0, 0, 0, time.UTC))
	case ui.KeyEnter, ui.KeySpace:
		choose(cursor)
	default:
		return false
	}
	return true
}

// calendarMetrics is the size of a calendar's parts. The cell takes the
// height of a day's type, so a larger text scale grows the grid rather than
// clipping the numbers inside their cells. A coarse pointer takes TouchMin's
// square, which a phone window still fits: 7 cells and the gaps come to about
// 311 of its 390 DIPs.
type calendarMetrics struct {
	cellW, cellH, headerH, weekdayH, gap, margin, height float32
}

func measureCalendar() calendarMetrics {
	t := ui.Current().Theme()
	line := ui.ShapeText("88", s.FontSize(t.Rem(1)), 0).Height
	titleLine := ui.ShapeText("August 2006", s.Of(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold)), 0).Height
	touch := TouchMin()
	m := calendarMetrics{
		cellW:    max(t.Space(8), line, touch),
		cellH:    max(t.Space(7), line+2, touch),
		headerH:  max(t.Space(8), titleLine+2, touch),
		weekdayH: max(t.Space(4), line),
		gap:      t.Space(.5),
		margin:   t.Space(2),
	}
	// All three views reserve the day grid's full height.
	m.height = max(t.Space(62), m.headerH+m.weekdayH+6*m.cellH+7*m.gap+2*m.margin)
	return m
}

// Calendar builds the six-week view (Monday-first by default) used inside
// CalendarPicker. Arrows move its cursor; Page Up/Down change months with day
// clamping; Home/End move to month boundaries. Enter/Space or a day click selects
// a date, preserving its time and location. Navigation alone does not select.
// Click the title to switch from days to months, then to a twelve-year grid.
// Choose a year to open months, and a month to open days. In these grids,
// arrows move by cell and Page Up/Down changes pages. Today returns to today's
// day view without committing a value. All modes retain the same size, which
// grows with the desktop's text scale and otherwise keeps MyGo's spacing.
// Disable a parent to disable the calendar.
func Calendar(value *ui.Signal[time.Time]) *CalendarControl {
	if value == nil {
		panic("components.Calendar: nil date")
	}
	words := localized()
	metrics := ui.NewMemo(measureCalendar)
	sized := func(attrs func(m calendarMetrics) s.Attr) s.Attr {
		return s.Dynamic(func() s.Attr { return attrs(metrics.Get()) })
	}
	out := &CalendarControl{Element: ui.Column().Focusable().Role(ui.RoleTable).Style(s.AlignSelf(s.Start), s.NoShrink(true),
		sized(func(m calendarMetrics) s.Attr { return s.Of(s.MinWidth(m.cellW*7), s.Height(m.height), s.Gap(m.gap)) }))}
	st := &calendarState{cursor: ui.NewSignal(calendarDay(value.Peek())), view: ui.NewSignal(calendarDays), last: value.Peek()}
	ui.Watch(value.Get, func(v, _ time.Time) {
		if v != st.last {
			st.cursor.Set(calendarDay(v))
			st.view.Set(calendarDays)
			st.last = v
		}
	})
	choose := func(d time.Time) {
		st.cursor.Set(d)
		if next := calendarWithDay(value.Peek(), d); !next.Equal(value.Peek()) {
			st.last = next
			value.Set(next)
			out.changed()
		}
		if out.onChoose != nil {
			out.onChoose()
		}
	}
	out.OnKey(func(ev ui.KeyEvent) bool { return ev.Mods == 0 && out.Focused() && st.key(ev.Key, choose) })
	out.Label(func() string {
		switch st.view.Get() {
		case calendarDays:
			return words.date(st.cursor.Get(), "January 2006")
		case calendarYears:
			return words.YearSelection
		}
		return words.MonthSelection
	}).Value(func() string {
		cursor := st.cursor.Get()
		switch st.view.Get() {
		case calendarDays:
			return words.date(cursor, "January 2, 2006")
		case calendarYears:
			return fmt.Sprint(cursor.Year())
		}
		return words.date(cursor, "January 2006")
	})
	out.Children(func() {
		calendarHeader(out, st, value, words, sized)
		ui.DynamicOn(st.view.Get, func(view calendarView) {
			if view != calendarDays {
				calendarPeriodGrid(out, st, value, view)
				return
			}
			calendarDayGrid(out, st, value, words, sized, choose)
		})
	})
	dimmed(out.Element)
	return out
}

func calendarHeader(out *CalendarControl, st *calendarState, value *ui.Signal[time.Time], words localization, sized func(func(calendarMetrics) s.Attr) s.Attr) {
	touchSized := themed(func(t *ui.Theme) s.Attr {
		touch := TouchMin()
		return s.Of(s.Width(max(t.Space(7), touch)), s.Height(max(t.Space(8), touch)), s.Padding(t.Space(1.5)))
	})
	pick := func(days, months, years string) func() string {
		return func() string {
			switch st.view.Get() {
			case calendarMonths:
				return months
			case calendarYears:
				return years
			}
			return days
		}
	}
	title := func() string {
		cursor := st.cursor.Get()
		switch st.view.Get() {
		case calendarMonths:
			return cursor.Format("2006")
		case calendarYears:
			first := calendarYearStart(cursor.Year())
			return fmt.Sprintf("%d–%d", first, first+11)
		}
		return words.date(cursor, "January 2006")
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), sized(func(m calendarMetrics) s.Attr {
		return s.Of(s.Height(m.headerH), s.Margin(0, 0, m.margin, 0))
	})).Children(func() {
		heading := Button("", ButtonGhost).Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Padding(0), s.Justify(s.Start), s.Background(s.Transparent),
			themed(func(t *ui.Theme) s.Attr { return s.MinHeight(t.Space(8)) })).Label(pick(words.ChooseMonth, words.ChooseYear, words.ChooseYear))
		heading.Children(func() {
			ui.Text(title).Style(s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Bold))
		})
		heading.OnClick(func() {
			if view := st.view.Peek(); view < calendarYears {
				st.view.Set(view + 1)
			}
			out.Focus()
		})
		today := Button("", ButtonGhost).Style(touchSized).Label(words.Today)
		today.Children(func() { Icon(lucide.RotateCcw()) })
		today.OnClick(func() {
			st.cursor.Set(calendarDay(time.Now().In(value.Peek().Location())))
			st.view.Set(calendarDays)
			out.Focus()
		})
		nav := func(label func() string, delta int, icon *ui.SVG) {
			b := Button("", ButtonGhost).Style(touchSized).Label(label)
			b.Children(func() { Icon(icon) })
			b.OnClick(func() {
				st.page(delta)
				out.Focus()
			})
		}
		nav(pick(words.PreviousMonth, words.PreviousYear, words.PreviousYears), -1, lucide.ChevronLeft())
		nav(pick(words.NextMonth, words.NextYear, words.NextYears), 1, lucide.ChevronRight())
	})
}

// calendarDayGrid is the six weeks of the cursor's month. Its 42 cells stay
// as the cursor moves between months and follow the days they show.
func calendarDayGrid(out *CalendarControl, st *calendarState, value *ui.Signal[time.Time], words localization, sized func(func(calendarMetrics) s.Attr) s.Attr, choose func(time.Time)) {
	c := ui.Current()
	month := ui.NewMemo(func() time.Time {
		cursor := st.cursor.Get()
		return time.Date(cursor.Year(), cursor.Month(), 1, 0, 0, 0, 0, time.UTC)
	})
	start := ui.NewMemo(func() time.Time {
		first := month.Get()
		return first.AddDate(0, 0, -((int(first.Weekday()) - int(words.firstWeekday()) + 7) % 7))
	})
	ui.Row().Style(sized(func(m calendarMetrics) s.Attr {
		return s.Of(s.Height(m.weekdayH), s.Margin(0, 0, m.margin, 0))
	})).Children(func() {
		for col := range 7 {
			label := words.Weekdays[(int(words.firstWeekday())+col)%7]
			ui.Text(label).Style(s.SingleLine(true), s.TextAlign(s.Center), s.TextColor(s.Palette.TextMuted),
				sized(func(m calendarMetrics) s.Attr { return s.Width(m.cellW) })).Role(ui.RoleColumnHeader)
		}
	})
	var cells [42]ui.Element
	for week := range 6 {
		ui.Row().Style(sized(func(m calendarMetrics) s.Attr { return s.MinHeight(m.cellH) })).Role(ui.RoleRow).Children(func() {
			for col := range 7 {
				index := week*7 + col
				day := ui.NewMemo(func() time.Time { return start.Get().AddDate(0, 0, index) })
				selected := ui.NewMemo(func() bool { return day.Get().Equal(calendarDay(value.Get())) })
				cell := calendarCell(func() string { return words.date(day.Get(), "January 2, 2006") }, func() string { return fmt.Sprint(day.Get().Day()) }, selected,
					s.Dynamic(func() s.Attr {
						d := day.Get()
						if selected.Get() {
							return buttonFace(c.Theme(), ButtonPrimary)
						}
						var look []s.Attr
						if d.Month() != month.Get().Month() {
							look = append(look, s.TextColor(s.Palette.TextMuted))
						}
						if d.Equal(st.cursor.Get()) {
							look = append(look, s.Background(s.Palette.SurfaceHover))
						}
						if d.Equal(calendarDay(time.Now().In(value.Get().Location()))) {
							look = append(look, s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
						}
						return s.Of(look...)
					}), sized(func(m calendarMetrics) s.Attr { return s.Of(s.Width(m.cellW), s.MinHeight(m.cellH)) }))
				cell.OnClick(func() { choose(day.Peek()) })
				cells[index] = cell
			}
		})
	}
	ui.Effect(func() {
		first, cursor := start.Get(), st.cursor.Get()
		if index := int(calendarDay(cursor).Sub(first).Hours() / 24); index >= 0 && index < len(cells) {
			out.ActiveDescendant(cells[index])
		}
	})
}

// calendarPeriodGrid is the twelve months of the cursor's year, or the twelve
// years from the cursor's, in four rows of three.
func calendarPeriodGrid(out *CalendarControl, st *calendarState, value *ui.Signal[time.Time], view calendarView) {
	words := localized()
	years := view == calendarYears
	// target is the cursor the cell at index sets, at the same day of its month.
	target := func(index int) time.Time {
		cursor := st.cursor.Get()
		if years {
			return calendarMonth(cursor, (calendarYearStart(cursor.Year())+index-cursor.Year())*12)
		}
		return calendarMonth(cursor, index+1-int(cursor.Month()))
	}
	gap := themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(1)) })
	var cells [12]ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), gap).Children(func() {
		for row := range 4 {
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), gap).Role(ui.RoleRow).Children(func() {
				for col := range 3 {
					index := row*3 + col
					selected := ui.NewMemo(func() bool {
						if years {
							return value.Get().Year() == calendarYearStart(st.cursor.Get().Year())+index
						}
						return value.Get().Year() == st.cursor.Get().Year() && int(value.Get().Month()) == index+1
					})
					label := func() string {
						if years {
							return fmt.Sprint(calendarYearStart(st.cursor.Get().Year()) + index)
						}
						return words.date(target(index), "January 2006")
					}
					text := label
					if !years {
						text = func() string { return words.date(target(index), "Jan") }
					}
					cell := calendarCell(label, text, selected, s.Dynamic(func() s.Attr {
						if selected.Get() || !calendarAtCursor(st.cursor.Get(), index, years) {
							return s.Of()
						}
						return s.Background(s.Palette.SurfaceHover)
					}), s.Of(s.Width(0), s.Grow(1), s.Height(s.Fill)))
					cell.OnClick(func() {
						st.cursor.Set(target(index))
						st.view.Set(view - 1)
						out.Focus()
					})
					cells[index] = cell
				}
			})
		}
	})
	ui.Effect(func() {
		for index, cell := range cells {
			if calendarAtCursor(st.cursor.Get(), index, years) {
				out.ActiveDescendant(cell)
			}
		}
	})
}

// calendarAtCursor reports whether the grid cell at index holds the cursor.
func calendarAtCursor(cursor time.Time, index int, years bool) bool {
	if years {
		return cursor.Year() == calendarYearStart(cursor.Year())+index
	}
	return int(cursor.Month()) == index+1
}

// calendarCell is a day, month or year button, filled as the accent while
// selected.
func calendarCell(label, text func() string, selected *ui.Memo[bool], look, size s.Attr) ui.Element {
	cell := Button("", ButtonGhost).Style(s.Padding(0), look, size).Label(label).Checked(selected)
	cell.Children(func() { ui.Text(text).Style(s.SingleLine(true)) })
	return cell
}

// CalendarPicker displays a leading calendar icon and an ISO date. Click,
// Enter or Space opens Calendar in a dismissible Popover; choosing a date closes
// it and restores trigger focus, including when choosing the existing date.
// Escape/outside press cancel navigation. The application owns value; selection
// preserves its time of day and location. OnChange excludes opening/navigation.
// Disable a parent to disable the picker; Label names the trigger.
func CalendarPicker(value *ui.Signal[time.Time]) *CalendarControl {
	if value == nil {
		panic("components.CalendarPicker: nil date")
	}
	words := localized()
	out := &CalendarControl{Element: pickerTrigger(lucide.CalendarDays())}
	open := ui.NewSignal(false)
	out.OnClick(func() { open.Set(!open.Peek()) })
	closeWhenDisabled(out.Element, open)
	Popover(out.Element, open, func(panel ui.Element) {
		panel.Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Padding(t.Space(3)), s.Gap(0)) }))
		view := Calendar(value)
		view.AutoFocus()
		view.OnChange(out.changed)
		view.onChoose = func() {
			open.Set(false)
			out.Focus()
		}
	})
	iso := func() string { return words.date(value.Get(), "2006-01-02") }
	out.Children(func() {
		ui.Text(iso).Style(s.SingleLine(true), s.FontFeatures("tnum"))
	})
	out.Value(iso)
	return out
}
