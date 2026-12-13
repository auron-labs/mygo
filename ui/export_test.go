package ui

// HoldPrimarySelection gives the tester a PRIMARY selection holding text,
// as Linux has.
func (t *Tester) HoldPrimarySelection(text string) {
	t.e.host = &primaryTestHost{testHost: t.h, current: text}
}
