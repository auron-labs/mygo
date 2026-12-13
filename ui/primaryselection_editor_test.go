package ui_test

import (
	"testing"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	"github.com/auron-labs/mygo/ui/editor"
)

// A middle drag in the code editor selects columns, whatever the PRIMARY
// selection holds; a middle click pastes it, as the button is released.
func TestPrimarySelectionCodeEditorMiddleButton(t *testing.T) {
	const text = "abcd\n\nabcd"
	open := func() (*editor.State, *ui.Tester) {
		st := &editor.State{Buffer: editor.NewBuffer(text)}
		tt := ui.NewTester(func() {
			editor.View(st).Style(style.Width(300), style.Height(200))
		}, 400, 300)
		tt.HoldPrimarySelection("XY")
		tt.Frame()
		return st, tt
	}
	// Past the ends of the lines, on the first and the empty one.
	first, empty := ui.Point{X: 200, Y: 10}, ui.Point{X: 200, Y: 30}

	st, tt := open()
	tt.PressButton(first, 2, 1)
	tt.MoveTo(ui.Point{X: 200, Y: 50})
	tt.ReleaseButton(ui.Point{X: 200, Y: 50}, 2)
	if got := st.Buffer.String(); got != text {
		t.Fatalf("middle drag changed the text to %q", got)
	}
	if sels := st.Selections(); len(sels) != 2 {
		t.Fatalf("selections %+v, want a caret on each non-empty line", sels)
	}

	// Back to where it started, a drag is still no click.
	st, tt = open()
	tt.PressButton(first, 2, 1)
	tt.MoveTo(ui.Point{X: 200, Y: 50})
	tt.MoveTo(first)
	tt.ReleaseButton(first, 2)
	if got := st.Buffer.String(); got != text {
		t.Fatalf("a drag back to the press changed the text to %q", got)
	}

	for _, c := range []struct {
		at   ui.Point
		want string
	}{
		{first, "abcdXY\n\nabcd"},
		{empty, "abcd\nXY\nabcd"},
	} {
		st, tt = open()
		tt.PressButton(c.at, 2, 1)
		if got := st.Buffer.String(); got != text {
			t.Fatalf("pasted on the press: %q", got)
		}
		tt.ReleaseButton(c.at, 2)
		if got := st.Buffer.String(); got != c.want {
			t.Fatalf("after a middle click the text is %q, want %q", got, c.want)
		}
	}

	// The editor's own selection, which the press collapses, is still pasted.
	st, tt = open()
	tt.Drag(first, ui.Point{X: 0, Y: 10})
	third := ui.Point{X: 200, Y: 50}
	tt.PressButton(third, 2, 1)
	tt.ReleaseButton(third, 2)
	if got, want := st.Buffer.String(), "abcd\n\nabcdabcd"; got != want {
		t.Fatalf("after selecting and middle clicking the text is %q, want %q", got, want)
	}
}
