package components

import (
	"testing"

	"github.com/auron-labs/mygo/ui"
)

// The headless Tester reads back the traits of the focused editor, which
// reach the on-screen keyboard.
func TestTextBoxKeyboardOptionsReachEditor(t *testing.T) {
	for _, returnKey := range []ui.ReturnKeyKind{ui.ReturnDefault, ui.ReturnNext} {
		email := ui.NewSignal("")
		tt := ui.NewTester(func() {
			TextBox(email, TextBoxOptions{ReturnKey: returnKey, Keyboard: ui.KeyboardEmail}).Label("Email")
		}, 300, 120)
		if err := tt.Click("Email"); err != nil {
			t.Fatal(err)
		}
		tt.Type("hi")
		traits := tt.TextInputState().Traits
		if traits.ReturnKey != returnKey || traits.Keyboard != ui.KeyboardEmail {
			t.Fatalf("traits = %+v, want return key %v and the email keyboard", traits, returnKey)
		}
		if email.Peek() != "hi" {
			t.Fatalf("value = %q", email.Peek())
		}
	}
}

func TestNumberInputKeyboardOptionsReachEditor(t *testing.T) {
	amount := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		NumberInput(amount, 0, 10, 0.5, NumberInputOptions{
			HideStepper: true,
			ReturnKey:   ui.ReturnNext,
		}).Label("Amount")
	}, 300, 120)
	if err := tt.Click("Amount"); err != nil {
		t.Fatal(err)
	}
	tt.Type("3")
	tt.Key(0, ui.KeyEnter)
	if got := tt.TextInputState().Traits; got.ReturnKey != ui.ReturnNext || got.Keyboard != ui.KeyboardDecimal {
		t.Fatalf("traits = %+v, want the Next return key and the decimal keyboard", got)
	}
	if amount.Peek() != 3 {
		t.Fatalf("value = %v, want 3", amount.Peek())
	}
}

func TestNumberKeyboardDefaults(t *testing.T) {
	for _, tc := range []struct {
		lo, hi, step float64
		want         ui.KeyboardKind
	}{
		{0, 100, 1, ui.KeyboardNumber},
		{-10, 10, 1, ui.KeyboardNumber},
		{0, 1, 0.1, ui.KeyboardDecimal},
		{0, 10, 0.25, ui.KeyboardDecimal},
		{0.5, 10, 1, ui.KeyboardDecimal},
	} {
		if got := numberKeyboard(ui.KeyboardDefault, tc.lo, tc.hi, tc.step); got != tc.want {
			t.Errorf("numberKeyboard(%v, %v, %v) = %v, want %v", tc.lo, tc.hi, tc.step, got, tc.want)
		}
	}
	if got := numberKeyboard(ui.KeyboardEmail, 0, 1, 0.1); got != ui.KeyboardEmail {
		t.Errorf("explicit keyboard overridden: %v", got)
	}
}
