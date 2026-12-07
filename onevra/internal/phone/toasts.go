package phone

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/ui"
)

// ToastOptions returns o with the window's covered edge added to its Inset,
// so the toast stack clears the system bar its placement meets. The shells
// alone apply the safe area; components never handle insets.
func ToastOptions(o components.ToastOptions) components.ToastOptions {
	c := ui.Current()
	// TODO(mygo 1.0): c.SafeArea() returns a ui.Reader[ui.Insets] in 1.0: read it with Get in a binding to follow it
	top, _, bottom, _ := c.SafeArea()
	if o.Placement.Top() {
		o.Inset += top
	} else {
		o.Inset += bottom
	}
	return o
}
