package uimigrate

import (
	"strings"
	"testing"
)

func TestOnevraPointerNotes(t *testing.T) {
	const old = `package main

import (
	ov "github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/components/command"
	"github.com/auron-labs/mygo/ui"
)

func view(c *ui.Context) {
	ov.Switch(c, &on, "x")
	ov.Popover(c, anchor, &open, build)
	command.CommandDialog(c, shown, &state, items, options, dialog)
}
`
	got, err := File("main.go", []byte(old))
	if err != nil {
		t.Fatal(err)
	}
	notes := strings.Join(got.Notes, "\n")
	for _, want := range []string{"ov.Switch takes a signal in 1.0, not a pointer: keep on ", "ov.Popover takes a signal in 1.0, not a pointer: keep open "} {
		if !strings.Contains(notes, want) {
			t.Errorf("missing note %q in:\n%s", want, notes)
		}
	}
	// A pointer where Onevra still takes one gets no note.
	if len(got.Notes) != 2 {
		t.Errorf("notes:\n%s", notes)
	}
	again, err := File("main.go", got.Source)
	if err != nil {
		t.Fatal(err)
	}
	if again.Changed {
		t.Errorf("a second run changed:\n%s", again.Source)
	}
}
