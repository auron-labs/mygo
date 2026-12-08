package chat

import (
	"fmt"
	"math"
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestComposerTrailingLayoutAndInteraction(t *testing.T) {
	for _, glass := range []bool{false, true} {
		for _, width := range []int{320, 720} {
			for _, running := range []bool{false, true} {
				for _, text := range []string{"", "Next message"} {
					t.Run(fmt.Sprintf("glass=%v/width=%d/running=%v/draft=%q", glass, width, running, text), func(t *testing.T) {
						clicks, sends, stops := 0, 0, 0
						draft := ui.NewSignal(text)
						tt := ui.NewTester(func() {
							options := ComposerOptions{
								Label: "Message", SendLabel: "Send", StopLabel: "Stop", Running: func() bool { return running },
								OnSend: func() { sends++ }, OnStop: func() { stops++ },
								Accessory: func() {
									components.Text("A long model label with reasoning and service tier").Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
								},
								Trailing: func() {
									ui.ButtonBase().Label("Details").Style(s.Width(24), s.Height(20)).OnClick(func() { clicks++ })
								},
							}
							if glass {
								GlassComposer(nil, draft, options)
							} else {
								Composer(draft, options)
							}
						}, float32(width), 240)
						action := "Send"
						if running && draft.Peek() == "" {
							action = "Stop"
						}
						button, found := tt.Find(action)
						trailing, ok := tt.Find("Details")
						if !found || !ok {
							t.Fatalf("missing actions: %v", tt.Texts())
						}
						if gap := button.X - trailing.X - trailing.W; math.Abs(float64(gap-8)) > .1 {
							t.Fatalf("trailing gap = %v, want 8: details=%+v action=%+v", gap, trailing, button)
						}
						if math.Abs(float64(button.Y+button.H/2-trailing.Y-trailing.H/2)) > .1 ||
							trailing.W != 24 || trailing.X < 10 || button.X+button.W > float32(width)-10 {
							t.Fatalf("bad trailing alignment: details=%+v action=%+v", trailing, button)
						}
						if err := tt.Click("Details"); err != nil || clicks != 1 || sends != 0 || stops != 0 {
							t.Fatalf("independent trailing action: %v clicks=%d sends=%d stops=%d", err, clicks, sends, stops)
						}
						if err := tt.Click(action); err != nil {
							t.Fatal(err)
						}
						if action == "Stop" && stops != 1 || draft.Peek() != "" && sends != 1 || draft.Peek() == "" && sends != 0 {
							t.Fatalf("action changed: sends=%d stops=%d", sends, stops)
						}
					})
				}
			}
		}
	}
}
