// Package plain provides a single-content native window without the default
// title bar. The window title is shown in the draggable header instead, so it
// stays visible while the shell owns only presentation. Applications own
// content, localization, state and lifetime. On phones the system owns the
// window's chrome, so the shell draws no header there; MyGo's root keeps
// content inside the safe area and the shell keeps its toasts off the bars.
package plain

import (
	"runtime"

	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/onevra/internal/phone"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ShellOptions configures a single-content window. Builders and Shell methods
// run synchronously on the UI thread, after MyGo is ready.
type ShellOptions struct {
	// Title names the window and is shown in the shell's header. Later
	// Window().SetTitle calls update both the native title and the header.
	Title string
	// Dimensions are outer DIPs. Defaults are 760x560 with a 360x300 minimum.
	Width, Height, MinWidth, MinHeight int
	// StateKey, when non-empty, has MyGo remember the window's bounds and
	// maximized or full-screen state under this key and restore them at
	// creation. MyGo stores them in its user-data directory, or in the store
	// set with mygo.App.SetWindowStateStore. Use a distinct key per window kind.
	// A summoned panel normally leaves it empty and repositions itself on the
	// pointer's display before every Show; if a panel uses one, make it unique
	// to that panel window kind.
	StateKey string
	// Hidden allows the application to install lifecycle handlers before showing.
	Hidden bool
	// Panel makes the window a MyGo panel, as for a launcher, quick entry or
	// scratchpad: it floats above the windows of all apps, on every Space or
	// virtual desktop, stays out of the Dock, taskbar and app switcher, and on
	// macOS takes the keyboard without activating the app. Panels cannot be
	// minimized, maximized or go full screen, so the shell hides the native
	// window controls on desktops; on Windows it draws only the working Close
	// caption button. It draws no replacement close control on macOS or Linux.
	// The shell does not register a global shortcut, hide on blur or turn close
	// into hide: the application owns that lifecycle through Window, typically
	// creating the panel Hidden and repositioning it before every Show.
	Panel bool
	// HeaderLeading builds optional leading header content, such as a segmented
	// tab list. It replaces the header title, which remains the native window
	// title; build a title inside it if the header should also show one. It runs
	// on the UI thread and must not start background work. Desktops only:
	// phones draw no header.
	HeaderLeading func()
	// HeaderActions builds optional trailing controls at the right of the
	// header, before the Windows caption buttons (only Close for a panel), such
	// as a Settings action. It runs on the UI thread and must not start
	// background work. Desktops only: phones draw no header.
	HeaderActions func()
	// Content is automatically inset below the draggable window-control area on
	// desktops, and by the phone's safe area on phones. Dialogs inherit the
	// desktop drag strip and remain relative to the whole window.
	Content func()
	// ContentBehindHeader extends Content to the top of the window, behind
	// the unpainted header, such as for content that scrolls under it. Use
	// HeaderHeight(c) as top padding to keep controls below the header.
	ContentBehindHeader bool
	// Theme, when set, returns the frame's theme; Shell installs it before
	// building anything, so its own surfaces and all content use it. It runs
	// on every frame, so it can follow application state; pass theme.Onevra
	// for Onevra's palettes. Nil keeps MyGo's frame theme. Light or dark
	// belongs to mygo.Theme.SetSource, which also covers native chrome.
	Theme func() *ui.Theme
	// Toasts places the window's toasts; top placements also clear the
	// window-control area.
	Toasts components.ToastOptions
}

// Shell owns presentation only; Window exposes MyGo's original lifecycle API.
type Shell struct {
	window  *mygo.Window
	host    windowHost
	options ShellOptions
}

type windowHost interface {
	Invalidate()
	Minimize()
	ToggleMaximize()
	IsMaximized() bool
	Close()
	Title() string
}

// NewShell hides the standard title bar. Regular windows retain native
// macOS/Linux window controls and compose Onevra caption buttons on Windows;
// panels hide the native controls on desktops, with only Close composed on
// Windows. It does not show a title or add navigation, persistence, or
// application lifecycle policies; StateKey delegates window geometry to MyGo.
func NewShell(options ShellOptions) *Shell {
	s := newShell(options)
	s.window = mygo.NewWindow(s.nativeOptions())
	s.host = s.window
	if runtime.GOOS == "windows" && !s.options.Panel {
		s.window.OnMaximize(s.refresh)
		s.window.OnUnmaximize(s.refresh)
	}
	return s
}

func newShell(o ShellOptions) *Shell {
	if o.Width <= 0 {
		o.Width = 760
	}
	if o.Height <= 0 {
		o.Height = 560
	}
	if o.MinWidth <= 0 {
		o.MinWidth = 360
	}
	if o.MinHeight <= 0 {
		o.MinHeight = 300
	}
	o.Width, o.Height = max(o.Width, o.MinWidth), max(o.Height, o.MinHeight)
	return &Shell{options: o}
}

func (s *Shell) nativeOptions() mygo.WindowOptions {
	o := s.options
	hideWindowButtons := runtime.GOOS == "windows"
	if o.Panel {
		switch runtime.GOOS {
		case "darwin", "linux", "windows":
			hideWindowButtons = true
		}
	}
	options := mygo.WindowOptions{
		Title: o.Title, Width: o.Width, Height: o.Height, MinWidth: o.MinWidth, MinHeight: o.MinHeight, Hidden: o.Hidden, StateKey: o.StateKey,
		TitleBarStyle: mygo.TitleBarHidden, HideWindowButtons: hideWindowButtons, Panel: o.Panel, Content: ui.View(s.view),
	}
	if !o.Panel {
		options.TrafficLightPosition = &mygo.Point{X: 16, Y: 16}
	}
	return options
}

// Window exposes native events and operations. Do not replace its content.
func (s *Shell) Window() *mygo.Window { return s.window }

// SetToasts changes toast placement without recreating the window or toasts.
func (s *Shell) SetToasts(options components.ToastOptions) { s.options.Toasts = options; s.refresh() }

func (s *Shell) refresh() {
	if s.host != nil {
		// TODO(mygo 1.0): w.Invalidate() only repaints in 1.0, and runs no view again: keep what the view shows in signals, and set them (from a goroutine, in c.Post or w.Update)
		s.host.Invalidate()
	}
}

// currentTitle returns the window's current title so the header follows
// SetTitle; before the host exists it falls back to the construction value.
func (s *Shell) currentTitle() string {
	if s.host != nil {
		return s.host.Title()
	}
	return s.options.Title
}

func (s *Shell) headerTitle() {
	title := s.currentTitle()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if title == "" {
		ui.Spacer()
		return
	}
	ui.Row().Key("header-title").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
		components.Text(title).Bold().SingleLine().Ellipsis("…")
	})
}

