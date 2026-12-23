package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// NativeSelectOption associates an application value with localized menu text.
// Values should be unique. Disabled options remain visible but cannot be chosen.
// Short, when not empty, is the trigger's text in place of Label, so the trigger
// can show a shorter value than the menu item; the menu always shows Label.
type NativeSelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
	Short    string
}

// NativeSelectParts exposes the styled trigger and the change handler.
type NativeSelectParts struct {
	Trigger  ui.Element
	onChange func()
	row      bool
	chevron  nativeSelectChevron
	icon     *ui.SVG
}

type nativeSelectChevron uint8

const (
	nativeSelectChevronDefault nativeSelectChevron = iota
	nativeSelectChevronHidden
	nativeSelectChevronIcon
)

// OnChange runs fn when the user chooses a value different from the current
// one, after it was written to the signal; applications own persistence and
// effects.
func (p *NativeSelectParts) OnChange(fn func()) *NativeSelectParts {
	p.onChange = fn
	return p
}

// HideChevron removes the trigger's trailing down chevron and makes its
// horizontal padding symmetric.
func (p *NativeSelectParts) HideChevron() *NativeSelectParts {
	p.chevron, p.icon = nativeSelectChevronHidden, nil
	return p.applyTrigger()
}

// Chevron draws icon in the trigger's trailing chevron slot, in the muted text
// color, keeping the room the down chevron reserved. A nil icon hides the
// chevron as HideChevron does.
func (p *NativeSelectParts) Chevron(icon *ui.SVG) *NativeSelectParts {
	if icon == nil {
		return p.HideChevron()
	}
	p.chevron, p.icon = nativeSelectChevronIcon, icon
	return p.applyTrigger()
}

// Row gives the trigger a plain value look for the trailing end of a form row:
// no background, border, chevron or horizontal padding, and transparent hover
// and pressed states. Its vertical padding, focus-visible ring and disabled
// dimming stay. The label stays on one line and shrinks or truncates in a
// narrow row; place the trigger after a title that grows, such as Grow(1).
// Combine with Chevron to show a trailing glyph, in either order.
func (p *NativeSelectParts) Row() *NativeSelectParts {
	p.row = true
	return p.applyTrigger()
}

func (p *NativeSelectParts) showsChevron() bool {
	switch p.chevron {
	case nativeSelectChevronIcon:
		return p.icon != nil
	case nativeSelectChevronHidden:
		return false
	}
	return !p.row
}

func (p *NativeSelectParts) applyTrigger() *NativeSelectParts {
	switch {
	case p.chevron == nativeSelectChevronIcon && p.icon != nil:
		icon := p.icon
		p.Trigger.DrawOver(func(painter *ui.Painter, r ui.Rect) {
			t := painter.Theme()
			size := t.Space(4)
			cx := r.X + r.W - t.Space(3)
			cy := r.Y + r.H/2
			painter.Icon(icon, ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}, s.Palette.TextMuted)
		})
	case p.chevron == nativeSelectChevronDefault && !p.row:
		p.Trigger.DrawOver(selectTriggerChevron)
	default:
		p.Trigger.DrawOver(nil)
	}
	room := p.showsChevron()
	if p.row {
		p.Trigger.Style(
			s.Background(s.Transparent), s.BorderWidth(0),
			s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)),
			s.NoShrink(false), s.Shrink(1), s.MinWidth(0),
			themed(func(t *ui.Theme) s.Attr {
				right := float32(0)
				if room {
					right = t.Space(6)
				}
				return s.Padding(t.Space(1.5), right, t.Space(1.5), 0)
			}),
		)
	} else {
		p.Trigger.Style(themed(func(t *ui.Theme) s.Attr {
			right := t.Space(2.5)
			if room {
				right = t.Space(6)
			}
			return s.Padding(t.Space(1.5), right, t.Space(1.5), t.Space(2.5))
		}))
	}
	return p
}

// NativeSelect chooses a value through MyGo's operating-system menu. The trigger
// uses Onevra styling, not an OS select widget. It displays the selected option's
// Short when set, else its Label (empty if absent), and names itself with that
// value; Children adds to the trigger's built-in text rather than replacing it.
// Set NativeSelectOption.Short for a shorter trigger text than the menu item.
// Callers should supply an accessible Label such as .Trigger.Label("Destination"),
// which replaces the value-as-name default.
// Enter, Space and Down open the focused trigger's menu. An empty option list
// disables the trigger. The options are read once, when building the select,
// and their order must stay stable.
//
// For the trailing value of a settings row, use Row, optionally with Chevron:
//
//	ui.Row().Style(s.Width(s.Fill)).Children(func() {
//		components.Text("Destination").Style(s.Grow(1))
//		components.NativeSelect(dest, options).Row().Chevron(lucide.ChevronRight()).
//			Trigger.Label("Destination")
//	})
//
// Use HideChevron to drop the trigger's chevron and symmetric padding without
// making the trigger plain.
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
				if option.Short != "" {
					return option.Short
				}
				return option.Label
			}
		}
		return ""
	}
	b.Label(label).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	return p
}
