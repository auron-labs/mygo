package components

import (
	"testing"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestPopoverInteraction(t *testing.T) {
	for _, dark := range []bool{false, true} {
		open := ui.NewSignal(false)
		enabled := ui.NewSignal(false)
		outside := 0
		builds := 0
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(180)).Children(func() {
				anchor := Button("Open", ButtonOutline)
				anchor.OnClick(func() {
					open.Set(!open.Peek())
				})
				Popover(anchor, open, func(panel ui.Element) {
					builds++
					panel.Label("Settings")
					Checkbox(enabled, "Enabled")
					Button("Close", ButtonSecondary).OnClick(func() {
						open.Set(false)
					})
				})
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
		if !open.Peek() || !tt.HasText("Enabled") {
			t.Fatal("popover did not open")
		}
		click("Enabled")
		if !enabled.Peek() || !open.Peek() {
			t.Fatal("content interaction dismissed panel")
		}
		click("Open")
		if open.Peek() {
			t.Fatal("anchor toggle did not close")
		}
		click("Open")
		tt.Key(0, ui.KeyEscape)
		if open.Peek() {
			t.Fatal("Escape did not close")
		}
		click("Open")
		click("Outside")
		if open.Peek() || outside != 1 {
			t.Fatal("outside press did not dismiss and pass through")
		}
		click("Open")
		click("Close")
		tt.Frame()
		if open.Peek() || tt.HasText("Enabled") {
			t.Fatal("content action did not close")
		}
	}
}

func TestPopoverPlacement(t *testing.T) {
	for _, top := range []float32{20, 240} {
		open := ui.NewSignal(true)
		var bounds, anchorBounds ui.Rect
		tt := ui.NewTester(func() {
			anchor := Button("Anchor", ButtonOutline).Style(s.Position(s.Absolute), s.Left(20), s.Top(top))
			anchor.DrawOver(func(_ *ui.Painter, r ui.Rect) { anchorBounds = r })
			Popover(anchor, open, func(panel ui.Element) {
				panel.Style(s.Width(160), s.Height(100)).DrawOver(func(_ *ui.Painter, r ui.Rect) { bounds = r })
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
	open := ui.NewSignal(true)
	dismissals := 0
	tt := ui.NewTester(func() {
		ui.Watch(open.Get, func(on, was bool) {
			if was && !on {
				dismissals++
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(180)).Children(func() {
			anchor := Button("Open", ButtonOutline)
			Popover(anchor, open, func(panel ui.Element) {
				Text("Panel")
			})
			Button("Outside", ButtonSecondary)
		})
	}, 400, 500)
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || dismissals != 1 {
		t.Fatalf("Escape: open=%v dismissals=%d", open.Peek(), dismissals)
	}
	open.Set(true)
	tt.Frame()
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() || dismissals != 2 {
		t.Fatalf("outside press: open=%v dismissals=%d", open.Peek(), dismissals)
	}
}
