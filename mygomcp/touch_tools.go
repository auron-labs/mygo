package mygomcp

import (
	"cmp"
	"context"
	"errors"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/auron-labs/mygo/devices"
	"github.com/auron-labs/mygo/ui"
)

const (
	dragSteps          = 8
	defaultLongPressMS = 600
)

type longPressInput struct {
	clickRequest
	HoldMS *float64 `json:"hold_ms,omitempty" jsonschema:"Integer simulated time the finger rests before lifting, 0 through 1000; default 600"`
}

func (in longPressInput) validate() error {
	if err := in.clickRequest.validate(); err != nil {
		return err
	}
	return validateHold(in.HoldMS, defaultLongPressMS)
}

type dragInput struct {
	clickRequest
	ToX        float64  `json:"to_x" jsonschema:"Horizontal observation pixel coordinate where the finger ends"`
	ToY        float64  `json:"to_y" jsonschema:"Vertical observation pixel coordinate where the finger ends"`
	DurationMS float64  `json:"duration_ms" jsonschema:"Integer simulated time the finger takes to move, 0 through 1000; a drag lifted while moving flings, which needs about 1 through 800"`
	HoldMS     *float64 `json:"hold_ms,omitempty" jsonschema:"Integer simulated time the finger rests at the end before lifting, 0 through 1000; default 0, which lifts while still moving"`
	Cancel     bool     `json:"cancel,omitempty" jsonschema:"End with a system cancel, as when a system gesture or a call takes the finger, instead of lifting"`
}

func (in dragInput) validate() error {
	if err := in.clickRequest.validate(); err != nil {
		return err
	}
	if !finite(in.ToX) || !finite(in.ToY) || in.ToX < 0 || in.ToY < 0 {
		return &targetError{Code: "out_of_bounds", Message: "to_x and to_y must be finite nonnegative pixel coordinates"}
	}
	if err := (advanceInput{Milliseconds: in.DurationMS}).validate(); err != nil {
		return err
	}
	return validateHold(in.HoldMS, 0)
}

func validateHold(hold *float64, def float64) error {
	return (advanceInput{Milliseconds: holdMS(hold, def)}).validate()
}

func holdMS(hold *float64, def float64) float64 {
	if hold == nil {
		return def
	}
	return *hold
}

type viewportInput struct {
	SessionID  string          `json:"session_id"`
	Device     string          `json:"device,omitempty" jsonschema:"A phone of mygo_devices, in place of width, height and the insets"`
	States     []devices.State `json:"states,omitempty" jsonschema:"What covers the device's screen: navigationBar, tabBar and keyboard combine; landscape stands alone"`
	Width      int             `json:"width,omitempty" jsonschema:"Window width in DIPs, including the areas the insets cover"`
	Height     int             `json:"height,omitempty" jsonschema:"Window height in DIPs, including the areas the insets cover"`
	Scale      float32         `json:"scale,omitempty" jsonschema:"Device pixels per DIP, up to 4; omit for the device's, or else to keep the current scale"`
	Top        float64         `json:"inset_top,omitempty" jsonschema:"DIPs covered at the top, as by a status bar or cutout"`
	Right      float64         `json:"inset_right,omitempty" jsonschema:"DIPs covered at the right"`
	Bottom     float64         `json:"inset_bottom,omitempty" jsonschema:"DIPs covered at the bottom, as by a home indicator, navigation bar or keyboard"`
	Left       float64         `json:"inset_left,omitempty" jsonschema:"DIPs covered at the left, as by a landscape cutout"`
	TextScale  float32         `json:"text_scale,omitempty" jsonschema:"How many times larger than usual the user's text is, 0.5 to 4; omit for the device's, or else to keep the current one"`
	Dark       *bool           `json:"dark,omitempty" jsonschema:"The system's appearance; omit to keep it"`
	Divisions  []rect          `json:"reserved_divisions,omitempty" jsonschema:"Where the screen divides, as a fold"`
	Occlusions []rect          `json:"reserved_occlusions,omitempty" jsonschema:"What the screen hides, as a camera in it"`
	Bar        string          `json:"vertical_bar,omitempty" jsonschema:"The side the system stands its bars on in a column: left or right"`
}

