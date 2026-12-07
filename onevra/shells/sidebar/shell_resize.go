package sidebar

import (
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// resizeHandle uses MyGo's pointer capture and keyboard input, overlaid on
// the separator rather than inserting another layout column.
func (s *Shell) resizeHandle(width, maxWidth float32) {
	c := ui.Current()
	handle := ui.Box().Key("left-resize").Style(style.Position(style.Absolute), style.Left(width-3), style.Top(0), style.Bottom(0), style.Width(6), style.Cursor(style.CursorResizeEW)).Focusable().Role(ui.RoleSplitter).Label(l10n.In(c.Locale()).Text("resizeSidebar"))
	next := width
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, _, held := handle.Dragged(); held {
		// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
		handle.Focus()
		next += dx
	}
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	if handle.Shortcut(0, ui.KeyLeft) {
		next -= 10
	}
	if handle.Shortcut(0, ui.KeyRight) {
		next += 10
	}
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if handle.DoubleClicked() {
		s.leftWidth = float32(s.options.LeftWidth)
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	} else if next != width {
		s.leftWidth = max(float32(s.options.LeftMinWidth), min(next, maxWidth))
		c.Invalidate()
	}
	handle.FocusRing(handle.FocusVisible())
}

// rightResizeHandle is resizeHandle for the right sidebar, at the window's
// width less the sidebar's.
func (s *Shell) rightResizeHandle(windowWidth, width, maxWidth float32) {
	c := ui.Current()
	handle := ui.Box().Key("right-resize").Style(style.Position(style.Absolute), style.Left(windowWidth-width-3), style.Top(0), style.Bottom(0), style.Width(6), style.Cursor(style.CursorResizeEW)).Focusable().Role(ui.RoleSplitter).Label(l10n.In(c.Locale()).Text("resizeRightSidebar"))
	next := width
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, _, held := handle.Dragged(); held {
		// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
		handle.Focus()
		next -= dx
	}
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	if handle.Shortcut(0, ui.KeyLeft) {
		next += 10
	}
	if handle.Shortcut(0, ui.KeyRight) {
		next -= 10
	}
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if handle.DoubleClicked() {
		s.rightWidth = float32(s.options.RightWidth)
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	} else if next != width {
		s.rightWidth = max(float32(s.options.RightMinWidth), min(next, maxWidth))
		c.Invalidate()
	}
	handle.FocusRing(handle.FocusVisible())
}

// Separators overlay the surface; they never reserve layout space.
func shellSeparator() {
	ui.Box().Key("separator").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Bottom(0), style.Width(1), style.Background(style.Palette.Border))
}
