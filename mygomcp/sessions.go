// Package mygomcp serves explicitly registered, isolated MyGo headless fixtures over MCP.
package mygomcp

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"
	"unicode/utf8"

	"github.com/auron-labs/mygo/devices"
	"github.com/auron-labs/mygo/ui"
)

const (
	maxSessions    = 16
	maxDimension   = 4096
	maxPixels      = 4 * 1024 * 1024
	maxTotalPixels = 16 * 1024 * 1024
	queueSize      = 32
	maxTextBytes   = 64 * 1024
	maxPNGBytes    = 16 * 1024 * 1024
	maxAdvanceMS   = 1000
)

// Fixture constructs isolated state on the UI worker. Factory must return a
// nonblocking view. Cleanup runs once on that same worker after operations finish.
// A factory that fails or panics must clean up its own partially built resources.
type Fixture struct {
	Name          string
	Width, Height int
	Scale         float32 // Zero defaults to 1, or to the Device's.
	// Device names a phone of package devices in place of Width and Height:
	// the fixture takes its screen, with States covering it, its insets,
	// reserved regions, scale and text scale, and a finger for its pointer
	// (Preferences). It does not tell the view it is on a phone: Factory
	// builds the view a phone shows.
	Device  string
	States  []devices.State
	Factory func() (view func(), cleanup func(), err error)
}

type screenshot struct {
	id            string
	width, height int
	targets       []targetInfo
}

// simulatedEpoch is the simulated_time of a session before time is advanced.
var simulatedEpoch = time.Unix(1_000_000, 0)

func (x *session) advance(d time.Duration) {
	x.tester.Advance(d)
	x.elapsed += d
}

type session struct {
	id       string
	fixture  Fixture
	geometry geometry
	// textScale is the user's, 0 for the usual.
	textScale float32
	tester    *ui.Tester
	elapsed   time.Duration // simulated time asked for with advance; the frames that input runs are not counted
	cleanup   func()
	failed    error
	shot      *screenshot
	sequence  uint64
}

type command struct {
	ctx     context.Context //nolint:containedctx // Queued work retains the caller's cancellation until dispatch.
	session *session
	fn      func() (any, error)
	result  chan outcome
}

type outcome struct {
	value any
	err   error
}

type service struct {
	sessions []*session
	byID     map[string]*session // Immutable after startup.
	queue    chan command
	stop     <-chan struct{}
	done     chan struct{}
}

// validateFixtures validates the fixtures and returns a session for each, with
// its geometry.
func validateFixtures(fixtures []Fixture) ([]*session, error) {
	if len(fixtures) == 0 || len(fixtures) > maxSessions {
		return nil, errors.New("register between 1 and 16 fixtures")
	}
	var sessions []*session
	total := 0.0
	for i, f := range fixtures {
		if f.Factory == nil || f.Name == "" || !utf8.ValidString(f.Name) || len(f.Name) > 256 {
			return nil, fmt.Errorf("fixture %d: valid name and factory required", i)
		}
		x := &session{fixture: f}
		switch {
		case f.Device == "" && len(f.States) > 0:
			return nil, fmt.Errorf("fixture %d: states need a device", i)
		case f.Device == "":
			x.geometry = geometry{width: float32(f.Width), height: float32(f.Height), scale: cmp.Or(f.Scale, 1)}
		case f.Width != 0 || f.Height != 0:
			return nil, fmt.Errorf("fixture %d: a device gives its own width and height", i)
		default:
			g, p, err := deviceGeometry(f.Device, f.States, f.Scale)
			if err != nil {
				return nil, fmt.Errorf("fixture %d: %w", i, err)
			}
			x.geometry, x.textScale = g, p.TextScale
		}
		pixels, err := fixturePixels(x.geometry.width, x.geometry.height, x.geometry.scale)
		if err != nil {
			return nil, fmt.Errorf("fixture %d: %w", i, err)
		}
		total += pixels
		sessions = append(sessions, x)
	}
	if total > maxTotalPixels {
		return nil, errors.New("total fixture pixel allocation exceeds limits")
	}
	return sessions, nil
}

