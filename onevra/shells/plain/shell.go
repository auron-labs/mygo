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
	"github.com/auron-labs/mygo/onevra/internal/shelltheme"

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
	// HeaderHeight as a function-valued top padding to keep controls below
	// the header.
	ContentBehindHeader bool
	// Theme, when set, returns the frame's theme; Shell installs it before
	// building anything, so its own surfaces and all content use it. It runs
	// again when the signals it reads change, so it can follow application
	// state; pass theme.Onevra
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
	// title, maximized and toasts are what the header, the caption buttons
	// and the toasts show of the window and of SetToasts.
	title     *ui.Signal[string]
	maximized *ui.Signal[bool]
	toasts    *ui.Signal[components.ToastOptions]
}

type windowHost interface {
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
	return &Shell{options: o, title: ui.NewSignal(o.Title), maximized: ui.NewSignal(false), toasts: ui.NewSignal(o.Toasts)}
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
func (s *Shell) SetToasts(options components.ToastOptions) {
	s.update(func() { s.toasts.Set(options) })
}

// refresh takes the window's title and maximized state into what the shell
// shows. The window has no event for a title set with SetTitle, so the header
// follows it at the next refresh. TODO(mygo 1.0): needs a title signal or an
// event on mygo.Window.
func (s *Shell) refresh() {
	if s.host != nil {
		s.update(func() {
			s.title.Set(s.host.Title())
			s.maximized.Set(s.host.IsMaximized())
		})
	}
}

// update changes the signals the view reads, on the thread and in the context
// the window's content runs in.
func (s *Shell) update(fn func()) {
	if s.window != nil {
		s.window.Update(fn)
		return
	}
	fn()
}

func (s *Shell) headerTitle() {
	ui.Show(func() bool { return s.title.Get() != "" }, func() {
		ui.Row().Key("header-title").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
			ui.Text(s.title).Style(style.FontWeight(style.Bold), style.SingleLine(true), style.Ellipsis("…"))
		})
	}, func() { ui.Spacer() })
}

// headerHeight is the frame's native-control clearance in the window c.
func headerHeight(c *ui.Context) float32 {
	return max(48, c.TitleBar().Get().Height, c.Theme().Rem(3))
}

// HeaderHeight is the frame's native-control clearance and modal drag height.
// Shell insets content by this amount on desktops unless
// ContentBehindHeader is set; on phones it insets by Context.SafeArea instead.
// It follows the window's title bar and text scale where it is read in a
// binding: pass it as a function-valued property, as
// style.PaddingTop(HeaderHeight).
func HeaderHeight() float32 { return headerHeight(ui.Current()) }

func (s *Shell) view() {
	c := ui.Current()
	shelltheme.Install(s.options.Theme)
	if phone.On() {
		s.phoneView()
		return
	}
	height := func() float32 { return headerHeight(c) }
	contentTop := height
	if s.options.ContentBehindHeader {
		contentTop = func() float32 { return 0 }
	}
	components.WithDialogWindowDrag(ui.Untrack(height), func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.Overflow(style.Clip)).Children(func() {
			ui.Column().Key("content").Style(style.Width(style.Fill), style.Height(style.Fill), style.PaddingTop(contentTop)).Children(func() {
				if s.options.Content != nil {
					s.options.Content()
				}
			})
			bar := c.TitleBar()
			header := ui.Row().Key("header").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Align(style.Center), style.Dynamic(func() style.Attr {
				b := bar.Get()
				// Leave a gap beyond the macOS window controls so the title does not
				// sit against the traffic lights.
				left := max(8, b.Left)
				if runtime.GOOS == "darwin" && b.Left > 0 {
					left += 16
				}
				return style.Of(style.Height(height()), style.Padding(6, max(8, b.Right), 6, left))
			})).DragWindow()
			if s.options.Panel {
				// Panels cannot maximize, so their header keeps the double click from
				// reaching the title-bar behavior of DragWindow.
				header.OnWindowDoubleClick(func() {})
			}
			header.Children(func() {
				if s.options.HeaderLeading != nil {
					ui.Row().Key("header-leading").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
						s.options.HeaderLeading()
					})
				} else {
					s.headerTitle()
				}
				if s.options.HeaderActions != nil {
					ui.Row().Key("header-actions").Style(style.NoShrink(true), style.Gap(4)).Children(func() { s.options.HeaderActions() })
				}
				if runtime.GOOS == "windows" {
					s.captionButtons()
				}
			})
		})
	})
	s.toastViewport(func(o components.ToastOptions) components.ToastOptions {
		if o.Placement.Top() {
			o.Inset += height()
		}
		return o
	})
}

// toastViewport makes the window's toasts again when SetToasts changes their
// placement or what place adds to their options, the shell's own clearance,
// changes.
func (s *Shell) toastViewport(place func(components.ToastOptions) components.ToastOptions) {
	ui.DynamicOn(func() components.ToastOptions { return place(s.toasts.Get()) }, func(o components.ToastOptions) { components.Toasts(o) })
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
	s.toastViewport(phone.ToastOptions)
}

func captionButton(icon *ui.SVG, name string) ui.Element {
	c := ui.Current()
	return components.Button("", components.ButtonGhost).Label(name).Style(style.Dynamic(func() style.Attr {
		size := max(32, c.Theme().Rem(2))
		return style.Of(style.Width(size), style.Height(size), style.Padding(0))
	})).Children(func() {
		components.Icon(icon).Style(style.Dynamic(func() style.Attr {
			size := c.Theme().Rem(.875)
			return style.Of(style.Width(size), style.Height(size))
		}))
	})
}

func (s *Shell) captionButtons() {
	c := ui.Current()
	w, m := s.host, l10n.In(c.Locale())
	ui.Row().Key("window-controls").Style(style.NoShrink(true), style.Gap(4)).Children(func() {
		if !s.options.Panel {
			captionButton(lucide.Minus(), m.Text("minimizeWindow")).OnClick(func() {
				if w != nil {
					w.Minimize()
				}
			})
			ui.DynamicOn(s.maximized.Get, func(maximized bool) {
				icon, name := lucide.Square(), m.Text("maximizeWindow")
				if maximized {
					icon, name = lucide.Copy(), m.Text("restoreWindow")
				}
				captionButton(icon, name).MaximizeButton().OnClick(func() {
					if w != nil {
						w.ToggleMaximize()
					}
				})
			})
		}
		captionButton(lucide.X(), m.Text("closeWindow")).OnClick(func() {
			if w != nil {
				w.Close()
			}
		})
	})
}
