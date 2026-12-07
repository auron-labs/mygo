package mygomcp_test

import (
	"bytes"
	"image/png"
	"testing"
	"time"

	"github.com/auron-labs/mygo/mygomcp/internal/demo"
	"github.com/auron-labs/mygo/ui"
)

func TestUnmodifiedPublicTester(t *testing.T) {
	s := demo.New()
	tt := ui.NewTester(s.View, 320, 200)
	tt.SetFocused(true)
	tt.ClickAt(ui.Point{X: 100, Y: 20})
	if !s.Editing.Get() {
		t.Fatal("navigation handler was not called")
	}
	tt.ClickAt(ui.Point{X: 100, Y: 20})
	tt.Type("Hello 日本語 😀")
	if s.Text.Get() != "Hello 日本語 😀" {
		t.Fatalf("Unicode input: %q", s.Text.Get())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Replacement café")
	if s.Text.Get() != "Replacement café" {
		t.Fatalf("selection replacement: %q", s.Text.Get())
	}
	tt.Key(ui.Cmd, ui.KeyEnter)
	if s.Submitted.Get() != s.Text.Get() || !tt.HasText("Submitted: Replacement café") {
		t.Fatal("shortcut submission not rendered")
	}
	tt.Advance(100 * time.Millisecond)
	if !s.Ready.Get() || !tt.HasText("Ready") {
		t.Fatal("simulated timer not rendered")
	}
	tt.Frame()
	var b bytes.Buffer
	if err := png.Encode(&b, tt.Image()); err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(&b)
	if err != nil {
		t.Fatal(err)
	}
	if im.Bounds().Dx() != 320 || im.Bounds().Dy() != 200 {
		t.Fatal(im.Bounds())
	}
	tt.ClickAt(ui.Point{X: 100, Y: 60})
	if s.Submitted.Get() != s.Text.Get() {
		t.Fatal("button submission failed")
	}
}
