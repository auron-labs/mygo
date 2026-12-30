package chat

import (
	"bytes"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/ui"
)

// A host's menu takes Enter while it is open; otherwise the composer sends.
func TestComposerOffersKeysToTheHostFirst(t *testing.T) {
	draft := ui.NewSignal("/pol")
	menu := true
	sends := 0
	var seen []ui.Key
	tt := ui.NewTester(func() {
		Composer(draft, ComposerOptions{
			Label: "Message", SendLabel: "Send",
			OnKey: func(k ui.TextKey) bool {
				seen = append(seen, k.Key)
				if menu && k.Key == ui.KeyEnter {
					k.SetText("/polish ")
					return true
				}
				return false
			},
			OnSend: func() { sends++ },
		})
	}, 400, 200)
	if err := tt.Click("Message"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if sends != 0 || draft.Peek() != "/polish " {
		t.Fatalf("with the menu open: sends=%d draft=%q", sends, draft.Peek())
	}
	menu = false
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyUp)
	if sends != 1 || len(seen) != 3 || seen[2] != ui.KeyUp {
		t.Fatalf("with the menu closed: sends=%d keys=%v", sends, seen)
	}
}

// The attachments row comes and goes without the editor being made again.
func TestComposerWithoutAttachmentsKeepsNoRoomForThem(t *testing.T) {
	card := func(options ComposerOptions) (*ui.Tester, func() float32) {
		var result ComposerResult
		options.Label = "Message"
		tt := ui.NewTester(func() { result = Composer(ui.NewSignal(""), options) }, 400, 300)
		return tt, func() float32 { return result.Card.Size().Peek().Height }
	}
	_, plain := card(ComposerOptions{})
	has := ui.NewSignal(false)
	tt, height := card(ComposerOptions{HasAttachments: has.Get, Attachments: func() { components.Text("notes.md") }})
	if height() != plain() || tt.HasText("notes.md") {
		t.Fatalf("empty composer is %v high, one without attachments %v", height(), plain())
	}
	if err := tt.Click("Message"); err != nil {
		t.Fatal(err)
	}
	has.Set(true)
	tt.Frame()
	tt.Frame()
	if height() <= plain() || !tt.HasText("notes.md") || !tt.Focused("Message") {
		t.Fatalf("with an attachment: height %v, focused %v, texts %v", height(), tt.Focused("Message"), tt.Texts())
	}
}

func TestPreparingAttachmentIsAnimated(t *testing.T) {
	preparing := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.DynamicOn(preparing.Get, func(v bool) { Attachment(AttachmentOptions{Label: "shot.png", Preparing: v}) })
	}, 300, 100)
	moves := func() bool {
		tt.Frame()
		before := bytes.Clone(tt.Image().Pix)
		tt.Advance(200 * time.Millisecond)
		return !bytes.Equal(before, tt.Image().Pix)
	}
	if !tt.HasText("shot.png") || !moves() {
		t.Fatal("an attachment being prepared shows no activity")
	}
	preparing.Set(false)
	if moves() {
		t.Fatal("a prepared attachment keeps moving")
	}
}
