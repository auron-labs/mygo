package ui_test

import (
	"testing"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	"github.com/auron-labs/mygo/ui/editor"
)

// A middle drag in the code editor selects columns, whatever the PRIMARY
// selection holds: it pastes nothing there.
func TestPrimarySelectionLeavesCodeEditorMiddleDrag(t *testing.T) {
	const text = "abcd\nabcd\nabcd"
	st := &editor.State{Buffer: editor.NewBuffer(text)}
	tt := ui.NewTester(func() {
		editor.View(st).Style(style.Width(300), style.Height(200))
	}, 400, 300)
	tt.HoldPrimarySelection("XY")
	tt.Frame()

	tt.PressButton(ui.Point{X: 100, Y: 10}, 2, 1)
	tt.MoveTo(ui.Point{X: 100, Y: 50})
	tt.ReleaseButton(ui.Point{X: 100, Y: 50}, 2)

	if got := st.Buffer.String(); got != text {
		t.Fatalf("middle drag changed the text to %q", got)
	}
	if sels := st.Selections(); len(sels) < 2 {
		t.Fatalf("selections %+v, want a caret on each line dragged over", sels)
	}
}
