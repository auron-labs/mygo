package components

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/auron-labs/mygo/ui"
)

func TestParseClock(t *testing.T) {
	for _, c := range []struct {
		in   string
		h, m int
		ok   bool
	}{
		{"7:48am", 7, 48, true}, {"7:48 AM", 7, 48, true}, {"7.48 pm", 19, 48, true}, {"19:48", 19, 48, true},
		{"7pm", 19, 0, true}, {"0748", 7, 48, true}, {"748", 7, 48, true}, {"7", 7, 0, true}, {"12am", 0, 0, true},
		{"12:30 pm", 12, 30, true}, {"7:48 a.m.", 7, 48, true}, {" 23:59 ", 23, 59, true}, {"0", 0, 0, true},
		{"", 0, 0, false}, {"24:00", 0, 0, false}, {"13pm", 0, 0, false}, {"0pm", 0, 0, false}, {"7:60", 0, 0, false},
		{"7:", 0, 0, false}, {"abc", 0, 0, false}, {"12345", 0, 0, false}, {"-1:30", 0, 0, false}, {"7:4:5", 0, 0, false},
	} {
		h, m, ok := ParseClock(c.in)
		if ok != c.ok || (ok && (h != c.h || m != c.m)) {
			t.Errorf("ParseClock(%q) = %d:%d %v, want %d:%d %v", c.in, h, m, ok, c.h, c.m, c.ok)
		}
	}
}

func TestCivilTime(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip(err)
	}
	for _, c := range []struct {
		name string
		loc  *time.Location
		y    int
		mo   time.Month
		d    int
		h, m int
		want string // RFC 3339
	}{
		{"new york gap", ny, 2024, 3, 10, 2, 30, "2024-03-10T03:30:00-04:00"},
		{"new york gap start", ny, 2024, 3, 10, 2, 0, "2024-03-10T03:00:00-04:00"},
		{"new york before gap", ny, 2024, 3, 10, 1, 59, "2024-03-10T01:59:00-05:00"},
		{"new york after gap", ny, 2024, 3, 10, 3, 0, "2024-03-10T03:00:00-04:00"},
		{"new york ambiguous", ny, 2024, 11, 3, 1, 30, "2024-11-03T01:30:00-04:00"},
		{"new york after ambiguous", ny, 2024, 11, 3, 2, 0, "2024-11-03T02:00:00-05:00"},
		{"berlin gap", berlin, 2024, 3, 31, 2, 30, "2024-03-31T03:30:00+02:00"},
		{"berlin ambiguous", berlin, 2024, 10, 27, 2, 30, "2024-10-27T02:30:00+02:00"},
		{"berlin ordinary", berlin, 2024, 7, 1, 12, 0, "2024-07-01T12:00:00+02:00"},
	} {
		got := civilTime(c.y, c.mo, c.d, c.h, c.m, 0, 0, c.loc)
		if got.Format(time.RFC3339) != c.want || got.Location() != c.loc {
			t.Errorf("%s: %s in %v, want %s", c.name, got.Format(time.RFC3339), got.Location(), c.want)
		}
	}
	// Fixed zones and UTC pass through.
	if got := civilTime(2024, 2, 29, 12, 30, 5, 7, time.UTC); !got.Equal(time.Date(2024, 2, 29, 12, 30, 5, 7, time.UTC)) {
		t.Fatal(got)
	}
}

func TestPickersAcrossDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	value := ui.NewSignal(time.Date(2024, 3, 10, 1, 0, 0, 0, ny))
	timePickerSet(value, 2, 30)
	if got := value.Peek().Format(time.RFC3339); got != "2024-03-10T03:30:00-04:00" {
		t.Fatal(got)
	}
	got := calendarWithDay(time.Date(2024, 3, 9, 2, 30, 0, 0, ny), time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC))
	if got.Format(time.RFC3339) != "2024-03-10T03:30:00-04:00" {
		t.Fatal(got)
	}
}

func TestTimeField(t *testing.T) {
	loc := time.FixedZone("Test", 3600)
	value := ui.NewSignal(time.Date(2024, 2, 29, 13, 7, 9, 5, loc))
	changes := 0
	layout := TimeLayout12
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			field := TimeField(value, TimeFieldOptions{Layout: layout, Step: 5}).OnChange(func() { changes++ })
			field.Label("Start")
			Button("Other", ButtonOutline)
		})
	}, 300, 120)
	text := func() string {
		info, _ := tt.AccessNamed("Start")
		return info.Value
	}
	invalid := func() bool {
		info, _ := tt.AccessNamed("Start")
		return info.Invalid
	}
	if got := text(); got != "1:07 PM" {
		t.Fatalf("shown %q", got)
	}
	if err := tt.Focus("Start"); err != nil {
		t.Fatal(err)
	}
	selectAll := func() {
		tt.Key(textShortcutModifier(), ui.KeyA)
	}
	selectAll()
	tt.Type("7.48 pm")
	if got := value.Peek(); got.Format(time.RFC3339Nano) != "2024-02-29T19:48:09.000000005+01:00" || changes != 1 {
		t.Fatalf("typed: %v, changes %d", got, changes)
	}
	if got := text(); got != "7.48 pm" || invalid() {
		t.Fatalf("typing was rewritten: %q invalid=%v", got, invalid())
	}
	selectAll()
	tt.Type("99")
	if !invalid() || value.Peek().Hour() != 19 {
		t.Fatalf("invalid text: invalid=%v value=%v", invalid(), value.Peek())
	}
	if got := text(); got != "99" {
		t.Fatalf("invalid text lost while focused: %q", got)
	}
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	if got := text(); got != "7:48 PM" || invalid() {
		t.Fatalf("blur: %q invalid=%v", got, invalid())
	}
	// Steps wrap within the day, keeping the date.
	if err := tt.Focus("Start"); err != nil {
		t.Fatal(err)
	}
	value.Set(time.Date(2024, 2, 29, 23, 58, 0, 0, loc))
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if got := value.Peek(); got.Format("2006-01-02 15:04") != "2024-02-29 00:03" {
		t.Fatalf("up: %v", got)
	}
	if got := text(); got != "12:03 AM" {
		t.Fatalf("after up: %q", got)
	}
	tt.Key(0, ui.KeyDown)
	if got := value.Peek(); got.Format("2006-01-02 15:04") != "2024-02-29 23:58" {
		t.Fatalf("down: %v", got)
	}
	// An application's change replaces the text.
	value.Set(time.Date(2024, 2, 29, 8, 5, 0, 0, loc))
	tt.Frame()
	if got := text(); got != "8:05 AM" {
		t.Fatalf("external: %q", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestTimeFieldLayouts(t *testing.T) {
	value := ui.NewSignal(time.Date(2024, 2, 29, 13, 7, 0, 0, time.UTC))
	for layout, want := range map[TimeLayout]string{TimeLayout12: "1:07 PM", TimeLayout24: "13:07"} {
		tt := ui.NewTester(func() { TimeField(value, TimeFieldOptions{Layout: layout}).Label("T") }, 300, 80)
		if info, _ := tt.AccessNamed("T"); info.Value != want {
			t.Errorf("layout %d: %q, want %q", layout, info.Value, want)
		}
	}
}