func (in viewportInput) validate() error {
	for _, v := range []float64{in.Top, in.Right, in.Bottom, in.Left} {
		if !finite(v) || v < 0 || v > maxDimension {
			return errors.New("insets must be finite DIPs from 0 through 4096")
		}
	}
	if in.TextScale != 0 && !(in.TextScale >= 0.5 && in.TextScale <= 4) {
		return errors.New("text_scale must be from 0.5 through 4")
	}
	if in.Bar != "" && in.Bar != "left" && in.Bar != "right" {
		return errors.New(`vertical_bar must be "left" or "right"`)
	}
	switch {
	case in.Device != "":
		if in.Width != 0 || in.Height != 0 || in.Top != 0 || in.Right != 0 || in.Bottom != 0 || in.Left != 0 {
			return errors.New("a device gives its own width, height and insets")
		}
	case len(in.States) > 0:
		return errors.New("states need a device")
	case in.Width <= 0 || in.Height <= 0:
		return errors.New("name a device, or give width and height")
	case in.Top+in.Bottom >= float64(in.Height) || in.Left+in.Right >= float64(in.Width):
		return errors.New("insets must leave room for content")
	}
	return nil
}

// geometry is the window in asks for, and its text scale, over the
// session's.
func (in viewportInput) geometry(x *session) (geometry, float32, error) {
	var g geometry
	textScale := x.textScale
	if in.Device != "" {
		d, p, err := deviceGeometry(in.Device, in.States, in.Scale)
		if err != nil {
			return g, 0, err
		}
		g, textScale = d, p.TextScale
	} else {
		g = geometry{width: float32(in.Width), height: float32(in.Height), scale: cmp.Or(in.Scale, x.geometry.scale)}
		g.screen.Insets = devices.Insets{Top: float32(in.Top), Right: float32(in.Right), Bottom: float32(in.Bottom), Left: float32(in.Left)}
	}
	divisions, err := rects(in.Divisions)
	if err != nil {
		return g, 0, err
	}
	occlusions, err := rects(in.Occlusions)
	if err != nil {
		return g, 0, err
	}
	// Given, they stand in for the device's.
	if in.Divisions != nil {
		g.screen.Divisions = divisions
	}
	if in.Occlusions != nil {
		g.screen.Occlusions = occlusions
	}
	g.screen.VerticalBar = cmp.Or(in.Bar, g.screen.VerticalBar)
	return g, cmp.Or(in.TextScale, textScale), nil
}

type viewportInfo struct {
	status
	ContentWidth  float32 `json:"content_width"`
	ContentHeight float32 `json:"content_height"`
	Scale         float32 `json:"scale"`
	Device        string  `json:"device,omitempty"`
}

