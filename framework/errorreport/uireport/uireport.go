// Package uireport reports what makes an application's native UI (package
// ui) slow through errorreport: clicks, taps and keys whose result took
// long to show, and slow frames, each as a breadcrumb and, with
// errorreport's Tracing, a performance transaction. A slow frame's
// transaction has a span for each of its phases. Frames that stay slow
// are reported once every frameInterval, so a janky window neither
// spends the project's quota nor pushes the log's breadcrumbs out. Apps
// that do not import it link none of it.
package uireport

import (
	"log/slog"
	"time"

	"github.com/auron-labs/mygo/framework/errorreport"
	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/ui"
)

// Options are the thresholds above which interactions and frames are
// reported.
type Options struct {
	// SlowInteraction is how long an input's result may take to show:
	// 100 ms when zero.
	SlowInteraction time.Duration
	// SlowFrame is how long a frame may take: 50 ms when zero.
	SlowFrame time.Duration
}

// Install reports slow interactions and frames of every window. Call it
// after errorreport.Init and before the first window: without a DSN it
// installs nothing, and the windows follow no interactions.
func Install(options Options) {
	if !errorreport.Configured() {
		return
	}
	if options.SlowInteraction <= 0 {
		options.SlowInteraction = 100 * time.Millisecond
	}
	if options.SlowFrame <= 0 {
		options.SlowFrame = 50 * time.Millisecond
	}
	ui.OnSlowInteraction(options.SlowInteraction, interaction)
	ui.OnSlowFrame(options.SlowFrame, frame)
}

func interaction(i ui.Interaction) {
	name := i.Kind
	if !i.Key.IsZero() {
		name += " " + i.Key.Accelerator()
	}
	if i.Role != ui.RoleGroup {
		name += " " + platform.RoleName(i.Role)
	}
	data := map[string]any{"waited": i.Waited, "complete": i.Complete}
	errorreport.Breadcrumb("ui.interaction", "slow "+name+" took "+i.Latency.Round(time.Millisecond).String(), slog.LevelWarn, data)
	errorreport.Transaction("ui.action."+i.Kind, name, i.Start, i.Start.Add(i.Latency), nil, data)
}

// frameInterval is the least time between two slow frames reported.
const frameInterval = 10 * time.Second

// lastFrame is when the last slow frame reported started. The hook runs on
// the UI thread alone.
var lastFrame time.Time

func frame(f ui.FrameTiming) {
	if !lastFrame.IsZero() && f.Start.Sub(lastFrame) < frameInterval {
		return
	}
	lastFrame = f.Start
	errorreport.Breadcrumb("ui.frame", "slow frame took "+f.Total.Round(time.Millisecond).String(), slog.LevelInfo, map[string]any{"path": f.Path})
	spans := make([]errorreport.Span, 0, 4)
	at := f.Start
	for _, phase := range []struct {
		name string
		took time.Duration
	}{{"animate", f.Animate}, {"layout", f.Layout}, {"paint", f.Paint}, {"present", f.Present}} {
		spans = append(spans, errorreport.Span{Op: "ui.frame." + phase.name, Description: phase.name, Start: at, End: at.Add(phase.took)})
		at = at.Add(phase.took)
	}
	errorreport.Transaction("ui.frame", "frame", f.Start, f.Start.Add(f.Total), spans, map[string]any{"path": f.Path})
}
