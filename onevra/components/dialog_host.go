package components

import "github.com/auron-labs/mygo/ui"

// Dialog builds run on the UI thread, which makes one window's view at a
// time, so the scopes of a build are kept by window and gone with it.
var (
	dialogDrags  = map[*ui.Context]float32{}
	dialogLayers = map[*ui.Context]int{}
)

// dialogWindowDrag returns the drag strip height WithDialogWindowDrag set for
// the window being built.
func dialogWindowDrag() float32 { return dialogDrags[ui.Current()] }

// WithDialogWindowDrag supplies the default native window drag strip height
// in DIPs for Dialog and AlertDialog calls made synchronously by build.
// Shell installs this scope automatically; standalone hosts may use it too.
// Non-positive heights disable the default. Nested scopes replace the height
// and restore it on return. This does not add layout or forward pointer events.
// Call during the UI build; do not retain c or launch asynchronous builders.
func WithDialogWindowDrag(height float32, build func()) {
	c := ui.Current()
	previous := dialogDrags[c]
	defer func() {
		if previous > 0 {
			dialogDrags[c] = previous
		} else {
			delete(dialogDrags, c)
		}
	}()
	if height > 0 {
		dialogDrags[c] = height
	} else {
		delete(dialogDrags, c)
	}
	if build != nil {
		build()
	}
}

// dialogDepth is how many Dialog builders of the window are running, so that
// a nested layer knows it is nested.
func dialogDepth() int { return dialogLayers[ui.Current()] }

// inDialog runs build counted as a Dialog builder.
func inDialog(build func()) {
	c := ui.Current()
	dialogLayers[c]++
	defer func() {
		if dialogLayers[c]--; dialogLayers[c] == 0 {
			delete(dialogLayers, c)
		}
	}()
	build()
}
