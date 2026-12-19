package components

import (
	"slices"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// KeyValue is one name and value of a KeyValueEditor, such as an HTTP header,
// an environment variable, a query parameter or a label.
type KeyValue struct {
	Key, Value string
}

// KeyValueEditorOptions configures KeyValueEditor. Empty strings use the
// localized defaults.
type KeyValueEditorOptions struct {
	// KeyPlaceholder and ValuePlaceholder show in empty fields and name the
	// fields for assistive technology.
	KeyPlaceholder, ValuePlaceholder string
	// Empty replaces the text shown while there are no entries.
	Empty string
	// Max limits the entries; the add button hides at the limit. Zero is
	// unlimited.
	Max int
	// ReadOnlyKeys fixes the keys: they cannot be edited, and entries cannot
	// be added or removed. Values stay editable.
	ReadOnlyKeys bool
	// Masked hides every value as a password field does.
	Masked bool
	// Secret hides the values of the entries it reports true for, as their
	// keys and values change.
	Secret func(KeyValue) bool
	// OnChange runs after the user adds, removes or edits an entry, with the
	// entries as they now are, not when the application sets them.
	OnChange func([]KeyValue)
}

// kvRow is an entry's fields, kept for as long as the entry is shown so that
// editing a key or value never rebuilds its row.
type kvRow struct {
	key, value *ui.Signal[string]
}

// KeyValueEditor edits application-owned name and value pairs as rows of two
// text fields with a remove button each, and a button adding a row. Adding
// focuses the new row's key. The signal is the source of truth: setting it
// replaces the rows' text, keeping rows and their focus where it can. Make it
// with ui.NewSignalFunc(items, slices.Equal) so equal sets do nothing.
func KeyValueEditor(items *ui.Signal[[]KeyValue], options KeyValueEditorOptions) ui.Element {
	if items == nil {
		panic("components.KeyValueEditor: items required")
	}
	words := localized()
	keyPlaceholder, valuePlaceholder := options.KeyPlaceholder, options.ValuePlaceholder
	if keyPlaceholder == "" {
		keyPlaceholder = words.EntryKey
	}
	if valuePlaceholder == "" {
		valuePlaceholder = words.EntryValue
	}
	empty := options.Empty
	if empty == "" {
		empty = words.NoEntries
	}

	rows := ui.NewSignalFunc([]*kvRow(nil), slices.Equal)
	var focusNew *kvRow
	current := func() []KeyValue {
		list := make([]KeyValue, 0, len(rows.Peek()))
		for _, r := range rows.Peek() {
			list = append(list, KeyValue{r.key.Peek(), r.value.Peek()})
		}
		return list
	}
	// load makes the rows show list, reusing those it already has in order.
	load := func(list []KeyValue) {
		if slices.Equal(list, current()) {
			return
		}
		have := rows.Peek()
		next := make([]*kvRow, len(list))
		for i, kv := range list {
			if i < len(have) {
				next[i] = have[i]
			} else {
				next[i] = &kvRow{ui.NewSignal(""), ui.NewSignal("")}
			}
			next[i].key.Set(kv.Key)
			next[i].value.Set(kv.Value)
		}
		if len(next) != len(have) {
			rows.Set(next)
		}
	}
	load(items.Peek())
	ui.WatchFunc(items.Get, func(list, _ []KeyValue) { load(list) }, slices.Equal)

	commit := func() {
		list := current()
		items.Set(list)
		if options.OnChange != nil {
			options.OnChange(list)
		}
	}
	add := func() {
		r := &kvRow{ui.NewSignal(""), ui.NewSignal("")}
		focusNew = r
		rows.Set(append(slices.Clip(rows.Peek()), r))
		commit()
	}
	remove := func(r *kvRow) {
		rows.Set(slices.DeleteFunc(slices.Clone(rows.Peek()), func(o *kvRow) bool { return o == r }))
		commit()
	}
	full := func() bool { return options.Max > 0 && len(rows.Get()) >= options.Max }

	return ui.Column().Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(2)), s.MinWidth(0)) })).Children(func() {
		ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
			Text(empty).Style(s.TextColor(s.Palette.TextMuted))
		})
		ui.For(rows, func(r *kvRow) *kvRow { return r }, func(r *kvRow) {
			ui.Row().Style(s.Align(s.Center), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(2)), s.MinWidth(0)) })).Children(func() {
				name := func() string {
					if key := r.key.Get(); key != "" {
						return key
					}
					return keyPlaceholder
				}
				key := TextBox(r.key, TextBoxOptions{ReadOnly: options.ReadOnlyKeys}).
					Label(keyPlaceholder).Placeholder(keyPlaceholder).OnChange(commit)
				key.Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
				if focusNew == r {
					focusNew = nil
					key.AutoFocus()
				}
				value := TextBox(r.value, TextBoxOptions{}).Label(valuePlaceholder).Placeholder(valuePlaceholder).OnChange(commit)
				value.input.Password(func() bool {
					return options.Masked || options.Secret != nil && options.Secret(KeyValue{r.key.Get(), r.value.Get()})
				})
				value.Style(s.Grow(2), s.Basis(0), s.MinWidth(0))
				if !options.ReadOnlyKeys {
					// The button is made anew as its name changes with the key.
					ui.DynamicOn(name, func(label string) {
						IconButton(lucide.X(), words.messages.Label("removeEntry", label), IconButtonPlain).
							OnClick(func() { remove(r) }).Style(s.NoShrink(true))
					})
				}
			})
		})
		if !options.ReadOnlyKeys {
			ui.Show(func() bool { return !full() }, func() {
				Button(words.AddEntry, ButtonOutline).OnClick(add).Style(s.AlignSelf(s.Start))
			})
		}
	})
}
