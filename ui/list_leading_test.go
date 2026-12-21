package ui

import (
	"fmt"
	"testing"

	"github.com/auron-labs/mygo/style"
)

// leadingBox is a leading element h high, showing "Title".
func leadingBox(h float32) Element {
	return Box().Style(style.Height(h)).Children(func() {
		Text("Title")
	})
}

// TestListLeadingAtTopAndScrollsWithRows shows a leading element at the
// top of the list, with the rows below it, scrolling together, and only
// the rows in view made of a long list.
func TestListLeadingAtTopAndScrollsWithRows(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(10000), self, textRow).RowHeight(20).
			Style(style.Padding(0)).Leading(leadingBox(60))
	}, 300, 400)
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Fatalf("at the start the leading element is at %v (%v), want 0", r.Y, ok)
	}
	if r, ok := rowBox(l, 0); !ok || r.Y != 60 {
		t.Fatalf("at the start row 0 is at %v (%v), want 60", r.Y, ok)
	}
	if n := len(l.v.rows); n > 30 {
		t.Errorf("%d rows made of 10000", n)
	}
	if off, content, view := l.v.bar(); off != 0 || content != 60+10000*20 || view != 400 {
		t.Errorf("bar at the start: %v of %v in %v", off, content, view)
	}
	tt.MoveTo(Point{150, 30}) // over the leading element
	tt.Scroll(Point{150, 30}, 0, 25)
	if r, ok := tt.Find("Title"); !ok || r.Y != -25 {
		t.Errorf("scrolled 25: the leading element is at %v (%v), want -25", r.Y, ok)
	}
	if r, ok := rowBox(l, 0); !ok || r.Y != 35 {
		t.Errorf("scrolled 25: row 0 is at %v (%v), want 35", r.Y, ok)
	}
	if off, _, _ := l.v.bar(); off != 25 {
		t.Errorf("scrolled 25: bar offset %v", off)
	}
	tt.Scroll(Point{150, 30}, 0, 100)
	checkRows(t, l)
}

// TestListLeadingEndReached calls EndReached once the user scrolls to the
// end past a leading element, and not while scrolling the leading element
// alone.
func TestListLeadingEndReached(t *testing.T) {
	items := NewSignalFunc(ints(3), nil)
	var calls []int
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(items, self, textRow).RowHeight(20).
			Style(style.Padding(0)).Leading(leadingBox(300)).
			NearEnd(0).EndReached(func(last int) { calls = append(calls, last) })
	}, 300, 200)
	if len(calls) != 0 {
		t.Fatalf("called %v before scrolling", calls)
	}
	tt.MoveTo(Point{150, 100})
	// The rows are below the view still: scrolling the leading element
	// does not call EndReached.
	tt.Scroll(Point{150, 100}, 0, 50)
	tt.Frame()
	if len(calls) != 0 {
		t.Fatalf("called %v while only the leading element scrolled", calls)
	}
	tt.Scroll(Point{150, 100}, 0, 1000)
	tt.Frame()
	if len(calls) != 1 || calls[0] != 2 {
		t.Fatalf("called %v at the end, want [2]", calls)
	}
	if r, ok := rowBox(l, 2); !ok || r.Y+r.H != 200 {
		t.Errorf("at the end the last row ends at %v (%v), want 200", r.Y+r.H, ok)
	}
}

// TestListLeadingEndReachedNearEnd calls EndReached within NearEnd rows of
// the end, with a leading element above the rows.
func TestListLeadingEndReachedNearEnd(t *testing.T) {
	items := NewSignalFunc(ints(50), nil)
	var calls []int
	tt := NewTester(func() {
		List(items, self, textRow).RowHeight(20).
			Style(style.Padding(0)).Leading(leadingBox(100)).
			NearEnd(5).EndReached(func(last int) { calls = append(calls, last) })
	}, 300, 200)
	tt.MoveTo(Point{150, 100})
	tt.Scroll(Point{150, 100}, 0, 500) // rows 20 to 29
	if len(calls) != 0 {
		t.Fatalf("called %v far from the end", calls)
	}
	tt.Scroll(Point{150, 100}, 0, 300) // rows 35 to 44
	tt.Frame()
	if len(calls) != 1 || calls[0] != 44 {
		t.Fatalf("called %v near the end, want [44]", calls)
	}
	tt.Scroll(Point{150, 100}, 0, -20)
	tt.Frame()
	if len(calls) != 1 {
		t.Errorf("called %v again while near the end", calls)
	}
}

