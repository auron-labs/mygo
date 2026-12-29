//go:build !ios && !android

package flow

import (
	"os"
	"runtime"

	"github.com/auron-labs/mygo/apptest"
	"github.com/auron-labs/mygo/devices"
	"github.com/auron-labs/mygo/devices/formfactor"
	"github.com/auron-labs/mygo/internal/appbackend"
	"github.com/auron-labs/mygo/internal/fake"
	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/ui"
	"github.com/auron-labs/mygo/ui/mobile"
)

// Install has the app stand in for a phone when a flow started it (Start):
// headless, on a fake desktop (package apptest) whose windows have the
// device's screen and follow fingers, with devices/formfactor and ui/mobile
// answering as on its system. It does nothing otherwise, and nothing on a
// phone, which is the real thing.
//
// Call it before App.Run, from init in a file built with the "flow" tag, next
// to an import of plugins/automation, which the flow drives the app through:
//
//	//go:build flow
//
//	package main
//
//	import (
//		"github.com/auron-labs/mygo/apptest/flow"
//		_ "github.com/auron-labs/mygo/plugins/automation"
//	)
//
//	func init() { flow.Install() }
//
// Only the Go view is drawn. The system's navigation bar, tab bar and keyboard
// are drawn by the Swift and Kotlin hosts, so a headless flow has the room
// they take, not their look or behaviour: only a run on a simulator or device
// shows the real thing.
func Install() {
	name := os.Getenv(deviceEnv)
	if name == "" {
		return
	}
	profile, screen, err := lookup(name, parseStates(os.Getenv(statesEnv)))
	if err != nil {
		panic(err)
	}
	apptest.Install()
	phone := fake.Phone{
		Width: float64(screen.Width), Height: float64(screen.Height),
		Scale: float64(profile.Scale), TextScale: float64(profile.TextScale),
		Insets:   insets(screen.Insets),
		Reserved: reserved(screen),
	}
	// The keyboard comes up as text takes it, where its height is known.
	states := append(parseStates(os.Getenv(statesEnv)), devices.Keyboard)
	if up, err := profile.Screen(states...); err == nil {
		k := insets(up.Insets)
		phone.Keyboard = &k
	}
	appbackend.Backend.(*fake.Backend).SetPhone(phone)
	formfactor.Emulate(profile.Platform)
	ui.EmulateTouch()
	switch profile.Platform {
	case "ios":
		mobile.SetLook(mobile.Cupertino)
	case "android":
		mobile.SetLook(mobile.Material)
	}
	if runtime.GOOS == "linux" {
		// The fake desktop needs no display, and nothing may reach one.
		os.Unsetenv("DISPLAY")
		os.Unsetenv("WAYLAND_DISPLAY")
	}
}

func insets(in devices.Insets) platform.Insets {
	return platform.Insets{Top: float64(in.Top), Right: float64(in.Right), Bottom: float64(in.Bottom), Left: float64(in.Left)}
}

func reserved(s devices.Screen) platform.Reserved {
	rects := func(in []devices.Rect) []platform.RectF {
		var out []platform.RectF
		for _, r := range in {
			out = append(out, platform.RectF{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)})
		}
		return out
	}
	return platform.Reserved{Divisions: rects(s.Divisions), Occlusions: rects(s.Occlusions), VerticalBar: s.VerticalBar}
}
