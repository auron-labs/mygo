package components

import (
	"testing"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestPopoverInteraction(t *testing.T) {
	for _, dark := range []bool{false, true} {
		open := false
		enabled := false
		outside := 0
		builds := 0
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(180)).Children(func() {
				anchor := Button("Open", ButtonOutline)
				// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				anchor.OnClick(func() {
					open = !open
				})
				Popover(anchor, &open, func(panel ui.Element) {
					builds++
					panel.Label("Settings")
					Checkbox(&enabled, "Enabled")
					Button("Close", ButtonSecondary).OnClick(func() {
						open = false
					})
				})
				// TODO(mygo 1.0): this handler changes outside, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				Button("Outside", ButtonSecondary).OnClick(func() {
					outside++
				})
			})
		}, 400, 500)
		tt.SetDark(dark)
		click := func(label string) {
			t.Helper()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
		}
		if builds != 0 {
			t.Fatal("closed popover built content")
		}
		click("Open")
		if !open || !tt.HasText("Enabled") {
			t.Fatal("popover did not open")
		}
		click("Enabled")
		if !enabled || !open {
			t.Fatal("content interaction dismissed panel")
		}
		click("Open")
		if open {
			t.Fatal("anchor toggle did not close")
		}
		click("Open")
		tt.Key(0, ui.KeyEscape)
		if open {
			t.Fatal("Escape did not close")
		}
		click("Open")
		click("Outside")
		if open || outside != 1 {
			t.Fatal("outside press did not dismiss and pass through")
		}
		click("Open")
		click("Close")
		tt.Frame()
		if open || tt.HasText("Enabled") {
			t.Fatal("content action did not close")
		}
	}
}

func TestPopoverPlacement(t *testing.T) {
	for _, top := range []float32{20, 240} {
		open := true
		var bounds, anchorBounds ui.Rect
		tt := ui.NewTester(func() {
			// TODO(mygo 1.0): .Top(top) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			anchor := Button("Anchor", ButtonOutline).Style(s.Position(s.Absolute), s.Left(20), s.Top(top))
			anchor.DrawOver(func(_ *ui.Painter, r ui.Rect) { anchorBounds = r })
			Popover(anchor, &open, func(panel ui.Element) {
				// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
				panel.Width(160).Height(100).DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
				Text("Content")
			})
		}, 280, 300)
		tt.Frame()
		if bounds.W != 160 || bounds.H != 100 || bounds.X < 0 || bounds.X+bounds.W > 280 || bounds.Y < 0 || bounds.Y+bounds.H > 300 {
			t.Fatalf("panel geometry: %+v", bounds)
		}
		if top == 20 && bounds.Y < anchorBounds.Y+anchorBounds.H || top == 240 && bounds.Y+bounds.H > anchorBounds.Y {
			t.Fatalf("panel did not follow/flip around anchor: panel=%+v anchor=%+v", bounds, anchorBounds)
		}
	}
}

func TestPopoverReportsDismissal(t *testing.T) {
	open := true
	var dismissed []bool
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(180)).Children(func() {
			anchor := Button("Open", ButtonOutline)
			dismissed = append(dismissed, Popover(anchor, &open, func(panel ui.Element) {
				Text("Panel")
			}).Dismissed())
			Button("Outside", ButtonSecondary)
		})
	}, 400, 500)
	count := func() (n int) {
		for _, d := range dismissed {
			if d {
				n++
			}
		}
		return n
	}
	tt.Key(0, ui.KeyEscape)
	if open || count() != 1 {
		t.Fatalf("Escape: open=%v dismissals=%d", open, count())
	}
	open = true
	tt.Frame()
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if open || count() != 2 {
		t.Fatalf("outside press: open=%v dismissals=%d", open, count())
	}
}
