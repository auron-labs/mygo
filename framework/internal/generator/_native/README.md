# __PROJECT_TITLE__

A native MyGo application with Onevra components and typed SQLite preferences.

Onevra is maintained in the framework module and uses its release version.
Import UI packages from `github.com/auron-labs/mygo/onevra/...`; see
[the Onevra guide](https://github.com/auron-labs/mygo/blob/main/onevra/README.md).

Requires Go 1.27.3 and the native libraries required by MyGo for your platform.

MyGo MCP is included as a pinned dependency.

```sh
go mod download
go tool framework dev
go tool framework doctor
go tool framework build
```

`go tool framework` runs the framework CLI pinned in `go.mod` (a globally
installed `framework` works too, but may differ in version). It delegates to
the pinned `go tool mygo`. You can also use
`go run .`, `go tool mygo dev`, and `go tool mygo build` directly.
No JavaScript runtime or frontend is required.

```sh
go test ./...
CGO_ENABLED=0 go test ./...
go tool mygo vet .
golangci-lint run
```

`.github/workflows/ci.yml` runs these on Linux and Windows for every push and
pull request, and fails when `go tool mygo generate` would change a file.

Toggle **Compact spacing**, choose units and a theme, close the window, and
reopen it. Preferences live in `__PROJECT_SLUG__/app.db`, under
`~/Library/Application Support` on macOS, `%AppData%` on Windows and
`$XDG_CONFIG_HOME` (usually `~/.config`) on Linux. On iOS and Android it is in
MyGo's directory for the app inside the sandbox. Run with `-data-dir DIR` on
desktop to use another directory.
Startup applies the migrations in `database/migrations` (add yours after
`00001`). `preferences.go` defines the typed settings: compact spacing, time
zone, units, theme, profile name, and last import folder. A save failure
keeps the window open with a visible error. The database is closed after
the native event loop stops. The shell remembers window bounds under `main`.
It opens after its first frame is drawn, with the close handler already installed.

Drop a folder on the import area, or choose one with **Choose folder...**, to
run a sample background job from `importjob.go` with a progress bar and a
**Cancel import** button. The last folder is remembered; **Start import** runs
it again. On phones, where MyGo's folder picker does not work on Android, the
drop zone and the remembered folder are hidden and **Choose files...** imports
files from the document picker instead; the picker's temporary copies are
removed when the import ends. The job service in `jobs/` runs
one job per name, recovers panics as job errors, and stops running jobs when
the app quits. Replace `sampleImport` with your own work.

`pdfreport/` writes report PDFs with text, tables, simple line charts and a page
header and footer, since a native window cannot be exported to PDF. It is pure Go.

## Flows: when a feature is done

A feature is done when a flow walks through it and passes. A flow is a Go test
that runs the app headless as a phone (an iPhone 17 unless told otherwise) and
drives it as a finger would, by the labels a person reads. `flow_test.go` has
one for the preferences; `go test ./...` runs them, and

```sh
go test -count=1 -run Flow .
```

runs them alone and writes the contact sheet again. Each `Screenshot` lands in
`flow-results/<device>/index.html`: look through it before a release.
`MYGO_FLOW_DEVICE="Pixel 9"` runs the flows as another phone. `flows.go`, built
only with the `flow` tag, is what they drive the app through; releases have none
of it.

A headless flow draws the app's view alone: the system's bars and keyboard
leave their room without being drawn, and no Swift or Kotlin code runs. Run the
same flows on a simulator or a device to see the real thing, as
[the automation guide](https://github.com/auron-labs/mygo/blob/main/docs/plugins/automation.md#flows)
shows.

## Inspect and interact through MCP

Start the headless UI harness instead of a desktop window:

```sh
go run . -mcp 127.0.0.1:8080
```

Connect an MCP client using Streamable HTTP to `http://127.0.0.1:8080/mcp`.
Ask it to list sessions, inspect the view, click **Toggle compact spacing**,
and capture a screenshot. The harness reuses the application's view and Onevra
theme with fresh in-memory state. It never loads or saves your preferences.
A second fixture shows the screen as on an iPhone 17, under its safe area, and
`mygo_set_viewport` gives either any phone of `mygo_devices`.
Stop it with Ctrl+C; restart it to reset the fixture.

The listener requires an explicit loopback IP and port. It has no authentication;
keep it local and use test state and services when extending `newFixtureView` in
`mcp.go`. Headless fixtures cannot control a running desktop window, OS dialogs,
or webviews. See the [MyGo MCP agent guide](https://github.com/auron-labs/mygo/blob/main/mygomcp/docs/AGENT_GUIDE.md)
for tool inputs and observation rules.

User-visible strings live in `locales/en.json`; views call the generated
`locales` functions, and `go tool mygo generate` (run by `go tool framework dev` and
`go tool framework build`) refreshes `locales/catalog_gen.go`. To add a language, copy
`en.json` to `<tag>.json` and translate it.

Signed updates are off until `mygo.json` has an `updates` section (public key and
release location); then the app checks once at launch and offers **Install
update** when a newer version exists. Keep the private signing key out of the
repository. `profiles/` keeps one SQLite file per named profile.

`go tool framework make feature NAME` adds a native view, store, migration and test.

On a phone the window is one scrolling page inside the system's bars. Run it
with `go tool framework dev -platform ios|android`; [the mobile guide](https://github.com/auron-labs/mygo/blob/main/docs/framework/mobile.md)
covers prerequisites, signing and publishing.

Set `SENTRY_DSN` to send unexpected errors and panics to Sentry; without it
nothing is initialised or sent. The home directory is replaced with `~` in
error text; on iOS and Android the app data directory becomes `<app data>`.
Phones have no environment, so compile the DSN into phone builds with
`MYGO_LDFLAGS`, as the mobile guide describes.

Extend the retained screen state and compose Onevra components in its view.
Keep disk and network work outside builders. Web/MCP adapter generation is
intended for the web starter.
