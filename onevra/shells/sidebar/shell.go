package sidebar

import (
	"math"
	"runtime"
	"time"

	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/onevra/internal/phone"
	"github.com/auron-labs/mygo/onevra/internal/shelltheme"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TabBarColors colour the phone's bottom tab bar; an unset colour keeps the
// theme's. Set Background, Selected and Unselected with style.Color values;
// style.LightDark gives a different colour per mode while a plain colour keeps
// the bar the same in both. TopBorder draws a 1-DIP line along the bar's top
// when set; unset draws none. Desktops ignore it.
type TabBarColors struct {
	Background style.Color // default style.Palette.Surface
	Selected   style.Color // selected tab's icon and label; default style.Palette.Accent
	Unselected style.Color // other tabs; default style.Palette.TextMuted
	TopBorder  style.Color // 1-DIP line along the bar's top; unset draws none
}

// ShellOptions describes a window and its default sidebar-and-content page.
// Content builders run synchronously on the UI thread.
type ShellOptions struct {
	Title string
	// Hidden creates the window without showing or focusing it. Applications
	// can later call Window().Show or Window().ShowInactive.
	Hidden bool
	// Window dimensions and constraints are outer DIPs. Non-positive width and
	// height default to 820 and 740, respectively, for both initial and minimum
	// sizes. Explicit positive values override each default independently.
	// Initial dimensions are raised to the corresponding minimum if needed.
	Width, Height, MinWidth, MinHeight int
	// StateKey, when non-empty, has MyGo remember the window's bounds and
	// maximized or full-screen state under this key and restore them at
	// creation. MyGo stores them in its user-data directory, or in the store
	// set with mygo.App.SetWindowStateStore. Use a distinct key per window kind.
	StateKey string
	// Left and Content build full-height regions behind the floating header.
	// Use HeaderHeight as a function-valued top padding, as
	// style.PaddingTop(HeaderHeight), to keep controls below it while allowing
	// a region's background to extend to the top. Nil leaves it empty.
	Left, Content func()
	// ContentTitle builds the leading main-content titlebar area. It may contain
	// a title, breadcrumbs or actions; nil leaves it blank. Shell clips it to
	// the room after the sidebar control and hides it on replacement pages.
	ContentTitle func()
	// LeftHeader builds trailing actions beside the sidebar toggle, within the
	// expanded sidebar's header. It is clipped to the available safe area and
	// omitted while collapsed, animating, or showing a replacement page.
	LeftHeader func()
	// LeftToggleTrailing moves the sidebar toggle to the trailing edge of the
	// expanded sidebar's header, after LeftHeader, when it fits. While the
	// sidebar is collapsed or animating, the toggle keeps its leading place.
	// Phones have no sidebars and ignore it.
	LeftToggleTrailing bool
	// LeftToolbar builds a fixed bottom toolbar beneath Left; nil omits it.
	// Use IconButton for actions and ui.Spacer for trailing alignment.
	LeftToolbar func()
	// Default left sidebar width in DIPs; non-positive values use 220.
	// Clamped to LeftMinWidth/LeftMaxWidth at creation. Dragging or focused
	// arrow keys adjust the width; double-clicking the separator restores it.
	// Shell retains the chosen width across toggles and page changes.
	LeftWidth int
	// LeftMinWidth defaults to 120 DIPs when non-positive. A non-positive
	// LeftMaxWidth adds no fixed limit; a positive maximum below the minimum
	// is raised to the minimum. Visible width is capped only to keep the resize
	// handle inside the viewport, even below the minimum, without discarding
	// the chosen width.
	LeftMinWidth, LeftMaxWidth int
	// The left sidebar starts open.
	LeftCollapsed bool
	// Right, when set, adds a full-height sidebar at the window's trailing
	// edge, outside the floating header, which then spans only Left and
	// Content and ends with the right sidebar's toggle while it is closed. Like Left, it shows
	// the window's material and owns its top inset: use HeaderHeight to
	// keep controls below RightHeader.
	Right func()
	// RightHeader builds the right sidebar's own draggable header, clipped to
	// its width, before the sidebar's toggle, which ends that header while
	// the sidebar is open. It is omitted while the right sidebar is
	// collapsed, animating, or a replacement page shows. On Windows the
	// caption buttons follow the toggle.
	RightHeader func()
	// RightWidth, RightMinWidth and RightMaxWidth are LeftWidth's and its
	// limits for the right sidebar; non-positive values use 320 and 200.
	RightWidth                   int
	RightMinWidth, RightMaxWidth int
	// RightCollapsed starts the right sidebar closed.
	RightCollapsed bool
	// Tabs builds the destinations of the phone's bottom tab bar, in the
	// order given; the bar is built again when the signals it reads change, so
	// selection and badges follow application state. Desktops keep the sidebar's Left list as the
	// navigation and ignore Tabs. On phones, while no entry is Selected, the
	// shell shows Content as a pushed screen — a top bar with a back button,
	// without the tab bar — for the routes a desktop reaches from the
	// sidebar's footer; OnBack reports the back. Nil Tabs leaves the phone
	// without a tab bar.
	Tabs func() []Tab
	// TabBar colours the phone's bottom tab bar. An unset colour keeps the
	// theme's. Desktops ignore it. style.LightDark gives a different colour
	// per mode while a plain colour keeps the bar the same in both.
	TabBar TabBarColors
	// TopActions builds trailing controls at the top bar's end on phones,
	// such as the account or Settings button that opens a pushed screen.
	// Phones only: desktops leave footer routes to the sidebar's LeftToolbar.
	TopActions func()
	// OnBack runs when the user takes the pushed screen away on a phone —
	// its back button, the keyboard's Back key or the system's back — to
	// return to the route a tab shows. Nil omits the back button.
	OnBack func()
	// Toasts places the window's toasts; top placements also clear the header.
	Toasts components.ToastOptions
	// Theme, when set, returns the frame's theme; Shell installs it before
	// building anything, so its own surfaces and all content use it. It runs
	// again when the signals it reads change, so it can follow application
	// state; pass theme.Onevra
	// for Onevra's palettes. Nil keeps MyGo's frame theme. Light or dark
	// belongs to mygo.Theme.SetSource, which also covers native chrome.
	Theme func() *ui.Theme
}

// Shell owns window presentation, sidebar state and the active page.
// Applications retain ownership of business state and application lifetime.
// Call its methods on the UI thread, after MyGo is ready.
type Shell struct {
	window  *mygo.Window
	host    shellCaptionWindow
	options ShellOptions
	// page is the replacement page; pageGen changes with every SetPage and
	// hasPage tells whether one is set.
	page      func()
	pageGen   *ui.Signal[int]
	hasPage   *ui.Signal[bool]
	leftOpen  *ui.Signal[bool]
	leftWidth *ui.Signal[float32]
	// rightOpen and rightWidth are the right sidebar's, as leftOpen and
	// leftWidth.
	rightOpen  *ui.Signal[bool]
	rightWidth *ui.Signal[float32]
	toasts     *ui.Signal[components.ToastOptions]
	maximized  *ui.Signal[bool]
}

// NewShell creates a native window and installs the page container.
// It requests a titlebar material on macOS and Mica with custom caption buttons
// on Windows, whose maximize button brings up Windows 11's snap layouts. If no
// material is effective, it draws an opaque theme background. Other platforms
// retain their native controls. It persists no state itself; StateKey
// delegates window geometry to MyGo.
func NewShell(options ShellOptions) *Shell {
	s := newShell(options)
	s.window = mygo.NewWindow(s.nativeOptions())
	s.host = s.window
	if runtime.GOOS == "windows" {
		s.window.OnMaximize(s.refresh)
		s.window.OnUnmaximize(s.refresh)
	}
	return s
}

const (
	defaultWindowWidth  = 820
	defaultWindowHeight = 740
)

func newShell(options ShellOptions) *Shell {
	if options.Width <= 0 {
		options.Width = defaultWindowWidth
	}
	if options.Height <= 0 {
		options.Height = defaultWindowHeight
	}
	if options.MinWidth <= 0 {
		options.MinWidth = defaultWindowWidth
	}
	if options.MinHeight <= 0 {
		options.MinHeight = defaultWindowHeight
	}
	options.Width = max(options.Width, options.MinWidth)
	options.Height = max(options.Height, options.MinHeight)
	if options.LeftWidth <= 0 {
		options.LeftWidth = 220
	}
	if options.LeftMinWidth <= 0 {
		options.LeftMinWidth = 120
	}
	options.LeftWidth = max(options.LeftWidth, options.LeftMinWidth)
	if options.LeftMaxWidth > 0 {
		options.LeftMaxWidth = max(options.LeftMaxWidth, options.LeftMinWidth)
		options.LeftWidth = min(options.LeftWidth, options.LeftMaxWidth)
	}
	if options.RightWidth <= 0 {
		options.RightWidth = 320
	}
	if options.RightMinWidth <= 0 {
		options.RightMinWidth = 200
	}
	options.RightWidth = max(options.RightWidth, options.RightMinWidth)
	if options.RightMaxWidth > 0 {
		options.RightMaxWidth = max(options.RightMaxWidth, options.RightMinWidth)
		options.RightWidth = min(options.RightWidth, options.RightMaxWidth)
	}
	return &Shell{
		options: options, pageGen: ui.NewSignal(0), hasPage: ui.NewSignal(false),
		leftOpen: ui.NewSignal(!options.LeftCollapsed), leftWidth: ui.NewSignal(float32(options.LeftWidth)),
		rightOpen: ui.NewSignal(!options.RightCollapsed), rightWidth: ui.NewSignal(float32(options.RightWidth)),
		toasts: ui.NewSignal(options.Toasts), maximized: ui.NewSignal(false),
	}
}

func (s *Shell) nativeOptions() mygo.WindowOptions {
	o := s.options
	return mygo.WindowOptions{
		Hidden: o.Hidden, Title: o.Title, Width: o.Width, Height: o.Height,
		MinWidth: o.MinWidth, MinHeight: o.MinHeight, StateKey: o.StateKey,
		TitleBarStyle:        mygo.TitleBarHidden,
		HideWindowButtons:    runtime.GOOS == "windows",
		TrafficLightPosition: &mygo.Point{X: 16, Y: 16},
		Transparent:          runtime.GOOS == "darwin",
		Vibrancy:             shellVibrancy(),
		Content:              ui.View(s.view),
	}
}

func shellVibrancy() mygo.Vibrancy {
	switch runtime.GOOS {
	case "darwin":
		return mygo.VibrancySidebar
	case "windows":
		return mygo.VibrancyMica
	default:
		return mygo.VibrancyNone
	}
}

// Window exposes the original MyGo handle for events and lifecycle operations.
// Shell owns its content, title-bar configuration and sidebar layout.
func (s *Shell) Window() *mygo.Window { return s.window }

// SetPage replaces the entire default page, including sidebar controls.
// Nil restores the default page and its previous sidebar expansion state.
// Replacement pages receive an opaque background and the same floating header
// as the default page. The builder owns its top inset; use
// HeaderHeight to keep interactive content below the header.
func (s *Shell) SetPage(page func()) {
	s.page = page
	s.hasPage.Set(page != nil)
	s.pageGen.Set(s.pageGen.Peek() + 1)
}

// LeftWidth reports the chosen sidebar width in DIPs, independent of viewport
// clipping, collapse or page replacement.
func (s *Shell) LeftWidth() float32 { return s.leftWidth.Get() }

// SetLeftWidth restores or changes the chosen width within the configured limits.
// Non-finite values are ignored. This does not change the double-click default.
func (s *Shell) SetLeftWidth(width float32) {
	if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		return
	}
	width = max(float32(s.options.LeftMinWidth), width)
	if s.options.LeftMaxWidth > 0 {
		width = min(width, float32(s.options.LeftMaxWidth))
	}
	s.leftWidth.Set(width)
}

