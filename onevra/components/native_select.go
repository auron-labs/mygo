package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// NativeSelectOption associates an application value with localized menu text.
// Values should be unique. Disabled options remain visible but cannot be chosen.
type NativeSelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// NativeSelectParts exposes the styled trigger and the change handler.
type NativeSelectParts struct {
	Trigger  ui.Element
	onChange func()
}

// OnChange runs fn when the user chooses a value different from the current
// one, after it was written to the signal; applications own persistence and
// effects.
func (p *NativeSelectParts) OnChange(fn func()) *NativeSelectParts {
	p.onChange = fn
	return p
}

// NativeSelect chooses a value through MyGo's operating-system menu. The trigger
// uses Onevra styling, not an OS select widget. It displays the selected option's
// label (empty if absent); callers may replace its Children and should supply an
// accessible Label. Enter, Space and Down open the focused trigger's menu.
// An empty option list disables the trigger. The options are read once, when
// building the select, and their order must stay stable.
func NativeSelect[T comparable](selected *ui.Signal[T], options []NativeSelectOption[T]) *NativeSelectParts {
	b := ui.ButtonBase().Disabled(len(options) == 0)
	styleSelectTrigger(b)
	p := &NativeSelectParts{Trigger: b}
	b.Menu(func(m *ui.Menu) {
		for _, option := range options {
			m.Item(option.Label).Checked(selected.Peek() == option.Value).Disabled(option.Disabled).OnClick(func() {
				if selected.Peek() == option.Value {
					return
				}
				selected.Set(option.Value)
				if p.onChange != nil {
					p.onChange()
				}
			})
		}
	})
	label := func() string {
		for _, option := range options {
			if option.Value == selected.Get() {
				return option.Label
			}
		}
		return ""
	}
	b.Label(label).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	return p
}
