// Package devices holds the geometry of phones as data, so that a test or
// an agent names a device rather than typing its sizes:
//
//	p, err := devices.Find("iPhone 17")
//	tt, err := p.NewTester(view, devices.TabBar)
//
// The table (profiles.json) says where each profile's numbers came from. A
// captured one is what the host of a simulator, emulator or device gave an
// app (see devices/capture); a seeded one is from published values, which no
// app saw, and lacks the screens nothing publishes.
package devices

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/auron-labs/mygo/ui"
)

//go:embed profiles.json
var table []byte

// The sources of a profile's numbers.
const (
	Captured = "captured"
	Seeded   = "seeded"
)

// State is what covers a phone's screen besides its status bar, cutout and
// gesture area.
type State string

// The states of a profile's screens.
const (
	// Bare is an upright screen without bars of the app's or a keyboard.
	Bare State = "bare"
	// NavigationBar is the system's bar over a page (Window.Push).
	NavigationBar State = "navigationBar"
	// TabBar is the system's bar of tabs (mygo.NewTabs).
	TabBar State = "tabBar"
	// Keyboard is the on-screen keyboard showing.
	Keyboard State = "keyboard"
	// Landscape is the screen on its side, without bars or a keyboard.
	Landscape State = "landscape"
)

// Insets are how far in from each edge of the window the system covers it,
// in DIPs.
type Insets struct {
	Top    float32 `json:"top"`
	Right  float32 `json:"right"`
	Bottom float32 `json:"bottom"`
	Left   float32 `json:"left"`
}

// Rect is a box in the window's DIPs.
type Rect struct {
	X      float32 `json:"x"`
	Y      float32 `json:"y"`
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
}

// Screen is what a host gives a window in one state.
type Screen struct {
	// Width and Height are the window's, in DIPs, the covered areas
	// included.
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
	// Insets are what Context.SafeArea reads.
	Insets Insets `json:"insets"`
	// Divisions, Occlusions and VerticalBar are what Context.Reserved
	// reads.
	Divisions   []Rect `json:"divisions,omitempty"`
	Occlusions  []Rect `json:"occlusions,omitempty"`
	VerticalBar string `json:"verticalBar,omitempty"`
}

// Profile is a phone running a version of its system.
type Profile struct {
	Name string `json:"name"`
	// Platform is "ios" or "android".
	Platform string `json:"platform"`
	// OS is the system's version, such as "26".
	OS string `json:"os"`
	// Scale is the device pixels of a DIP, and TextScale how many times
	// larger than usual the user's text is.
	Scale     float32 `json:"scale"`
	TextScale float32 `json:"textScale"`
	// Source is Captured or Seeded, and From where the numbers came from.
	Source  string           `json:"source"`
	From    string           `json:"from"`
	Screens map[State]Screen `json:"screens"`
}

var profiles = sync.OnceValue(func() []Profile {
	var p []Profile
	if err := json.Unmarshal(table, &p); err != nil {
		panic("devices: profiles.json: " + err.Error())
	}
	return p
})

// All returns the profiles, in the table's order.
func All() []Profile { return slices.Clone(profiles()) }

// Find returns the profile named name, whatever its letters' case.
func Find(name string) (Profile, error) {
	var names []string
	for _, p := range profiles() {
		if strings.EqualFold(p.Name, name) {
			return p, nil
		}
		names = append(names, p.Name)
	}
	return Profile{}, fmt.Errorf("devices: no profile %q; there are %s", name, strings.Join(names, ", "))
}

// Screen returns the screen with states covering it. NavigationBar, TabBar
// and Keyboard combine; Bare adds nothing; Landscape stands alone. It fails
// for a state the profile has no numbers for, which a capture adds.
func (p Profile) Screen(states ...State) (Screen, error) {
	screen := func(s State) (Screen, error) {
		if v, ok := p.Screens[s]; ok {
			return v, nil
		}
		return Screen{}, fmt.Errorf("devices: %s has no %q screen (%s profile): capture it with devices/capture", p.Name, s, p.Source)
	}
	for _, s := range states {
		switch s {
		case Bare, NavigationBar, TabBar, Keyboard:
		case Landscape:
			if slices.ContainsFunc(states, func(o State) bool { return o != Landscape && o != Bare }) {
				return Screen{}, errors.New("devices: landscape does not combine with bars or the keyboard")
			}
			return screen(Landscape)
		default:
			return Screen{}, fmt.Errorf("devices: no state %q", s)
		}
	}
	bare, err := screen(Bare)
	if err != nil {
		return Screen{}, err
	}
	out := bare
	// What the bar of tabs takes of the window from below, where the window
	// ends above it (Android): the keyboard covers that much less of it.
	var underTabs float32
	// In this order, the keyboard going over the bar of tabs.
	for _, s := range []State{NavigationBar, TabBar, Keyboard} {
		if !slices.Contains(states, s) {
			continue
		}
		v, err := screen(s)
		if err != nil {
			return Screen{}, err
		}
		out.Height += v.Height - bare.Height
		switch s {
		case NavigationBar:
			out.Insets.Top = v.Insets.Top
		case TabBar:
			out.Insets.Bottom = v.Insets.Bottom
			underTabs = bare.Height - v.Height
		case Keyboard:
			out.Insets.Bottom = max(out.Insets.Bottom, v.Insets.Bottom-underTabs)
		}
	}
	return out, nil
}

// Preferences are what the phone's system tells an app of its user's
// settings and its pointer: the text scale, and a finger, which wants larger
// targets and cannot hover.
func (p Profile) Preferences() ui.Preferences {
	return ui.Preferences{
		TextScale: p.TextScale,
		Pointer:   ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true,
	}
}

// NewTester makes view in the window of p with states covering it, at its
// scale and with its Preferences, as a phone's: it follows fingers and lays
// out inside the insets. The view's own checks of the system (runtime.GOOS) are not
// changed; see package devices/formfactor.
func (p Profile) NewTester(view func(), states ...State) (*ui.Tester, error) {
	s, err := p.Screen(states...)
	if err != nil {
		return nil, err
	}
	tt := ui.NewTesterWith(view, s.Width, s.Height, ui.TesterOptions{Preferences: p.Preferences()})
	tt.SetScale(p.Scale)
	s.Apply(tt)
	return tt, nil
}

// Apply gives tt the screen's size, insets and reserved regions.
func (s Screen) Apply(tt *ui.Tester) {
	tt.Resize(s.Width, s.Height)
	tt.SetInsets(s.Insets.Top, s.Insets.Right, s.Insets.Bottom, s.Insets.Left)
	rects := func(in []Rect) []ui.Rect {
		var out []ui.Rect
		for _, r := range in {
			out = append(out, ui.Rect{X: r.X, Y: r.Y, W: r.Width, H: r.Height})
		}
		return out
	}
	reserved := ui.Reserved{Divisions: rects(s.Divisions), Occlusions: rects(s.Occlusions)}
	switch s.VerticalBar {
	case "left":
		reserved.VerticalBar = ui.SideLeft
	case "right":
		reserved.VerticalBar = ui.SideRight
	}
	tt.SetReserved(reserved)
}
