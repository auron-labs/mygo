package components

import (
	"testing"
	"time"

	"github.com/auron-labs/mygo/ui"
)

func TestCalendarViewNavigation(t *testing.T) {
	for _, dark := range []bool{false, true} {
		original := time.Date(2024, 1, 31, 12, 0, 0, 0, time.UTC)
		value := ui.NewSignal(original)
		changes := 0
		var bounds ui.Rect
		tt := ui.NewTester(func() {
			view := Calendar(value).OnChange(func() { changes++ })
			view.DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
		}, 400, 400)
		tt.SetDark(dark)
		tt.SetPreferences(ui.Preferences{TextScale: 1.25})
		initial := bounds
		click := func(label string) {
			t.Helper()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if bounds != initial {
				t.Fatalf("view changed size: %+v, %+v", initial, bounds)
			}
		}
		click("Choose month")
		if !tt.HasText("Jan") || !tt.HasText("Dec") {
			t.Fatal("missing month grid")
		}
		click("Next year")
		if !tt.HasText("2025") {
			t.Fatal("month page did not advance by year")
		}
		click("Choose year")
		if !tt.HasText("2016") || !tt.HasText("2027") {
			t.Fatal("missing year grid")
		}
		click("Next years")
		if !tt.HasText("2028") || !tt.HasText("2039") {
			t.Fatal("year page did not advance by twelve years")
		}
		click("Previous years")
		click("2024")
		click("February 2024")
		if changes != 0 || value.Peek() != original {
			t.Fatal("view navigation committed a date")
		}
		tt.Key(0, ui.KeyEnter)
		if value.Peek().Format("2006-01-02") != "2024-02-29" || changes != 1 {
			t.Fatalf("month selection failed to clamp day: %s", value.Peek())
		}
		click("Choose month")
		click("Choose year")
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyEnter)
		if value.Peek().Format("2006-01-02") != "2025-03-28" || changes != 2 {
			t.Fatalf("keyboard drill-down: %s, changes %d", value.Peek(), changes)
		}
		click("Choose month")
		click("Choose year")
		click("Today")
		today := calendarDay(time.Now().In(value.Peek().Location()))
		if !tt.HasText(today.Format("January 2006")) || changes != 2 {
			t.Fatal("Today should navigate without choosing")
		}
		tt.Key(0, ui.KeyEnter)
		if v := value.Peek(); !calendarDay(v).Equal(today) || v.Hour() != 12 {
			t.Fatalf("Today cursor: %s", v)
		}
	}
}

func TestCalendarPickerViewNavigation(t *testing.T) {
	value := ui.NewSignal(time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC))
	tt := ui.NewTester(func() { CalendarPicker(value).Label("Date") }, 400, 400)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("Date")
	click("Choose month")
	click("Choose year")
	click("2025")
	click("March 2025")
	click("March 15, 2025")
	if value.Peek().Format("2006-01-02") != "2025-03-15" {
		t.Fatal(value.Peek())
	}
	if _, ok := tt.Find("Today"); ok {
		t.Fatal("date selection did not dismiss picker")
	}
	click("Date")
	click("Choose month")
	tt.Key(0, ui.KeyEscape)
	click("Date")
	if _, ok := tt.Find("Choose month"); !ok {
		t.Fatal("picker did not reopen in day view")
	}
}

func TestCalendarDisabledNavigation(t *testing.T) {
	value := ui.NewSignal(time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC))
	tt := ui.NewTester(func() {
		ui.Column().Disabled(true).Children(func() { Calendar(value) })
	}, 400, 400)
	for _, label := range []string{"Choose month", "Today", "Next month"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		_, months := tt.Find("Month selection")
		if !tt.HasText("January 2024") || months {
			t.Fatal("disabled navigation changed view")
		}
	}
}

func TestCalendarPickerDisablingCloses(t *testing.T) {
	value := ui.NewSignal(time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC))
	disabled := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Column().Disabled(disabled).Children(func() { CalendarPicker(value).Label("Date") })
	}, 400, 400)
	if err := tt.Click("Date"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Choose month"); !ok {
		t.Fatal("picker did not open")
	}
	disabled.Set(true)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Choose month"); ok {
		t.Fatal("disabling did not close the calendar")
	}
}
