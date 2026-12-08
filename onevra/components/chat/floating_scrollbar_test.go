package chat

import (
	"fmt"
	"strings"
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestFloatingConversationScrollbarClearsComposer(t *testing.T) {
	for _, width := range []int{900, 360} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("width=%d/dark=%v", width, dark), func(t *testing.T) {
				var layout FloatingConversationState
				var state ConversationState
				draft, showError := ui.NewSignal(""), ui.NewSignal(false)
				theme := ui.LightTheme()
				if dark {
					theme = ui.DarkTheme()
				}
				// Isolate the scrollbar pixels from the content and glass.
				theme.Scrollbar = s.RGB(240, 30, 70)
				tt := ui.NewTester(func() {
					c := ui.Current()
					c.SetTheme(theme)
					FloatingConversation(&layout, &state, "Latest", func() {
						ui.Box().Style(s.Height(1800), s.NoShrink(true))
						components.Text("Last message").Style(s.Height(20))
					}, func() {
						ui.Column().Label("Composer").Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
							ui.Show(showError, func() {
								GlassPanel(func() { components.Text("Retrying") }).Style(s.Height(44))
							})
							GlassComposer(&layout, draft, ComposerOptions{
								Label:  "Reply",
								Footer: func() { components.Text("Project / branch") },
							})
						})
					}).Label("Viewport")
				}, float32(width), 600)
				for _, tc := range []struct {
					draft string
					err   bool
				}{{"", false}, {strings.Repeat("More lines\n", 6), false}, {"", true}, {"", false}} {
					draft.Set(tc.draft)
					showError.Set(tc.err)
					state.JumpToLatest()
					tt.Frame()
					tt.Frame()
					x := float32(width - 6)
					tt.MoveTo(ui.Point{X: x, Y: 40})
					composer, ok := tt.Find("Composer")
					if !ok {
						t.Fatal("missing composer")
					}
					bottom := -1
					img := tt.Image()
					for y := 0; y < 600; y++ {
						pixel := img.RGBAAt(int(x), y)
						if pixel.R == 240 && pixel.G == 30 && pixel.B == 70 {
							bottom = y
						}
					}
					trackBottom := composer.Y - 8
					if bottom < int(trackBottom)-4 || bottom >= int(trackBottom) {
						t.Fatalf("scrollbar bottom=%d does not leave an 8-pixel gap above composer=%+v", bottom, composer)
					}
					viewport, _ := tt.Find("Viewport")
					last, _ := tt.Find("Last message")
					if viewport.H != 600 || !state.AtLatest() || last.Y+last.H > composer.Y {
						t.Fatalf("scrollbar inset changed viewport or latest visibility: viewport=%+v last=%+v composer=%+v", viewport, last, composer)
					}
					// The cleared region is not an invisible paging target.
					state.Scroll.ScrollTo(0, 0)
					tt.Frame()
					for _, y := range []float32{composer.Y - 4, 590} {
						tt.ClickAt(ui.Point{X: x, Y: y})
						if state.Scroll.Y() != 0 {
							t.Fatalf("click below the scrollbar at %v paged to %v", y, state.Scroll.Y())
						}
					}
					// The shortened track still reaches the end of the transcript.
					// A press takes only a shown bar, and the click below hid it.
					tt.MoveTo(ui.Point{X: x, Y: 8})
					tt.Press(ui.Point{X: x, Y: 8}, 0)
					tt.MoveTo(ui.Point{X: x, Y: trackBottom - 2})
					tt.Release(ui.Point{X: x, Y: trackBottom - 2})
					if !state.AtLatest() {
						t.Fatalf("dragging to the track end did not reach latest: y=%v max=%v", state.Scroll.Y(), state.Scroll.MaxY())
					}
				}
			})
		}
	}
}

func TestFloatingConversationTopInsetClearsScrollbar(t *testing.T) {
	const inset = 48
	var layout FloatingConversationState
	var state ConversationState
	draft := ui.NewSignal("")
	theme := ui.LightTheme()
	// Isolate the scrollbar pixels from the content and glass.
	theme.Scrollbar = s.RGB(240, 30, 70)
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme)
		FloatingConversationWith(&layout, &state, FloatingConversationOptions{
			JumpLabel: "Latest",
			TopInset:  inset,
			Content: func() {
				components.Text("First message").Style(s.Height(40), s.Shrink(0))
				ui.Box().Style(s.Height(1800), s.NoShrink(true))
			},
			Composer: func() {
				GlassComposer(&layout, draft, ComposerOptions{Label: "Reply"})
			},
		}).Label("Viewport")
	}, 900, 600)
	tt.Frame()
	tt.Frame()
	// Read from the top rather than following the latest turn.
	state.Scroll.ScrollTo(0, 0)
	tt.Frame()
	x := float32(900 - 6)
	tt.MoveTo(ui.Point{X: x, Y: 300})
	viewport, _ := tt.Find("Viewport")
	if viewport.Y != 0 || viewport.H != 600 {
		t.Fatalf("top inset shortened the viewport: %+v", viewport)
	}
	first, ok := tt.Find("First message")
	if !ok || first.Y != inset+22 {
		t.Fatalf("first message=%+v, want it %v below the top", first, inset+22)
	}
	img := tt.Image()
	top := -1
	for y := 0; y < 600; y++ {
		pixel := img.RGBAAt(int(x), y)
		if pixel.R == 240 && pixel.G == 30 && pixel.B == 70 {
			top = y
			break
		}
	}
	if top < inset || top > inset+4 {
		t.Fatalf("scrollbar top=%d does not start at the inset %d", top, inset)
	}
	// Scrolled content passes behind the inset rather than being clipped.
	state.Scroll.ScrollTo(0, 100)
	tt.Frame()
	if first, _ = tt.Find("First message"); first.Y >= inset {
		t.Fatalf("scrolled first message %+v stayed below the inset", first)
	}
}
