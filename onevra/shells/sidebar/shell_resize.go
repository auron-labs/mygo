package sidebar

import (
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// resizer describes a sidebar's resize handle. sign is 1 where dragging right
// widens the sidebar and -1 where it narrows it.
type resizer struct {
	key, label string
	sign       float32
	width      *ui.Signal[float32]
	// current is the width shown, which the window can clip below width.
	current  func() float32
	reset    float32
	min      float32
	max, pos func() float32
}

// resizeHandle uses MyGo's pointer capture and keyboard input, overlaid on
// the separator rather than inserting another layout column.
func (s *Shell) resizeHandle(r resizer) {
	handle := ui.Box().Key(r.key).Style(style.Position(style.Absolute), style.Left(r.pos), style.Top(0), style.Bottom(0), style.Width(6), style.Cursor(style.CursorResizeEW)).Focusable().Role(ui.RoleSplitter).Label(r.label)
	set := func(width float32) { r.width.Set(max(r.min, min(width, r.max()))) }
	var startX, startWidth float32
	handle.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Kind == ui.PointerPress && ev.Clicks > 1:
			r.width.Set(r.reset)
		case ev.Kind == ui.PointerPress:
			startX, startWidth = ev.Window.X, ui.Untrack(r.current)
		case ev.Kind == ui.PointerMove:
			set(startWidth + r.sign*(ev.Window.X-startX))
		}
	})
	handle.OnShortcut(0, ui.KeyLeft, func() { set(ui.Untrack(r.current) - r.sign*10) })
	handle.OnShortcut(0, ui.KeyRight, func() { set(ui.Untrack(r.current) + r.sign*10) })
}

// Separators overlay the surface; they never reserve layout space.
func shellSeparator() {
	ui.Box().Key("separator").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Bottom(0), style.Width(1), style.Background(style.Palette.Border))
}
