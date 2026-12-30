package components

import (
	"slices"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/auron-labs/mygo/i18n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TimelineEvent is something that happened, on an ActivityTimeline.
type TimelineEvent struct {
	// ID identifies the event; IDs must be nonempty and unique.
	ID string
	// At is when it happened. Its day and time show in its own location, so
	// give times stored in UTC as At.Local().
	At    time.Time
	Title string
	// Description is a quiet line under the title, such as who did it.
	Description string
	// Icon marks the event on the rail; nil draws a dot.
	Icon *ui.SVG
	// Tone colors the event's mark.
	Tone BadgeTone
	// Detail builds what the event shows as it opens; nil leaves the event a
	// plain row. Content that changes reads its signals here: replacing
	// Detail alone does not rebuild an event already shown.
	Detail func()
}

// Equal reports whether e shows as o does, apart from what Detail builds.
func (e TimelineEvent) Equal(o TimelineEvent) bool {
	return e.ID == o.ID && e.At.Equal(o.At) && e.At.Location() == o.At.Location() && e.Title == o.Title &&
		e.Description == o.Description && e.Icon == o.Icon && e.Tone == o.Tone && (e.Detail == nil) == (o.Detail == nil)
}

// TimelineEvents is what an ActivityTimeline takes as its events: the events,
// or a function, signal or memo giving them, which the timeline follows.
type TimelineEvents interface {
	[]TimelineEvent | func() []TimelineEvent | *ui.Signal[[]TimelineEvent] | *ui.Memo[[]TimelineEvent]
}

// ActivityTimelineOptions configures an ActivityTimeline.
type ActivityTimelineOptions struct {
	// Label names the timeline for assistive technology.
	Label string
	// Multiple lets several events stay open. By default opening one closes
	// the others.
	Multiple bool
	// Now is the time "Today" and "Yesterday" are told by; nil uses the
	// clock as the rows are built. Read a signal here to move the headings on
	// at midnight in a window that stays open.
	Now func() time.Time
}

// timelineRow is a day's heading, when day is set, or an event.
type timelineRow struct {
	key         string
	day         time.Time
	event       TimelineEvent
	first, last bool
}

func (r timelineRow) Equal(o timelineRow) bool {
	return r.key == o.key && r.day.Equal(o.day) && r.first == o.first && r.last == o.last && r.event.Equal(o.event)
}

// ActivityTimeline shows events on a vertical rail, the newest first, those of
// the same time in the order given, grouped by day: an audit log, or the history of a record. An event with Detail is a
// button that opens it in place. It builds every event, so page long histories
// and put it in a ScrollView.
func ActivityTimeline[E TimelineEvents](events E, options ...ActivityTimelineOptions) ui.Element {
	if len(options) > 1 {
		panic("components.ActivityTimeline: at most one options value")
	}
	var o ActivityTimelineOptions
	if len(options) == 1 {
		o = options[0]
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	// open outlives the rows, which are built again as their events change.
	open := map[string]*ui.Signal[bool]{}
	opened := func(id string) *ui.Signal[bool] {
		if open[id] == nil {
			open[id] = ui.NewSignal(false)
		}
		return open[id]
	}
	read := timelineEventsOf(events)
	e := ui.Column().Role(ui.RoleList).Style(s.MinWidth(0))
	if o.Label != "" {
		e.Label(o.Label)
	}
	e.Children(func() {
		ui.For(func() []timelineRow { return timelineRows(read()) }, func(r timelineRow) string { return r.key }, func(r timelineRow) {
			if r.event.ID == "" {
				timelineDay(r, o.Now)
				return
			}
			isOpen := opened(r.event.ID)
			timelineEvent(r, isOpen, func() {
				if o.Multiple || !isOpen.Peek() {
					return
				}
				for _, other := range open {
					if other != isOpen {
						other.Set(false)
					}
				}
			})
		})
	})
	return e
}

func timelineEventsOf[E TimelineEvents](events E) func() []TimelineEvent {
	switch x := any(events).(type) {
	case func() []TimelineEvent:
		return x
	case *ui.Signal[[]TimelineEvent]:
		return x.Get
	case *ui.Memo[[]TimelineEvent]:
		return x.Get
	}
	list := any(events).([]TimelineEvent)
	return func() []TimelineEvent { return list }
}

// timelineRows orders events from the newest and heads each day's.
func timelineRows(events []TimelineEvent) []timelineRow {
	events = slices.Clone(events)
	slices.SortStableFunc(events, func(a, b TimelineEvent) int { return b.At.Compare(a.At) })
	var rows []timelineRow
	days := map[string]bool{}
	for _, ev := range events {
		// Events in different locations can come back to a day already headed,
		// which stays one group.
		if day := ev.At.Format(time.DateOnly); !days[day] {
			days[day] = true
			rows = append(rows, timelineRow{key: "day:" + day, day: ev.At})
		}
		rows = append(rows, timelineRow{key: "event:" + ev.ID, event: ev})
	}
	if len(rows) > 0 {
		rows[0].first, rows[len(rows)-1].last = true, true
	}
	return rows
}

// Geometry of the rail in theme spacing units: the width of its column, the
// height of a row's first line, which its mark is centered on, and the marks.
const (
	timelineRail = 8
	timelineLine = 8
	timelineIcon = 7
	timelineDot  = 2.5
)

func timelineDay(r timelineRow, now func() time.Time) {
	ui.Row().Style(s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(3)) })).Children(func() {
		timelineMark(r, nil)
		ui.Text(func() string { return dayHeading(r.day, now()) }).Role(ui.RoleHeading).Style(
			s.FontWeight(600), s.SingleLine(true), s.TextColor(s.Palette.TextMuted), s.AlignSelf(s.Center),
			themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.85)) }))
	})
}