// LeftExpanded reports the requested state, including during an animation.
func (s *Shell) LeftExpanded() bool { return s.leftOpen.Peek() }

// SetLeftExpanded animates the interior layout without resizing the window.
func (s *Shell) SetLeftExpanded(open bool) { s.leftOpen.Set(open) }

// RightWidth reports the chosen right sidebar width in DIPs, as LeftWidth.
func (s *Shell) RightWidth() float32 { return s.rightWidth.Peek() }

// SetRightWidth restores or changes the chosen right sidebar width, as
// SetLeftWidth.
func (s *Shell) SetRightWidth(width float32) {
	if math.IsNaN(float64(width)) || math.IsInf(float64(width), 0) {
		return
	}
	width = max(float32(s.options.RightMinWidth), width)
	if s.options.RightMaxWidth > 0 {
		width = min(width, float32(s.options.RightMaxWidth))
	}
	s.rightWidth.Set(width)
}

// RightExpanded reports the right sidebar's requested state, including
// during an animation. It is false without ShellOptions.Right.
func (s *Shell) RightExpanded() bool { return s.rightOpen.Peek() && s.options.Right != nil }

// SetRightExpanded animates the right sidebar without resizing the window.
func (s *Shell) SetRightExpanded(open bool) { s.rightOpen.Set(open) }