// TestListLeadingTabOrder tabs through the leading element before the
// rows.
func TestListLeadingTabOrder(t *testing.T) {
	tt := NewTester(func() {
		List(ints(3), self, func(i int, r ListRow) {
			Button(fmt.Sprint("Row ", i))
		}).RowHeight(30).Leading(Box().Style(style.Height(40)).Children(func() {
			Button("Lead")
		}))
	}, 300, 400)
	tt.Key(0, KeyTab)
	if !tt.Focused("Lead") {
		t.Fatalf("first Tab did not focus the leading button")
	}
	tt.Key(0, KeyTab)
	if !tt.Focused("Row 0") {
		t.Fatalf("second Tab did not focus row 0")
	}
}

// TestListLeadingSpansViewNotSideways keeps the leading element as wide as
// the view, not scrolled sideways with rows wider than the list.
func TestListLeadingSpansViewNotSideways(t *testing.T) {
	var lead Element
	var l *ListElement[int, int]
	tt := NewTester(func() {
		lead = leadingBox(40)
		l = List(ints(20), self, func(i int, r ListRow) {
			Textf("Row %d", i).Style(style.Width(500), style.NoShrink(true))
		}).RowHeight(20).Style(style.Padding(0)).RowStyle(style.Padding(0)).
			RowWidth(600).Leading(lead)
	}, 300, 200)
	if r := lead.Bounds(); r.X != 0 || r.W != 300 {
		t.Fatalf("leading at %v, want x 0, width 300", r)
	}
	tt.MoveTo(Point{150, 100})
	tt.Scroll(Point{150, 100}, 100, 0)
	if l.ScrollX() != 100 {
		t.Fatalf("scrolled sideways %v, want 100", l.ScrollX())
	}
	if r := lead.Bounds(); r.X != 0 || r.W != 300 {
		t.Errorf("scrolled sideways: leading at %v, want x 0, width 300", r)
	}
}

// TestListLeadingScrollToAndScrollBy scrolls a list with a leading
// element to rows, to the top, and by its leading element.
func TestListLeadingScrollToAndScrollBy(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(100), self, textRow).RowHeight(20).
			Style(style.Padding(0)).Leading(leadingBox(100))
	}, 300, 400)
	l.ScrollTo(0, style.Start)
	tt.Frame()
	if r, ok := rowBox(l, 0); !ok || r.Y != 0 {
		t.Fatalf("ScrollTo(0, Start): row 0 at %v (%v), want 0", r.Y, ok)
	}
	if r, ok := tt.Find("Title"); !ok || r.Y != -100 {
		t.Errorf("ScrollTo(0, Start): leading at %v (%v), want -100", r.Y, ok)
	}
	if !l.ScrollBy(-25) {
		t.Fatal("ScrollBy up from row 0 did not move")
	}
	tt.Frame()
	if r, ok := rowBox(l, 0); !ok || r.Y != 25 {
		t.Errorf("ScrollBy(-25): row 0 at %v (%v), want 25", r.Y, ok)
	}
	if r, ok := tt.Find("Title"); !ok || r.Y != -75 {
		t.Errorf("ScrollBy(-25): leading at %v (%v), want -75", r.Y, ok)
	}
	l.ScrollBy(-100)
	tt.Frame()
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Errorf("scrolled to the top: leading at %v (%v), want 0", r.Y, ok)
	}
	if r, ok := rowBox(l, 0); !ok || r.Y != 100 {
		t.Errorf("scrolled to the top: row 0 at %v (%v), want 100", r.Y, ok)
	}
	if l.ScrollBy(-10) {
		t.Error("ScrollBy up past the top moved")
	}
	l.ScrollTo(50, style.Start)
	tt.Frame()
	if r, ok := rowBox(l, 50); !ok || r.Y != 0 {
		t.Errorf("ScrollTo(50, Start): row 50 at %v (%v), want 0", r.Y, ok)
	}
	l.ScrollToEnd()
	tt.Frame()
	if r, ok := rowBox(l, 99); !ok || r.Y+r.H != 400 || !l.AtEnd() {
		t.Errorf("ScrollToEnd: last row ends at %v (%v), AtEnd %v", r.Y+r.H, ok, l.AtEnd())
	}
	if off, content, view := l.v.bar(); off != content-view {
		t.Errorf("at the end: bar %v of %v in %v", off, content, view)
	}
	checkRows(t, l)
}