// fixturePixels validates a geometry and returns the pixels it allocates.
func fixturePixels(width32, height32, scale32 float32) (float64, error) {
	width, height, scale := float64(width32), float64(height32), float64(scale32)
	if width <= 0 || height <= 0 || width > maxDimension || height > maxDimension || !finite(scale) || scale <= 0 || scale > 4 {
		return 0, errors.New("invalid dimensions or scale")
	}
	w, h := math.Ceil(width*scale), math.Ceil(height*scale)
	// NewTester renders at scale 1 before SetScale; budget both geometries.
	pixels := math.Max(w*h, width*height)
	if width*scale < 1 || height*scale < 1 || w > maxDimension || h > maxDimension || pixels > maxPixels {
		return 0, errors.New("pixel allocation exceeds limits")
	}
	return pixels, nil
}

func newService(ctx context.Context, fixtures []Fixture) (*service, error) {
	sessions, err := validateFixtures(fixtures)
	if err != nil {
		return nil, fmt.Errorf("start worker: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("start worker: %w", err)
	}
	run := rand.Text()
	s := &service{byID: make(map[string]*session), queue: make(chan command, queueSize), stop: ctx.Done(), done: make(chan struct{})}
	for i, x := range sessions {
		x.id = fmt.Sprintf("%s-%d", run, i)
		s.sessions = append(s.sessions, x)
		s.byID[x.id] = x
	}
	ready := make(chan struct{})
	go s.work(ready)
	<-ready
	return s, nil
}

func protect(x *session, fn func() (any, error)) (r outcome) {
	defer func() {
		if p := recover(); p != nil {
			// Panic values may contain committed text; report the type, not the value.
			var pcs [1]uintptr
			n := runtime.Callers(3, pcs[:])
			frame, _ := runtime.CallersFrames(pcs[:n]).Next()
			r.err = fmt.Errorf("session failed after panic (%T at %s:%d, %s); restart harness", p, frame.File, frame.Line, frame.Function)
			if x != nil {
				x.failed = r.err
				x.shot = nil
			}
		}
	}()
	r.value, r.err = fn()
	return r
}

func (s *service) work(ready chan<- struct{}) {
	defer close(s.done)
	defer func() {
		for _, x := range s.sessions {
			if x.cleanup != nil {
				protect(x, func() (any, error) { x.cleanup(); return struct{}{}, nil })
			}
		}
	}()
	for _, x := range s.sessions {
		r := protect(x, func() (any, error) {
			view, cleanup, err := x.fixture.Factory()
			if err != nil {
				return nil, fmt.Errorf("fixture construction failed: %w", err)
			}
			x.cleanup = cleanup
			if view == nil {
				return nil, errors.New("fixture returned a nil view")
			}
			x.tester = ui.NewTesterWith(view, x.geometry.width, x.geometry.height, ui.TesterOptions{Now: simulatedEpoch, Preferences: preferences(x.geometry, x.textScale)})
			if x.geometry.device != "" {
				x.geometry.apply(x.tester)
			} else {
				x.tester.SetScale(x.geometry.scale)
			}
			x.tester.SetFocused(true)
			return struct{}{}, nil
		})
		x.failed = r.err
	}
	close(ready)
	for {
		select {
		case <-s.stop:
			return
		default:
		}
		select {
		case <-s.stop:
			return
		case c := <-s.queue:
			select {
			case <-s.stop:
				return
			default:
			}
			if err := c.ctx.Err(); err != nil {
				c.result <- outcome{err: err}
				continue
			}
			if c.session != nil && c.session.failed != nil {
				c.result <- outcome{err: c.session.failed}
				continue
			}
			c.result <- protect(c.session, c.fn)
		}
	}
}

func (s *service) call(ctx context.Context, id string, fn func(*session) (any, error)) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("queue operation: %w", err)
	}
	var x *session
	if id != "" {
		x = s.byID[id]
		if x == nil {
			return nil, errors.New("unknown session_id")
		}
	}
	select {
	case <-s.stop:
		return nil, errors.New("server shutting down")
	default:
	}
	c := command{ctx: ctx, session: x, fn: func() (any, error) { return fn(x) }, result: make(chan outcome, 1)}
	select {
	case s.queue <- c:
	default:
		return nil, errors.New("operation queue full")
	}
	select {
	case r := <-c.result:
		return r.value, r.err
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for operation: %w", ctx.Err())
	case <-s.stop:
		return nil, errors.New("server shutting down")
	}
}

func finite(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }
