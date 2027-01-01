# Rendering

MyGo draws on the GPU with Metal on macOS and iOS, with Direct3D 11 on
Windows (or WARP, Windows' software renderer, where no GPU driver works),
with Vulkan on Linux, with OpenGL on Android, and with WebGL 2 in
[browsers](browsers.md), using the same shaders as Android. Rounded
rectangles, borders, gradients and shadows are computed analytically in
shaders from the distance to their edges so they stay sharp at any scale,
and text renders from glyph atlases that upload only new glyphs.

## GPU and CPU renderers

Every window draws on the GPU when available. On Linux, the first native
UI window loads Vulkan's driver (Mesa takes roughly 50 MB of resident
memory), on another thread so the window shows without waiting, and
hands its frames to GTK as DMA-BUFs, which GTK composites, or the
compositor shows, without a copy. Where Vulkan has no GPU device — such
as virtual machines without one, or WSL — Linux draws with the CPU
renderer (`internal/raster`), which redraws only damaged regions across
multiple cores and hands those dirty rectangles to the compositor; Mesa's
lavapipe, which runs Vulkan on the CPU, is never used then, as it is
slower than the CPU renderer.

Environment variables:

- `MYGO_GPU=0` forces the CPU renderer on every platform.
- `MYGO_PARTIAL=0` draws every frame whole instead of redrawing only
  damaged rectangles.
- `MYGO_GPU=1` on Linux takes Vulkan even on a software driver
  (lavapipe).
- `MYGO_GPU_DEVICE` on Linux picks one of several GPUs, by its index in
  Vulkan's order or by part of its name; otherwise native UI draws on the
  first GPU in Vulkan's order, the one GTK composites with. To move both
  to another GPU, set Mesa's `MESA_VK_DEVICE_SELECT` (or `DRI_PRIME`)
  instead: a GPU other than GTK's has every frame cross between the two.

## Partial updates and idle windows

Each frame builds a retained `scene.Scene`: clean subtrees copy their
previous ops (`Reused`), subtrees moved by whole device pixels copy and
translate their ops (`Moved`), and `scene.Differ` computes damage
rectangles so both GPU and CPU renderers redraw only what changed.

A window draws a frame only when something marks it dirty: user input,
signal updates, `Context.Post`, `Context.After`, active transitions or
`Painter.AnimationFrame`. An idle window draws nothing.

While animating on macOS, a window keeps three drawables so a 120 Hz
display does not stall waiting on a buffer (roughly 4 bytes per pixel
while animating, released when idle).