// TestListLeadingFollowEnd follows the end of a list with a leading
// element, and scrolling to the top shows the leading element.
func TestListLeadingFollowEnd(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(100), self, textRow).RowHeight(20).
			Style(style.Padding(0)).Leading(leadingBox(60)).FollowEnd()
	}, 300, 400)
	if r, ok := rowBox(l, 99); !ok || r.Y+r.H != 400 || !l.AtEnd() {
		t.Fatalf("at the start of following: last row ends at %v (%v), AtEnd %v", r.Y+r.H, ok, l.AtEnd())
	}
	tt.MoveTo(Point{150, 200})
	tt.Scroll(Point{150, 200}, 0, -100)
	tt.Frame()
	if l.AtEnd() {
		t.Error("scrolled up: AtEnd")
	}
	tt.Scroll(Point{150, 200}, 0, -100000)
	tt.Frame()
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Errorf("at the top: leading at %v (%v), want 0", r.Y, ok)
	}
	if r, ok := rowBox(l, 0); !ok || r.Y != 60 {
		t.Errorf("at the top: row 0 at %v (%v), want 60", r.Y, ok)
	}
	tt.Scroll(Point{150, 200}, 0, 100000)
	tt.Frame()
	if r, ok := rowBox(l, 99); !ok || r.Y+r.H != 400 || !l.AtEnd() {
		t.Errorf("back at the end: last row ends at %v (%v), AtEnd %v", r.Y+r.H, ok, l.AtEnd())
	}
}

// TestListLeadingStickyHeader keeps a section header below the leading
// element, pinned to the top only once the leading element scrolled out.
func TestListLeadingStickyHeader(t *testing.T) {
	var l *ListElement[string, string]
	tt := NewTester(func() {
		l = List(chat(1000), func(s string) string { return s }, func(s string, r ListRow) {
			Text(s)
		}).RowHeight(20).Style(style.Padding(0)).Leading(leadingBox(100)).Header(isDay)
	}, 300, 400)
	top := l.Bounds().Y
	stuck := func() (string, Rect) {
		if l.v.stuck == nil {
			return "", Rect{}
		}
		return l.items[l.v.stuck.i], l.c.e.absRect(l.v.stuck.node)
	}
	if s, r := stuck(); s != "Day 0" || r.Y != top+100 {
		t.Fatalf("at the start: stuck %q at %v, want Day 0 at %v", s, r.Y, top+100)
	}
	tt.MoveTo(Point{150, 200})
	tt.Scroll(Point{150, 200}, 0, 50)
	if s, r := stuck(); s != "Day 0" || r.Y != top+50 {
		t.Errorf("scrolled 50: stuck %q at %v, want Day 0 at %v", s, r.Y, top+50)
	}
	tt.Scroll(Point{150, 200}, 0, 50)
	if s, r := stuck(); s != "Day 0" || r.Y != top {
		t.Errorf("leading scrolled out: stuck %q at %v, want Day 0 at %v", s, r.Y, top)
	}
	tt.Scroll(Point{150, 200}, 0, 500)
	if s, r := stuck(); s != "Day 2" || r.Y != top {
		t.Errorf("in day 2: stuck %q at %v, want Day 2 at %v", s, r.Y, top)
	}
}