// dayHeading writes day as "Today", "Yesterday" or its date, with its year
// only when it is not now's.
func dayHeading(day, now time.Time) string {
	_, locale := formats()
	now = now.In(day.Location())
	// Dates are counted in UTC, where every day has 24 hours.
	date := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	if ago := int(date(now).Sub(date(day)).Hours() / 24); ago == 0 || ago == 1 {
		text := i18n.FormatRelativeTime(locale, float64(-ago), i18n.RelativeDay, i18n.RelativeTimeOptions{Auto: true})
		first, size := utf8.DecodeRuneInString(text)
		return string(unicode.ToUpper(first)) + text[size:]
	}
	skeleton := "yMMMMEEEEd"
	if day.Year() == now.Year() {
		skeleton = "MMMMEEEEd"
	}
	return i18n.FormatDate(locale, day, i18n.DateOptions{Skeleton: skeleton})
}

func timelineEvent(r timelineRow, open *ui.Signal[bool], changed func()) {
	ev := r.event
	at := func() string {
		region, locale := formats()
		return i18n.FormatDate(locale, ev.At, i18n.DateOptions{Skeleton: "jm", HourCycle: region.HourCycle})
	}
	name := func() string {
		text := ev.Title
		if ev.Description != "" {
			text += ", " + ev.Description
		}
		return text + ", " + at()
	}
	ui.Row().Role(ui.RoleListItem).Style(s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(3)) })).Children(func() {
		timelineMark(r, ev.Icon)
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), themed(func(t *ui.Theme) s.Attr {
			return s.Padding(0, 0, t.Space(3), 0)
		})).Children(func() {
			summary := func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.MinWidth(0), themed(func(t *ui.Theme) s.Attr {
					return s.Of(s.Gap(t.Space(2)), s.MinHeight(t.Space(timelineLine)))
				})).Children(func() {
					Text(ev.Title).Style(s.FontWeight(s.Medium), s.Grow(1), s.Shrink(1), s.MinWidth(0))
					ui.Text(at).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true),
						themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.8)) }))
					if ev.Detail != nil {
						disclosureArrow(open, 0, 90)
					}
				})
				if ev.Description != "" {
					Text(ev.Description).Style(s.TextColor(s.Palette.TextMuted), themed(func(t *ui.Theme) s.Attr { return s.FontSize(t.Rem(.9)) }))
				}
			}
			if ev.Detail == nil {
				summary()
				return
			}
			p := ui.CollapsibleBase(open)
			p.Trigger.Label(name).BaseStyle(s.Direction(s.Vertical), s.MinWidth(0))
			p.Trigger.Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Radius(t.Radius), s.MinHeight(TouchMin())) }))
			p.Trigger.OnChange(changed).Children(summary)
			p.Panel(func(panel ui.Element) {
				disclosurePanel(s.Padding(8, 0, 4), s.Gap(8))(panel)
				ev.Detail()
			})
		})
	})
}

// timelineMark draws a row's part of the rail and its mark: a dot, or the
// icon on a tinted disc. The rail starts at the first row's mark and ends at
// the last one's.
func timelineMark(r timelineRow, icon *ui.SVG) {
	rail := ui.Column().AccessHidden(true).Style(s.NoShrink(true), s.Align(s.Center), s.AlignSelf(s.Stretch), themed(func(t *ui.Theme) s.Attr {
		return s.Of(s.Width(t.Space(timelineRail)), s.MinHeight(t.Space(timelineLine)))
	}))
	rail.Draw(func(p *ui.Painter, box ui.Rect) {
		t := p.Theme()
		x, y := box.X+box.W/2, box.Y+t.Space(timelineLine)/2
		top, bottom := box.Y, box.Y+box.H
		if r.first {
			top = y
		}
		if r.last {
			bottom = y
		}
		p.Fill(ui.Rect{X: x - .5, Y: top, W: 1, H: bottom - top}, t.Border, 0)
		if icon == nil {
			// The ring in the background's color sets the dot off the rail.
			d := t.Space(timelineDot)
			ring := d + t.Space(1)
			p.Fill(ui.Rect{X: x - ring/2, Y: y - ring/2, W: ring, H: ring}, t.Background, ring/2)
			p.Fill(ui.Rect{X: x - d/2, Y: y - d/2, W: d, H: d}, badgeTint(t, r.event.Tone), d/2)
		}
	})
	if icon == nil {
		return
	}
	rail.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), themed(func(t *ui.Theme) s.Attr {
			d := t.Space(timelineIcon)
			return s.Of(s.Width(d), s.Height(d), s.Radius(d/2), s.Margin((t.Space(timelineLine)-d)/2, 0, 0), emptyStateTile(t, r.event.Tone))
		})).Children(func() {
			Icon(icon).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(.875)), s.Height(t.Rem(.875))) }))
		})
	})
}