// refresh takes the window's maximized state into what the caption buttons
// show; the window reports it with events.
func (s *Shell) refresh() {
	if s.host == nil {
		return
	}
	update := func() { s.maximized.Set(s.host.IsMaximized()) }
	if s.window != nil {
		s.window.Update(update)
		return
	}
	update()
}

// headerHeight is the floating Shell header's height in the window c.
func headerHeight(c *ui.Context) float32 {
	return max(48, c.TitleBar().Get().Height, c.Theme().Rem(3))
}

// HeaderHeight returns the floating Shell header's height in DIPs,
// accounting for native window controls and the active theme's font size.
// Call it from a content builder; Shell does not automatically inset Left,
// Content or pages. It follows the title bar and text scale where it is read
// in a binding: pass it as a function-valued property, as
// style.PaddingTop(HeaderHeight).
// The header remains above content for window dragging and header controls;
// keep interactive body content below this height. On phones the shell's top
// bar uses the same height below the status bar, so content clears both with
// the one call.
func HeaderHeight() float32 { return headerHeight(ui.Current()) }

const sidebarDuration = 220 * time.Millisecond

func openFraction(open bool) float32 {
	if open {
		return 1
	}
	return 0
}

func (s *Shell) view() {
	// The theme must be installed before any widget is created.
	c := ui.Current()
	shelltheme.Install(s.options.Theme)
	if phone.On() {
		s.phoneView()
		return
	}
	components.WithDialogWindowDrag(ui.Untrack(func() float32 { return headerHeight(c) }), func() { s.build() })
	s.toastViewport(func(o components.ToastOptions) components.ToastOptions {
		if o.Placement.Top() {
			o.Inset += headerHeight(c)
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

// SetToasts changes toast placement without recreating the window or toasts.
// Call on the UI thread.
func (s *Shell) SetToasts(options components.ToastOptions) { s.toasts.Set(options) }

// themed is a style that reads the window's theme, so a theme change restyles
// the element.
func themed(attrs func(t *ui.Theme) style.Attr) style.Attr {
	c := ui.Current()
	return style.Dynamic(func() style.Attr { return attrs(c.Theme()) })
}

func (s *Shell) build() {
	c := ui.Current()
	vibrant := c.Vibrancy()
	c.Root().Style(style.Dynamic(func() style.Attr {
		if vibrant.Get() {
			return style.Background(style.Transparent)
		}
		return style.Attr{}
	}))
	// solid fills an element with the theme unless the window's material
	// shows through.
	solid := func(color style.Color) style.Attr {
		return style.Dynamic(func() style.Attr {
			if vibrant.Get() {
				return style.Attr{}
			}
			return style.Background(color)
		})
	}
	background := style.Palette.Background.Alpha(1)
	surface := style.Palette.Surface.Alpha(1)

	hasRight := s.options.Right != nil
	hasPage := s.hasPage.Get
	animation := ui.Animation{Duration: sidebarDuration}
	leftProgress := ui.AnimateTo(func() float32 { return openFraction(s.leftOpen.Get()) }, animation)
	rightProgress := ui.AnimateTo(func() float32 { return openFraction(s.rightOpen.Get() && hasRight) }, animation)
	bar := c.TitleBar()
	height := func() float32 { return headerHeight(c) }
	size := c.Size()
	// Keep the full resize handle reachable at the window's right edge.
	maxLeftWidth := func() float32 {
		w := max(float32(0), size.Get().Width-3)
		if s.options.LeftMaxWidth > 0 {
			w = min(w, float32(s.options.LeftMaxWidth))
		}
		return w
	}
	leftWidth := func() float32 { return min(s.leftWidth.Get(), maxLeftWidth()) }
	// The right sidebar yields to the left one, keeping its resize handle
	// inside the room the left sidebar leaves.
	maxRightWidth := func() float32 {
		w := max(float32(0), size.Get().Width-leftWidth()*leftProgress.Get()-3)
		if s.options.RightMaxWidth > 0 {
			w = min(w, float32(s.options.RightMaxWidth))
		}
		return w
	}
	rightWidth := func() float32 { return min(s.rightWidth.Get(), maxRightWidth()) }
	rightShown := func() float32 {
		if hasPage() {
			return 0
		}
		return rightWidth() * rightProgress.Get()
	}
	rightReady := func() bool {
		return !hasPage() && s.rightOpen.Get() && hasRight && rightProgress.Get() == 1
	}
	leftReady := func() bool { return !hasPage() && s.leftOpen.Get() && leftProgress.Get() == 1 }

	// An unpainted header overlays the full-height columns. Only its controls
	// occupy the safe area; builders decide whether to inset their content.
	leftInset := func() float32 {
		b := bar.Get()
		inset := max(8, b.Left)
		if runtime.GOOS == "darwin" && b.Left > 0 {
			inset += 16
		}
		return inset
	}
	// On Windows the caption buttons keep the window's top-right corner in
	// their own layer; the header ending there reserves their room.
	captions := runtime.GOOS == "windows"
	rightInset := func() float32 {
		inset := max(8, bar.Get().Right)
		if captions {
			inset += captionWidth(c)
		}
		return inset
	}
	mainInset := func() float32 {
		if shown := rightShown(); shown > 0 {
			return max(8, rightInset()-shown)
		}
		return rightInset()
	}
	toggleSize := func() float32 { return max(32, c.Theme().Rem(2)) }
	// The sidebar's header ends 8 DIPs before its edge.
	leftRoom := func() float32 { return leftWidth() - 8 - leftInset() }
	// The title starts beyond the leading toggle, aligned with the main
	// surface.
	titleStart := func() float32 {
		return max(8, leftWidth()*leftProgress.Get()+16-leftInset()-toggleSize())
	}
	// headerMode is how the left sidebar's header is laid out: the toggle
	// leading (0), trailing in the sidebar's header (1), or leading with
	// LeftHeader's room before the title (2).
	headerMode := func() int {
		switch {
		case s.options.LeftToggleTrailing && leftReady() && leftRoom() >= toggleSize():
			return 1
		case s.options.LeftHeader != nil && leftReady() && titleStart() > 24:
			return 2
		}
		return 0
	}
	titleInset := func() float32 {
		if headerMode() != 0 {
			// Align the title with the main surface.
			return 24
		}
		return titleStart()
	}
	// toggleInRight reports whether the right sidebar's toggle ends its header
	// while it is open, and the main header's otherwise.
	toggleInRight := func() bool { return hasRight && s.rightOpen.Get() }
	toggleRight := func() {
		IconButton(lucide.PanelRight(), l10n.In(c.Locale()).Text("toggleRightSidebar")).OnClick(func() {
			s.SetRightExpanded(!s.rightOpen.Peek())
		})
	}
	toggleLeft := func() {
		IconButton(lucide.PanelLeft(), l10n.In(c.Locale()).Text("toggleSidebar")).OnClick(func() {
			s.SetLeftExpanded(!s.leftOpen.Peek())
		})
	}

	root := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), solid(background))
	root.Children(func() {
		ui.DynamicOn(s.pageGen.Get, func(int) {
			if s.page != nil {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), style.Background(background)).Children(func() { s.page() })
				return
			}
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip)).Children(func() {
				ui.Show(func() bool { return leftProgress.Get() > 0 }, func() {
					// Only the visible slice changes width. Sidebar content stays put
					// while the opaque main region covers or uncovers it.
					ui.Column().Key("left").Style(style.Width(func() float32 { return leftWidth() * leftProgress.Get() }), style.NoShrink(true), style.Height(style.Fill), style.Overflow(style.Clip), solid(surface)).Children(func() {
						ui.Column().Style(style.Width(leftWidth), style.NoShrink(true), style.Height(style.Fill)).
							Disabled(func() bool { return !s.leftOpen.Get() }).Children(func() {
							ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() {
								if s.options.Left != nil {
									s.options.Left()
								}
							})
							if s.options.LeftToolbar != nil {
								ui.Toolbar(func() { s.options.LeftToolbar() }).
									Style(style.Width(style.Fill), style.NoShrink(true), style.Padding(8))
							}
						})
					})
				})
				ui.Column().Key("content").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Background(background), style.Overflow(style.Clip)).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
						if s.options.Content != nil {
							s.options.Content()
						}
					})
					ui.Show(func() bool { return leftProgress.Get() > 0 }, shellSeparator)
					ui.Show(func() bool { return rightProgress.Get() > 0 }, func() {
						ui.Box().Key("right-separator").Style(style.Position(style.Absolute), style.Right(0), style.Top(0), style.Bottom(0), style.Width(1), style.Background(style.Palette.Border))
					})
				})
				ui.Show(func() bool { return rightProgress.Get() > 0 }, func() {
					// As the left sidebar, only the visible slice changes width.
					ui.Column().Key("right").Style(style.Width(func() float32 { return rightWidth() * rightProgress.Get() }), style.NoShrink(true), style.Height(style.Fill), style.Overflow(style.Clip), solid(surface)).Children(func() {
						ui.Column().Style(style.Width(rightWidth), style.NoShrink(true), style.Height(style.Fill)).
							Disabled(func() bool { return !s.rightOpen.Get() }).Children(func() { s.options.Right() })
					})
				})
			})
		})
		ui.Row().Key("header").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(rightShown), style.Height(height), style.Align(style.Center),
			style.Padding(func() style.Edges { return style.Pad(6, mainInset(), 6, leftInset()) })).
			DragWindow().Children(func() {
			ui.Show(func() bool { return !hasPage() }, func() {
				ui.DynamicOn(headerMode, func(mode int) {
					switch mode {
					case 1:
						ui.Row().Key("left-header").Style(style.Width(leftRoom), style.NoShrink(true), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
							ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
								ui.Spacer()
								if s.options.LeftHeader != nil {
									s.options.LeftHeader()
								}
							})
							toggleLeft()
						})
					case 2:
						toggleLeft()
						ui.Row().Key("left-header").Style(style.Width(func() float32 { return titleStart() - 24 }), style.NoShrink(true), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).Children(func() {
							ui.Spacer()
							s.options.LeftHeader()
						})
					default:
						toggleLeft()
					}
				})
				ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Overflow(style.Clip),
					style.Padding(func() style.Edges { return style.Pad(0, 8, 0, titleInset()) })).Children(func() {
					if s.options.ContentTitle != nil {
						s.options.ContentTitle()
					}
				})
				if hasRight {
					ui.Show(func() bool { return !toggleInRight() }, toggleRight)
				}
			})
		})
		// The header keeps the sidebar's full width at the window's edge
		// while the sidebar slides, so its toggle stays in place.
		ui.Show(func() bool { return rightShown() > 0 }, func() {
			ui.Box().Key("right-header").Style(style.Position(style.Absolute), style.Top(0), style.Right(0), style.Width(rightShown), style.Height(height), style.Overflow(style.Clip)).DragWindow().Children(func() {
				ui.Row().Style(style.Position(style.Absolute), style.Top(0), style.Right(0), style.Width(rightWidth), style.Height(height), style.Align(style.Center), style.Gap(4),
					style.Padding(func() style.Edges { return style.Pad(6, rightInset(), 6, 8) })).Children(func() {
					ui.Show(func() bool { return rightReady() && s.options.RightHeader != nil }, func() {
						ui.Row().Key("right-header-content").Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.Align(style.Center), style.Overflow(style.Clip)).
							Children(func() { s.options.RightHeader() })
					}, func() { ui.Spacer() })
					ui.Show(toggleInRight, toggleRight)
				})
			})
		})
		if captions {
			ui.Row().Key("window-controls-layer").Style(style.Position(style.Absolute), style.Top(0), style.Right(0), style.Height(height), style.Align(style.Center),
				style.Padding(func() style.Edges { return style.Pad(6, max(8, bar.Get().Right), 6, 0) })).Children(func() { s.captionButtons() })
		}
		// The full-height handles win hit testing over the draggable headers.
		ui.Show(leftReady, func() {
			s.resizeHandle(resizer{
				key: "left-resize", label: l10n.In(c.Locale()).Text("resizeSidebar"), sign: 1,
				width: s.leftWidth, current: leftWidth, reset: float32(s.options.LeftWidth), min: float32(s.options.LeftMinWidth), max: maxLeftWidth,
				pos: func() float32 { return leftWidth() - 3 },
			})
		})
		ui.Show(rightReady, func() {
			s.resizeHandle(resizer{
				key: "right-resize", label: l10n.In(c.Locale()).Text("resizeRightSidebar"), sign: -1,
				width: s.rightWidth, current: rightWidth, reset: float32(s.options.RightWidth), min: float32(s.options.RightMinWidth), max: maxRightWidth,
				pos: func() float32 { return size.Get().Width - rightWidth() - 3 },
			})
		})
	})
}
