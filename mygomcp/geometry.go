package mygomcp

import (
	"context"
	"errors"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/auron-labs/mygo/devices"
	"github.com/auron-labs/mygo/ui"
)

// geometry is the window a session lays out in, in DIPs, and the phone it
// stands for, if any.
type geometry struct {
	width, height, scale float32
	device               string
	states               []devices.State
	// screen is the device's, with its insets and reserved regions.
	screen devices.Screen
}

// deviceGeometry is the window of the phone named name with states covering
// it, at scale, or at the phone's for zero.
func deviceGeometry(name string, states []devices.State, scale float32) (geometry, devices.Profile, error) {
	p, err := devices.Find(name)
	if err != nil {
		return geometry{}, p, err
	}
	s, err := p.Screen(states...)
	if err != nil {
		return geometry{}, p, err
	}
	if scale == 0 {
		scale = p.Scale
	}
	return geometry{width: s.Width, height: s.Height, scale: scale, device: p.Name, states: states, screen: s}, p, nil
}

// preferences are the settings a session's view reads: the text scale, and
// on a device a finger for the pointer, as a phone's system says.
func preferences(g geometry, textScale float32) ui.Preferences {
	p := ui.Preferences{TextScale: textScale}
	if g.device != "" {
		p.Pointer, p.AnyPointer, p.NoHover, p.NoAnyHover = ui.PointerCoarse, ui.PointerCoarse, true, true
	}
	return p
}

type deviceInfo struct {
	Name     string          `json:"name"`
	Platform string          `json:"platform"`
	OS       string          `json:"os"`
	Source   string          `json:"source"`
	Width    float32         `json:"width"`
	Height   float32         `json:"height"`
	Scale    float32         `json:"scale"`
	States   []devices.State `json:"states"`
}

func registerDeviceTool(server *mcp.Server) {
	addTool(server, "mygo_devices", "List the phones mygo_set_viewport and fixtures can name: platform, OS version, portrait size in DIPs, scale, and the states whose insets are known. source \"captured\" numbers were read from a simulator, emulator or device; \"seeded\" ones are published values no app has seen.", func(_ context.Context, _ struct{}) (payload, error) {
		var out []deviceInfo
		for _, p := range devices.All() {
			info := deviceInfo{Name: p.Name, Platform: p.Platform, OS: p.OS, Source: p.Source, Scale: p.Scale,
				Width: p.Screens[devices.Bare].Width, Height: p.Screens[devices.Bare].Height}
			for s := range p.Screens {
				info.States = append(info.States, s)
			}
			slices.Sort(info.States)
			out = append(out, info)
		}
		return payload{metadata: struct {
			Devices []deviceInfo `json:"devices"`
		}{out}}, nil
	})
}

// rect is a reserved region in the window's DIPs.
type rect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

func rects(in []rect) ([]devices.Rect, error) {
	var out []devices.Rect
	for _, r := range in {
		for _, v := range []float64{r.X, r.Y, r.Width, r.Height} {
			if !finite(v) || v < 0 || v > maxDimension {
				return nil, errors.New("reserved regions must be finite DIPs from 0 through 4096")
			}
		}
		out = append(out, devices.Rect{X: float32(r.X), Y: float32(r.Y), Width: float32(r.Width), Height: float32(r.Height)})
	}
	return out, nil
}

// apply lays the session's tester out in g, at its scale.
func (g geometry) apply(tt *ui.Tester) {
	tt.SetScale(g.scale)
	g.screen.Width, g.screen.Height = g.width, g.height
	g.screen.Apply(tt)
}
