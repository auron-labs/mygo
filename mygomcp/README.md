# MyGo MCP

Give an MCP client a way to inspect, click, type into, and capture screenshots of
your MyGo views. Register isolated headless fixtures that reuse your application's
views and handlers, then exercise them without opening a desktop window.

MyGo MCP is an opt-in Go library. Importing it starts nothing, and it does not
discover or control running desktop applications.

## Install

Requires **Go 1.27.3 or later** and a client that supports MCP Streamable HTTP.
Linux headless operation requires neither a desktop session nor CGO.

It drives views of the same module's `ui` package through its public
`ui.Tester`, without reflection or unsafe access.

From your application's Go module:

```sh
go get github.com/auron-labs/mygo@latest
```

MyGo MCP is the `mygomcp` package of the `github.com/auron-labs/mygo`
module and is versioned with it. See [releases](https://github.com/auron-labs/mygo/releases)
for version history; pin a specific tag in `go get` when you need reproducible setup.
If accessing a private copy, configure Git authentication and include
`github.com/auron-labs/mygo` in your existing `GOPRIVATE` setting first.

## Start a harness

Create a separate development entry point, such as `cmd/harness/main.go`.
This complete example exposes an editable field and a button:

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"

    mygomcp "github.com/auron-labs/mygo/mygomcp"
    "github.com/auron-labs/mygo/ui"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
    defer stop()

    fixture := mygomcp.Fixture{
        Name: "Greeting", Width: 800, Height: 600,
        Factory: func() (func(), func(), error) {
            name, greeting := ui.NewSignal(""), ui.NewSignal("")
            view := func() {
                ui.Column().Children(func() {
                    ui.TextInput(name).Label("Name")
                    ui.Button("Greet").OnClick(func() { greeting.Set("Hello, " + name.Peek()) })
                    ui.Textf("%s", greeting)
                })
            }
            return view, nil, nil
        },
    }
    if err := mygomcp.Run(ctx, "127.0.0.1:8080", []mygomcp.Fixture{fixture}); err != nil {
        log.Fatal(err)
    }
}
```

Run it from your module root:

```sh
go run ./cmd/harness
```

Configure your MCP client to connect using **Streamable HTTP** to
`http://127.0.0.1:8080/mcp`. Run the client on the same machine as the harness.
Stop the harness with Ctrl+C.

In an existing application, replace the example view with your real view and
construct independent seeded state inside `Factory`. Return its cleanup function
alongside the view when needed. Keep the harness outside the normal application
entry point, and keep mutable state separate from desktop windows.

## Use it

Ask your connected agent to list fixtures, inspect the Greeting fixture, focus
the Name field, type a name, click Greet, and verify the greeting in a screenshot.
The tools support:

- **Discovery and inspection:** `mygo_sessions`, `mygo_inspect`, `mygo_screenshot`, `mygo_access`.
- **Interaction:** `mygo_click_label`, `mygo_click`, `mygo_type`, `mygo_key`, `mygo_scroll`.
- **Touch and phone layout:** `mygo_tap`, `mygo_long_press`, `mygo_drag`, `mygo_set_viewport`, `mygo_devices`.
- **Simulated time:** `mygo_advance`, `mygo_wait_text`.

Screenshots contain PNG images. Label clicks use exact text or explicit MyGo
labels; coordinate clicks use image pixels. Actions invalidate the current
observation, so inspect again before targeting another action, or request
`inspect: true` with the action for resulting targets and a fresh observation ID.
Use `screenshot: true` when you also need an image.

Give your agent the [agent guide](docs/AGENT_GUIDE.md) for tool inputs, a working
loop, observation rules, error recovery, timing, and integration details.

## Configuration and limits

`Run` takes a context, an explicit loopback IP and port, and 1–16 fixtures.
Use a different port for each harness; `[::1]:8080` also works. Fixture dimensions
are in DIPs, and `Scale` defaults to 1. Geometry starts as given and changes only through `mygo_set_viewport`.

A fixture can name a phone of package `devices` in place of `Width` and
`Height`, for its screen, safe area, scale, text scale and a finger for the
pointer:

```go
mygomcp.Fixture{Name: "Greeting (phone)", Device: "iPhone 17", Factory: factory}
```

`States` cover it with a navigation bar, a bar of tabs or the keyboard, where
the profile knows them. The fixture does not tell your view it is on a phone:
have `Factory` build the view a phone shows. The system's bars and keyboard
are not drawn, only the room they take.
Cancel the context to stop the server and run fixture cleanup.

The endpoint has no authentication. Local processes can invoke your fixtures'
ordinary handlers, so use test data and test services. Keep it on loopback and
do not expose it through a proxy or public port forward.

Headless views cannot exercise OS dialogs, system webviews, desktop focus, or
other native window behavior. Screenshots use software rendering. Views requiring
platform services need explicit adaptation in the harness.

## Troubleshooting

- **Connection fails:** start the harness first, check its address and port, and
  select Streamable HTTP in your client. This package does not provide a stdio server.
- **Listener rejected:** use an explicit loopback IP, such as `127.0.0.1`, rather
  than `localhost`, a wildcard, or a non-loopback address.
- **Stale observation:** inspect again and use the new observation ID. A reconnect
  preserves fixture state; restart the harness for a fresh run.
- **Text does not change:** focus the editable field before typing and verify the
  next observation. Successful delivery does not prove a handler accepted input.
- **Delayed UI stays unchanged:** use `mygo_wait_text` or `mygo_advance` for tester
  timers. Wall-clock sleeps do not advance simulated time.

## Development

From the repository root:

```sh
go test ./mygomcp/...
go run ./mygomcp/examples/headless -listen 127.0.0.1:8080  # the included demo
```

## Not supported

`plugins/automation` is out of scope. It drives a real, running app on a
simulator or device from another process, where this package drives isolated
headless fixtures registered in the harness. Use `mygo-automation` directly to
check a running phone build.

No live-window discovery/control, OS automation, desktop permissions, OS menus or
dialogs, actual window focus, system webviews or mixed native/webview rendering.
Opening a desktop window does not register another fixture. Headless screenshots
are software-rendered and do not claim GPU framebuffer/font/environment parity.
No role/CSS selectors, assertions, recordings, arbitrary evaluation, shell tools,
remote fixture mutation/reset, launcher/stdio bridge, public hosting or automatic
project rewriting. Views requiring live platform services need explicit harness
adaptation or remain unsupported. The old fork PR is neither a dependency nor a
prerequisite and is not modified by this package.
