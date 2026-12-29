// App reports the geometry a phone's host gives a window, for the table of
// package devices: it puts itself in each state of a profile (the keyboard
// up, on its side, under a navigation bar, above a bar of tabs) and logs one
// line, "mygo-device: {...}", which devices/capture reads from the system's
// log:
//
//	go run ./devices/capture -platform android -name "Pixel 9"
package main

import (
	"encoding/json"
	"log"
	"reflect"
	"sync"
	"time"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/devices"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

const (
	// settle is how long a window's geometry must stay the same to count,
	// longer than the systems' transitions; limit is when to give up on a
	// state.
	settle = 3 * time.Second
	limit  = 30 * time.Second
)

// report is the line the app logs.
type report struct {
	Scale     float32                          `json:"scale"`
	TextScale float32                          `json:"textScale"`
	Screens   map[devices.State]devices.Screen `json:"screens"`
}

// probe is what a window last read of itself.
type probe struct {
	mu               sync.Mutex
	screen           devices.Screen
	scale, textScale float32
	// field shows a focused text field, which brings the keyboard up.
	field *ui.Signal[bool]
}

func (p *probe) read() (devices.Screen, float32, float32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.screen, p.scale, p.textScale
}

func newWindow(title string, hidden bool) (*mygo.Window, *probe) {
	p := &probe{field: ui.NewSignal(false)}
	value := ui.NewSignal("")
	w := mygo.NewWindow(mygo.WindowOptions{Title: title, Hidden: hidden, Content: ui.View(func() {
		c := ui.Current()
		safe, size, reserved, scale := c.SafeArea(), c.Size(), c.Reserved(), c.Scale()
		ui.Effect(func() {
			in, sz, r := safe.Get(), size.Get(), reserved.Get()
			rects := func(v []ui.Rect) []devices.Rect {
				var out []devices.Rect
				for _, f := range v {
					out = append(out, devices.Rect{X: f.X, Y: f.Y, Width: f.W, Height: f.H})
				}
				return out
			}
			screen := devices.Screen{
				Width: sz.Width, Height: sz.Height,
				Insets:    devices.Insets{Top: in.Top, Right: in.Right, Bottom: in.Bottom, Left: in.Left},
				Divisions: rects(r.Divisions), Occlusions: rects(r.Occlusions),
			}
			switch r.VerticalBar {
			case ui.SideLeft:
				screen.VerticalBar = "left"
			case ui.SideRight:
				screen.VerticalBar = "right"
			}
			p.mu.Lock()
			p.screen, p.scale, p.textScale = screen, scale.Get(), c.Preferences().TextScale
			p.mu.Unlock()
		})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12)).Children(func() {
			ui.Text("Capturing this device")
			ui.Show(func() bool { return p.field.Get() }, func() {
				ui.TextInput(value).Label("Keyboard").AutoFocus()
			})
		})
	})})
	return w, p
}

// wait returns what p reads once ready accepts it and it stayed the same for
// settle, and false after limit without that.
func wait(p *probe, ready func(devices.Screen) bool) (devices.Screen, bool) {
	var last devices.Screen
	since := time.Now()
	for deadline := since.Add(limit); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		now, _, _ := p.read()
		if !reflect.DeepEqual(now, last) {
			last, since = now, time.Now()
			continue
		}
		if now.Width > 0 && ready(now) && time.Since(since) >= settle {
			return now, true
		}
	}
	return last, false
}

func capture(main *mygo.Window, p *probe) {
	r := report{Screens: map[devices.State]devices.Screen{}}
	record := func(state devices.State, p *probe, ready func(devices.Screen) bool) bool {
		screen, ok := wait(p, ready)
		if !ok {
			log.Printf("mygo-device: no %s screen: the host gave %+v", state, screen)
			return false
		}
		r.Screens[state] = screen
		return true
	}
	upright := func(s devices.Screen) bool { return s.Height > s.Width }
	if record(devices.Bare, p, upright) {
		_, r.Scale, r.TextScale = p.read()
		bare := r.Screens[devices.Bare]

		mygo.RunOnMain(func() { p.field.Set(true) })
		record(devices.Keyboard, p, func(s devices.Screen) bool { return s.Insets.Bottom > bare.Insets.Bottom })
		mygo.RunOnMain(func() { p.field.Set(false) })
		wait(p, func(s devices.Screen) bool { return s.Insets.Bottom == bare.Insets.Bottom })

		mygo.SetOrientations(mygo.OrientationLandscape)
		record(devices.Landscape, p, func(s devices.Screen) bool { return s.Width > s.Height })
		mygo.SetOrientations(mygo.OrientationPortrait)
		wait(p, upright)

		var pushed, tab *probe
		mygo.RunOnMain(func() {
			child, cp := newWindow("Navigation", true)
			pushed = cp
			main.Push(child)
		})
		record(devices.NavigationBar, pushed, func(s devices.Screen) bool {
			return upright(s) && !reflect.DeepEqual(s, bare)
		})

		var err error
		mygo.RunOnMain(func() {
			// Tabs without titles have no bar at the top of their pages.
			a, ap := newWindow("", true)
			b, _ := newWindow("", true)
			tab = ap
			_, err = mygo.NewTabs(mygo.TabItem{Window: a}, mygo.TabItem{Window: b})
		})
		if err != nil {
			log.Printf("mygo-device: tabs: %v", err)
		} else {
			record(devices.TabBar, tab, func(s devices.Screen) bool {
				return upright(s) && !reflect.DeepEqual(s, bare)
			})
		}
	}
	line, err := json.Marshal(r)
	if err != nil {
		log.Printf("mygo-device: FAIL: %v", err)
		return
	}
	log.Printf("mygo-device: %s", line)
}

func main() {
	mygo.App.WhenReady(func() {
		w, p := newWindow("Capture", false)
		go capture(w, p)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
