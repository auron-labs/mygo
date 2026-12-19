package components

import (
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// kvFields returns the text fields of the window in reading order: each
// row's key then its value.
func kvFields(tt *ui.Tester) []ui.AccessInfo {
	var fields []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField {
			fields = append(fields, a)
		}
	}
	return fields
}

func TestKeyValueEditorEditsInPlace(t *testing.T) {
	items := ui.NewSignalFunc([]KeyValue{{"Accept", "*/*"}}, slices.Equal)
	var changed [][]KeyValue
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		KeyValueEditor(items, KeyValueEditorOptions{OnChange: func(l []KeyValue) { changed = append(changed, l) }}).Style(s.Width(400), s.Padding(8))
	}, 440, 240)
	tt.Frame()

	if err := tt.Click("Key"); err != nil {
		t.Fatal(err)
	}
	tt.Type("X")
	if got := items.Peek(); !slices.Equal(got, []KeyValue{{"AcceptX", "*/*"}}) {
		t.Fatalf("items %v after typing in the key", got)
	}
	if fields := kvFields(tt); !fields[0].Focused || fields[0].Value != "AcceptX" {
		t.Fatalf("editing a key moved the focus off its field: %+v", fields[0])
	}
	if len(changed) != 1 {
		t.Fatalf("OnChange ran %d times, want 1", len(changed))
	}

	items.Set([]KeyValue{{"Host", "example.com"}})
	tt.Advance(time.Second)
	fields := kvFields(tt)
	if len(fields) != 2 || fields[0].Value != "Host" || fields[1].Value != "example.com" {
		t.Fatalf("fields after an external set: %+v", fields)
	}
	if len(changed) != 1 {
		t.Fatal("OnChange ran for an application set")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestKeyValueEditorAddRemove(t *testing.T) {
	items := ui.NewSignalFunc([]KeyValue{{"a", "1"}}, slices.Equal)
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.LightPalette())
		KeyValueEditor(items, KeyValueEditorOptions{Max: 2}).Style(s.Width(400), s.Padding(8))
	}, 440, 240)
	tt.Frame()

	if err := tt.Click("Add entry"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if got := items.Peek(); !slices.Equal(got, []KeyValue{{"a", "1"}, {}}) {
		t.Fatalf("items %v after add", got)
	}
	fields := kvFields(tt)
	if len(fields) != 4 || !fields[2].Focused {
		t.Fatalf("the new row's key should be focused: %+v", fields)
	}
	if _, ok := tt.Find("Add entry"); ok {
		t.Fatal("the add button shows at Max")
	}

	if err := tt.Click("Remove a"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if got := items.Peek(); !slices.Equal(got, []KeyValue{{}}) {
		t.Fatalf("items %v after remove", got)
	}
	if _, ok := tt.Find("Add entry"); !ok {
		t.Fatal("the add button stays hidden below Max")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads: %v", u)
	}
}

func TestKeyValueEditorEmptyText(t *testing.T) {
	items := ui.NewSignalFunc([]KeyValue(nil), slices.Equal)
	tt := ui.NewTester(func() {
		KeyValueEditor(items, KeyValueEditorOptions{Empty: "No headers"})
	}, 300, 120)
	tt.Frame()
	if _, ok := tt.Find("No headers"); !ok {
		t.Fatal("the empty text is not shown")
	}
	items.Set([]KeyValue{{"a", "b"}})
	tt.Advance(time.Second)
	if _, ok := tt.Find("No headers"); ok {
		t.Fatal("the empty text stays with entries")
	}
}

func TestKeyValueEditorReadOnlyKeysAndSecrets(t *testing.T) {
	items := ui.NewSignalFunc([]KeyValue{{"HOME", "/root"}, {"TOKEN", "abc"}}, slices.Equal)
	tt := ui.NewTester(func() {
		KeyValueEditor(items, KeyValueEditorOptions{
			ReadOnlyKeys: true,
			Secret:       func(kv KeyValue) bool { return kv.Key == "TOKEN" },
		}).Style(s.Width(400))
	}, 440, 200)
	tt.Frame()

	if _, ok := tt.Find("Add entry"); ok {
		t.Fatal("read-only keys offer adding")
	}
	for _, a := range tt.AccessAll() {
		if a.Name == "Remove HOME" {
			t.Fatal("read-only keys offer removing")
		}
	}
	fields := kvFields(tt)
	if len(fields) != 4 {
		t.Fatalf("fields %+v", fields)
	}
	for i, wantRO := range []bool{true, false, true, false} {
		if fields[i].ReadOnly != wantRO {
			t.Fatalf("field %d read-only %v, want %v", i, fields[i].ReadOnly, wantRO)
		}
	}
	for i, wantPassword := range []bool{false, false, false, true} {
		if fields[i].Password != wantPassword {
			t.Fatalf("field %d password %v, want %v", i, fields[i].Password, wantPassword)
		}
	}
}