func (s *service) registerTouchTools(server *mcp.Server) {
	const note = " Delivered as a touch screen finger, not a mouse: it pans scrollable content under it and has no hover. Requires a fresh observation; set inspect=true for resulting targets without a PNG, or screenshot=true to include a PNG."
	addTool(server, "mygo_tap", "Touch a finger down and up at an observation image pixel point without advancing time."+note, func(ctx context.Context, in clickRequest) (payload, error) {
		return s.operation(ctx, in.SessionID, in.validate, false, func(x *session) (payload, error) {
			cx, cy, err := pointTarget(x, in)
			if err != nil {
				return payload{}, err
			}
			x.shot = nil
			x.tester.FingerDown(ui.Point{X: cx, Y: cy})
			x.tester.FingerUp(ui.Point{X: cx, Y: cy})
			return finishAction(x, in.Inspect, in.Screenshot)
		})
	})
	addTool(server, "mygo_long_press", "Hold a finger down at an observation image pixel point for hold_ms of simulated time (default 600), then lift."+note, func(ctx context.Context, in longPressInput) (payload, error) {
		return s.operation(ctx, in.SessionID, in.validate, false, func(x *session) (payload, error) {
			cx, cy, err := pointTarget(x, in.clickRequest)
			if err != nil {
				return payload{}, err
			}
			x.shot = nil
			x.tester.FingerDown(ui.Point{X: cx, Y: cy})
			x.advance(time.Duration(holdMS(in.HoldMS, defaultLongPressMS)) * time.Millisecond)
			x.tester.FingerUp(ui.Point{X: cx, Y: cy})
			return finishAction(x, in.Inspect, in.Screenshot)
		})
	})
	addTool(server, "mygo_drag", "Put a finger down at x,y, move it to to_x,to_y over duration_ms of simulated time, rest for hold_ms, then lift or cancel. A drag that lifts while moving (hold_ms 0, duration_ms about 1-800) flings the content on; advance time to see it settle."+note, func(ctx context.Context, in dragInput) (payload, error) {
		return s.operation(ctx, in.SessionID, in.validate, false, func(x *session) (payload, error) {
			cx, cy, err := pointTarget(x, in.clickRequest)
			if err != nil {
				return payload{}, err
			}
			tx, ty, err := imagePoint(x, in.ToX, in.ToY)
			if err != nil {
				return payload{}, err
			}
			x.shot = nil
			x.tester.FingerDown(ui.Point{X: cx, Y: cy})
			step := time.Duration(in.DurationMS) * time.Millisecond / dragSteps
			for i := 1; i <= dragSteps; i++ {
				f := float32(i) / dragSteps
				x.advance(step)
				x.tester.FingerMove(ui.Point{X: cx + (tx-cx)*f, Y: cy + (ty-cy)*f})
			}
			x.advance(time.Duration(holdMS(in.HoldMS, 0)) * time.Millisecond)
			if in.Cancel {
				x.tester.FingerCancel()
			} else {
				x.tester.FingerUp(ui.Point{X: tx, Y: ty})
			}
			return finishAction(x, in.Inspect, in.Screenshot)
		})
	})
	addTool(server, "mygo_set_viewport", "Give a fixture's window a phone's screen (device, with states for bars and the keyboard; see mygo_devices), or a size and the DIPs the system bars, cutout and keyboard cover at each edge (safe-area insets); the view lays out inside them. Geometry, insets and reserved regions are set absolutely: omitted insets are 0. text_scale and dark change what the user's settings would. The system's bars and keyboard are not drawn, only the room they take. Invalidates the current observation; returns the new geometry, so inspect again.", func(ctx context.Context, in viewportInput) (payload, error) {
		return s.operation(ctx, in.SessionID, in.validate, true, func(x *session) (payload, error) {
			g, textScale, err := in.geometry(x)
			if err != nil {
				return payload{}, err
			}
			pixels, err := fixturePixels(g.width, g.height, g.scale)
			if err != nil {
				return payload{}, err
			}
			total := pixels
			for _, other := range s.sessions {
				if other != x {
					p, _ := fixturePixels(other.geometry.width, other.geometry.height, other.geometry.scale)
					total += p
				}
			}
			if total > maxTotalPixels {
				return payload{}, errors.New("total fixture pixel allocation exceeds limits")
			}
			if now := preferences(g, textScale); now != preferences(x.geometry, x.textScale) {
				x.tester.SetPreferences(now)
			}
			x.geometry, x.textScale = g, textScale
			g.apply(x.tester)
			if in.Dark != nil {
				x.tester.SetDark(*in.Dark)
			}
			return payload{metadata: viewportInfo{status: currentStatus(x, true), ContentWidth: g.width, ContentHeight: g.height, Scale: g.scale, Device: g.device}}, nil
		})
	})
}