// TestListLeadingHeightChange keeps the rows in view where they are as
// the leading element changes height, and still reaches its top.
func TestListLeadingHeightChange(t *testing.T) {
	h := NewSignal[float32](60)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		l = List(ints(100), self, textRow).RowHeight(20).
			Style(style.Padding(0)).
			Leading(Box().Style(style.Dynamic(func() style.Attr {
				return style.Height(h.Get())
			})).Children(func() { Text("Title") }))
	}, 300, 400)
	l.ScrollTo(30, style.Start)
	tt.Frame()
	before, _ := rowBox(l, 30)
	if before.Y != 0 {
		t.Fatalf("row 30 at %v, want 0", before.Y)
	}
	h.Set(120)
	tt.Frame()
	if r, ok := rowBox(l, 30); !ok || r != before {
		t.Errorf("leading grew: row 30 moved from %v to %v (%v)", before, r, ok)
	}
	if off, content, _ := l.v.bar(); off != 120+30*20 || content != 120+100*20 {
		t.Errorf("leading grew: bar %v of %v", off, content)
	}
	l.ScrollBy(-100000)
	tt.Frame()
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Errorf("scrolled to the top: leading at %v (%v), want 0", r.Y, ok)
	}
	if r, ok := rowBox(l, 0); !ok || r.Y != 120 {
		t.Errorf("scrolled to the top: row 0 at %v (%v), want 120", r.Y, ok)
	}
}

// TestListLeadingEmpty keeps the leading element shown with no rows, and
// when rows come and go, with the gap between it and them.
func TestListLeadingEmpty(t *testing.T) {
	items := NewSignalFunc[[]int](nil, nil)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			l = List(items, self, textRow).RowHeight(20).
				Style(style.Grow(1), style.Padding(0), style.Gap(8)).Leading(leadingBox(60))
		})
	}, 300, 400)
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Fatalf("empty: leading at %v (%v), want 0", r.Y, ok)
	}
	if off, content, view := l.v.bar(); off != 0 || content != 60 || view != 400 {
		t.Errorf("empty: bar %v of %v in %v", off, content, view)
	}
	items.Set(ints(3))
	tt.Frame()
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Errorf("with rows: leading at %v (%v), want 0", r.Y, ok)
	}
	if r, ok := rowBox(l, 0); !ok || r.Y != 68 {
		t.Errorf("with rows: row 0 at %v (%v), want 68", r.Y, ok)
	}
	if got := l.ContentHeight(); got != 68+3*20+2*8 {
		t.Errorf("with rows: ContentHeight %v", got)
	}
	items.Set(nil)
	tt.Frame()
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Errorf("empty again: leading at %v (%v), want 0", r.Y, ok)
	}
	if len(l.v.rows) != 0 {
		t.Errorf("empty again: %d rows", len(l.v.rows))
	}
}

// TestListLeadingScrollState keeps a list with a leading element's place
// in a ScrollState, at its top and scrolled down, when built anew.
func TestListLeadingScrollState(t *testing.T) {
	sc := NewScrollState()
	show := NewSignal(true)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		Show(show, func() {
			l = List(ints(1000), self, textRow).RowHeight(20).
				Style(style.Padding(0)).Leading(leadingBox(100))
			l.TrackScroll(sc)
		}, func() { Text("Another page") })
	}, 300, 400)
	if sc.Y() != 0 {
		t.Fatalf("at the start: Y %v", sc.Y())
	}
	l.ScrollBy(150)
	tt.Frame()
	if sc.Y() != 150 {
		t.Errorf("scrolled 150: Y %v", sc.Y())
	}
	l.ScrollTo(500, style.Start)
	tt.Frame()
	before, _ := rowBox(l, 500)
	if before.Y != 0 || sc.Y() != 100+500*20 {
		t.Fatalf("scrolled to row 500: row at %v, Y %v", before.Y, sc.Y())
	}
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if r, ok := rowBox(l, 500); !ok || r != before {
		t.Errorf("shown again: row 500 moved from %v to %v (%v)", before, r, ok)
	}
	l.ScrollBy(-100000)
	tt.Frame()
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Fatalf("back at the top: leading at %v (%v), want 0", r.Y, ok)
	}
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if r, ok := tt.Find("Title"); !ok || r.Y != 0 {
		t.Errorf("shown again at the top: leading at %v (%v), want 0", r.Y, ok)
	}
	if r, ok := rowBox(l, 0); !ok || r.Y != 100 {
		t.Errorf("shown again at the top: row 0 at %v (%v), want 100", r.Y, ok)
	}
}