To inspect per-frame work (nodes painted, reused, moved, shaped and
bindings run), open the [inspector](inspector.md#performance-and-issues)'s
**Performance** tab or read `Tester.Stats()` in tests.

On Windows, set `MYGO_ATLAS_LOG=1` to log, for each frame drawn on the
GPU, the generations of the glyph atlases the frame was painted with and
those uploaded with it. A line ending in "repacked since painted" is a frame
whose text draws from the wrong places in the atlas:

```
mygo: atlases: renderer 0xc000123400, 2160x1350 at scale 1.5, painted with generations [3 5], uploading [3 6]: repacked since painted
```

Set `MYGO_FRAME_STATS=1` to log each frame that takes longer than 8 ms, or
`MYGO_FRAME_STATS=4` for another threshold in milliseconds (`all` logs
every frame). Each line tells how long the frame's animation (frame loops,
transitions and drawings painted again), layout, painting and presenting
took, how many nodes it measured, laid out, shaped, painted, reused and
moved, whether it was drawn on the GPU (with the GPU renderer's batches)
or on the CPU, how many bindings ran since the frame before, what the
process allocated and how many texts it laid out meanwhile, and whether
the garbage collector ran:

```
mygo: frame 412 took 17.3 ms: animation 0.2, layout 1.2 (3 measured, 2 arranged, 1 shaped), paint 0.8 (4 painted, 12 reused, 0 moved), present 14.4 (drawn on the GPU: …), other 0.7; 2 bindings ran since the frame before; meanwhile the process made 2312 allocations, 171.0 KB, 1 text layouts; GC: 1 cycles ended
```

Allocations and the collector are the whole process's, other goroutines'
included. Reading them stops the world for a moment, which only frames
measured while the variable is set do; unset, frames measure nothing.
Frames that follow each other wait for the display's next refresh, and
present may wait for it too; to see how fast frames could come, set
`MYGO_UNCAPPED=1` as well ([Frame pacing](#frame-pacing)).

To report slow frames from an app in the field, register a hook:

```go
ui.OnSlowFrame(50*time.Millisecond, func(f ui.FrameTiming) {
	go report(f) // f.Total, f.Animate, f.Layout, f.Paint, f.Present, f.Path
})
```

It runs on the UI thread after any window's frame that took at least the
threshold, with or without `MYGO_FRAME_STATS`, and measures only the time of
each phase. A later call replaces the hook, and `nil` removes it. Frames of
`ui.Render` and `ui.Recorder` are not reported. `f.Animate` is what runs before
layout: the functions of `ui.OnFrame`, and animations and transitions moving. A
frame they made slow is reported even when they changed nothing to draw.

Work that can wait until a change is on screen, as checking a document for
errors, keeps the frame showing the change fast if it runs after that frame:

```go
doc.Set(edited)
ui.AfterPresent(func() { problems.Set(check(doc.Get())) })
```

`ui.AfterPresent` runs its function once on the UI thread, after the window
presented the frame being made or else the next, or soon where nothing changed
and no frame is to come. It asks for no frame of its own; what the function
changes shows in a frame after. A `ui.Tester` runs it in its frames.

A frame can be fast while the user still waits: a view that fills in when a
fetch lands, or a change marked for a frame nobody asked for, which shows only
when a later frame draws it. To report those, register a hook for interactions:

```go
ui.OnSlowInteraction(100*time.Millisecond, func(i ui.Interaction) {
	go report(i) // i.Kind, i.Role, i.Key, i.Latency, i.Waited, i.Complete
})
```

It runs on the UI thread after any click, tap or key an element acted on whose
result took at least the threshold to show. The time runs from the input to the
end of the frame that showed its result. It covers the `ui.NewAsync` fetches the
input started, and work held with `Context.HoldInteraction`:

```go
ctx := ui.Current()
release := ctx.HoldInteraction()
go func() {
	result := load()
	ctx.Post(func() { shown.Set(result) })
	release()
}()
```

Goroutines a handler starts without holding the interaction are not waited for,
and a change that marks nothing for a frame, as a drawing that reads a plain
variable, is not seen. A fetch some timer starts while an interaction waits is
counted with it. An
interaction that another input replaces, or that waits more than 30 seconds, is
reported with `Complete` false. The text of elements and keys that type are
never reported.

## Headless and video rendering

- `ui.Render(view, width, height, scale)` mounts a view, renders one frame
  on the CPU and returns an `*image.RGBA`. The view uses the signals'
  graph, so call it where the windows' views run: on the main thread once
  a window shows.
- `ui.RenderDraw(width, height, scale, func(p *ui.Painter, r ui.Rect))`
  draws with a function, as `Element.Draw` does, on the CPU, and returns
  an `*image.RGBA`. It has no view, no signals and its own text system,
  so it runs on any goroutine, several at a time, while windows draw:
  frames sent to a video output from the same function a window's
  element draws with. The function takes what it draws as values, not
  from signals the windows write.
- `ui.NewRecorder(view, ui.RecorderOptions{...})` drives a retained view
  frame by frame at explicit timestamps for offscreen GPU or CPU video
  encoding (used by `plugins/render`). Recorders share the signals'
  graph with the windows: while a window of package `ui` shows, a
  Recorder on another goroutine builds its frames on the main thread,
  between the window's, and its caller draws them where it runs.

## Frame pacing

Continuous frames, such as transitions or `Painter.AnimationFrame`, pace
to the display's refresh rate (for example, 120 fps on a 120 Hz display).
Set `MYGO_UNCAPPED=1` to present frames without waiting for display sync,
to measure frame headroom or minimize latency. Uncapped frames draw only
while something animates or requests frames; idle windows still draw
nothing. With `MYGO_FRAME_STATS` set too, MyGo logs how many frames came
each second, and each frame logged says uncapped:

```
mygo: 2481 frames a second, uncapped: 0.40 ms a frame
```

| Platform | Uncapped (`MYGO_UNCAPPED=1`) |
|---|---|
| Windows | Uses an HWND swap chain with tearing where supported (`DXGI_FEATURE_PRESENT_ALLOW_TEARING`) instead of the default DirectComposition swap chain, and presents with sync interval 0 (falling back to paced presentation while the window is resizing so DWM does not stall). |
| macOS | Disables `CAMetalLayer.displaySyncEnabled` and schedules the next frame on the next run-loop pass; the window server still composites once per refresh without tearing. |
| Linux | Ignored: GTK 4's frame clock paces frames to the compositor. |
| Browsers | Ignored: `requestAnimationFrame` always paces to the display. |

In [`plugins/game`](../plugins/game.md), `game.View` keeps its fixed
simulation step independent of the display or uncapped frame rate.
