package phone

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/ui"
)

// ToastOptions returns o with the window's covered edge added to its Inset,
// so the toast stack clears the system bar its placement meets. The shells
// alone apply the safe area; components never handle insets. It reads the safe
// area as a signal, so call it where a change should rebuild the toasts.
func ToastOptions(o components.ToastOptions) components.ToastOptions {
	safe := ui.Current().SafeArea().Get()
	if o.Placement.Top() {
		o.Inset += safe.Top
	} else {
		o.Inset += safe.Bottom
	}
	return o
}