// HeaderHeight is the frame's native-control clearance and modal drag height.
// Shell insets content by this amount on desktops unless
// ContentBehindHeader is set; on phones it insets by Context.SafeArea instead.
func HeaderHeight() float32 { c := ui.Current(); return max(48, c.TitleBar().Height, c.Theme().Rem(3)) }

func (s *Shell) view() {
	c := ui.Current()
	if s.options.Theme != nil {
		c.SetTheme(s.options.Theme())
	}
	if phone.On() {
		s.phoneView()
		return
	}
	height := HeaderHeight()
	inset := height
	if s.options.ContentBehindHeader {
		inset = 0
	}
	components.WithDialogWindowDrag(height, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Overflow(style.Clip)).Children(func() {
			// TODO(mygo 1.0): .Padding(inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Key("content").Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(inset, 0, 0, 0)).Children(func() {
				if s.options.Content != nil {
					s.options.Content()
				}
			})
			// TODO(mygo 1.0): c.TitleBar() returns a ui.Reader[ui.TitleBar] in 1.0: read it with Get in a binding to follow it
			bar := c.TitleBar()
			// Leave a gap beyond the macOS window controls so the title does not
			// sit against the traffic lights.
			leftInset := max(8, bar.Left)
			if runtime.GOOS == "darwin" && bar.Left > 0 {
				leftInset += 16
			}
			// TODO(mygo 1.0): .Height(height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(max(8, bar.Right)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			header := ui.Row().Key("header").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Height(height), style.Padding(6, max(8, bar.Right), 6, leftInset), style.Align(style.Center)).DragWindow()
			if s.options.Panel {
				// Panels cannot maximize, so their header keeps the double click from
				// reaching the title-bar behavior of DragWindow.
				// TODO(mygo 1.0): WindowDoubleClicked() is gone: use .OnWindowDoubleClick(func() { … })
				header.WindowDoubleClicked()
			}
			header.Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if s.options.HeaderLeading != nil {
					ui.Row().Key("header-leading").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
						s.options.HeaderLeading()
					})
				} else {
					s.headerTitle()
				}
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if s.options.HeaderActions != nil {
					ui.Row().Key("header-actions").Style(style.NoShrink(true), style.Gap(4)).Children(func() { s.options.HeaderActions() })
				}
				if runtime.GOOS == "windows" {
					s.captionButtons()
				}
			})
		})
	})
	toasts := s.options.Toasts
	if toasts.Placement.Top() {
		toasts.Inset += height
	}
	components.Toasts(toasts)
}

// phoneView builds the phone's window: the system owns its chrome, so
// there is no header to drag, no caption buttons and no window-control
// room. MyGo's root already keeps content inside the safe area, with the
// root's background filling under the bars; the shell applies
// Context.SafeArea itself only to what draws over them, as the toasts at
// their edge.
func (s *Shell) phoneView() {
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Overflow(style.Clip)).Children(func() {
		if s.options.Content != nil {
			s.options.Content()
		}
	})
	components.Toasts(phone.ToastOptions(s.options.Toasts))
}

func captionButton(icon *ui.SVG, name string) ui.Element {
	c := ui.Current()
	size := max(32, c.Theme().Rem(2))
	return components.Button("", components.ButtonGhost).Label(name).Size(size, size).Padding(0).Children(func() {
		components.Icon(icon).Size(c.Theme().Rem(.875), c.Theme().Rem(.875))
	})
}

func (s *Shell) captionButtons() {
	c := ui.Current()
	w, m := s.host, l10n.In(c.Locale())
	ui.Row().Key("window-controls").Style(style.NoShrink(true), style.Gap(4)).Children(func() {
		if !s.options.Panel {
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if captionButton(lucide.Minus(), m.Text("minimizeWindow")).Clicked() && w != nil {
				w.Minimize()
			}
			icon, name := lucide.Square(), m.Text("maximizeWindow")
			if w != nil && w.IsMaximized() {
				icon, name = lucide.Copy(), m.Text("restoreWindow")
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if captionButton(icon, name).MaximizeButton().Clicked() && w != nil {
				w.ToggleMaximize()
			}
		}
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if captionButton(lucide.X(), m.Text("closeWindow")).Clicked() && w != nil {
			w.Close()
		}
	})
}
