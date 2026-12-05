# MyGo application framework

These packages are the application framework of this fork of
[MyGo](../README.md), with a reference application
(`examples/framework-notes`), for building local-first desktop apps in Go. It
adds a predictable application layout, SQLite and GORM persistence, Goose
migrations, validation, explicit dependency injection, structured logging,
typed settings, OS secrets, outbound HTTP helpers, form state, generators,
[Onevra native UI packages](../onevra/README.md), and optional MCP tools without
replacing MyGo's runtime or IPC.

The included Notes app is the working reference. It persists notes in one
SQLite database, uses the same service from the desktop UI and MCP, and shuts
down its listener and storage in dependency order.

## Upgrading from v1

Update framework imports and any `go.mod` tool directives to
`github.com/auron-labs/mygo/framework`, then run `go mod tidy`. If your
release workflow injects a Sentry DSN with `MYGO_LDFLAGS`, update the package
path in that flag to `github.com/auron-labs/mygo/framework/errorreport`.

## Upgrading to MyGo 0.11

The framework now requires MyGo 0.11.1. Update `github.com/auron-labs/mygo`
and `mygo-runtime` together (apps run the CLI as `go tool mygo`), and check these changes in behavior:

- **Native UI keys.** Key a control before building it, with `c.Key(id)`.
  `.Key(id)` chained after something that already read the element's state,
  such as `components.Button`, `NumberInput`, `Calendar`, `ColorPicker`,
  `HoldToConfirm` or `Rating`, is logged by an app and panics in `ui.Tester`:

  ```go
  components.Button(c.Key(item.ID), "Open", components.ButtonSecondary)
  ```

- **Unfocused selections.** A `ui.List`, `ui.Table` or `ui.Outline` without the
  keyboard focus shows its chosen rows in gray. Row content that turns
  `AccentText` when chosen should follow MyGo's
  [migration guide](https://github.com/auron-labs/mygo/blob/v0.11.1/docs/ui/migration.md#v011).
- **Zoom on Windows.** Pages no longer zoom with Ctrl+wheel or Ctrl+Plus/Minus
  unless the window sets `Page: mygo.PageOptions{ZoomControl: true}`, as the web
  starter now does.
- **Plugins.** The `render`, `fetch`, `preferences`, `audio`, `camera` and
  `i18n` plugins changed behavior; see the breaking changes in the
  [MyGo 0.11.0 release notes](https://github.com/egoist/mygo/releases/tag/v0.11.0).

New projects include the two additions below; native starters bind no methods,
so they need only the first. Existing applications add them by hand.

**Crash log.** MyGo writes the panic that ends a packaged app to `crash.log` in
`mygo.PathLogs`, which is often not the directory package `logging` writes to:
it differs on Linux and Windows, and on macOS when the app's name differs from
the name given to `datadir`. Point it there before `mygo.App.Run`, so support
bundles include it. The directory must exist, or MyGo writes no crash log:

```go
// Web applications, after mygo.App.SetName.
if paths, err := profile.Resolve(""); err == nil && os.MkdirAll(paths.LogDirectory, 0o700) == nil {
	mygo.App.SetPath(mygo.PathLogs, paths.LogDirectory)
}

// Native applications, after logging.New has created logDir.
mygo.App.SetPath(mygo.PathLogs, logDir)
```

**Panics in bound methods.** MyGo turns them into call errors, so
`errorreport` does not see them. Register a middleware before `mygo.App.Run`:

```go
func reportCallPanics(ctx context.Context, call mygo.CallInfo, next func(context.Context) (any, error)) (any, error) {
	defer errorreport.RecoverAndRepanicWithTags(call.Method, "ipc")
	return next(ctx)
}

// Before mygo.App.Run.
mygo.Intercept(reportCallPanics)
```

## Requirements

- Go 1.27.3 or newer
- Bun 1.4.2 (web projects only)
- Git
- The native libraries required by MyGo on your operating system

The manifests pin MyGo 0.11.1 and the frontend toolchain. Run
`framework doctor` inside a generated project to check the local MyGo build
requirements.

## Create and run an app

Install the CLI. Ensure Go's binary directory is on your `PATH`.

```sh
go install github.com/auron-labs/mygo/framework/cmd/framework@latest
framework --version
```

From a checkout of this repository, `go install ./framework/cmd/framework`
installs the CLI as it is there.

Create the app from the directory that should contain it:

```sh
cd /path/to/projects
framework new my-notes
cd my-notes
bun install --frozen-lockfile
go tool framework doctor
go tool framework dev
```

Generated projects pin the framework CLI as a Go tool in `go.mod`, so inside a
project run `go tool framework …`. The global `framework` install is only
needed for `framework new`. (`go tool framework` needs the framework module
resolved, for example by `go mod tidy`.)

The last command opens the Notes desktop app with MyGo's normal live-reload
workflow. Add a note, quit the app, and start it again to see the persisted
note.

The native starter sets `ios.minimumSystemVersion` 17.0 and `android.minSdk`
26, the web starter carries MyGo's commented phone settings, and web projects
get `dev:ios` and `dev:android` scripts. They are always generated: they do
nothing on desktop builds, and a flag would leave projects that later want
phones adding the settings by hand.

## Native Go UI

Onevra is maintained in this module under `onevra/`, alongside `mygomcp`.
Import its components, themes, shells, and icons directly in any MyGo app; see
[installation and migration](../onevra/README.md).

Create a native starter with Onevra components and persisted preferences:

```sh
framework new my-native-app --native
cd my-native-app
go mod download
go tool framework dev
```

Add `--shell sidebar` for a variant on Onevra's sidebar shell, with page
routing, a footer and an icon rail in narrow windows. Both native starters
include a tray, optional close-to-tray, hidden login launches, deterministic
notification routing, and synchronous bounded shutdown through the public
`lifecycle` package.

Native projects use the pinned Go MyGo tool for development, diagnostics, and
packaging. They also include [MyGo MCP](../mygomcp/README.md)
for headless UI inspection, interaction, and screenshots. Start the harness with
`go run . -mcp 127.0.0.1:8080` and connect an MCP client to
`http://127.0.0.1:8080/mcp` using Streamable HTTP.

See the [native guide](../docs/framework/native.md) for reactive state, persistence,
translations, signed updates, profiles, folder import, PDF reports, large
lists, platform support, testing, and using framework packages in another
application. In a native project `framework make feature NAME` writes a native
view, store, migration and test instead.

## Report errors

Set `SENTRY_DSN` to send unexpected Go errors, panics and (in the web starter)
uncaught frontend errors to Sentry. With no DSN nothing is initialised or sent.
See [Reporting errors](../docs/framework/native.md#reporting-errors).

## Add the first feature

From the generated project root, create a complete vertical slice:

```sh
framework make feature Bookmark
bun run generate
```

The first command creates the model, request, service, provider, and Goose
migration. It also refreshes framework-owned adapters. The second command
refreshes MyGo's TypeScript client in `src/mygo.ts`.

Edit the generated service method and frontend for the feature, then verify the
owned files and builds:

```sh
framework generate --check
go test ./...
bun run test:web
framework build
```

Never edit files with a generated-code header. After changing an exposed method
signature or a `framework:` annotation, run `framework generate` and then
`bun run generate`. Ordinary method-body changes use MyGo's normal rebuild
flow.

## Common commands

| Command | Purpose |
| --- | --- |
| `framework dev` | Start MyGo development; generate adapters first for web projects |
| `framework build` | Build with MyGo; generate adapters first for web projects |
| `framework devices` | List the devices MyGo can run on |
| `framework doctor` | Run the pinned MyGo doctor; check adapters first for web projects |
| `framework publish` | Upload a mobile build to its store; generate adapters first for web projects |
| `framework generate` | Refresh framework-owned Go adapters and registrations |
| `framework generate --check` | Fail if committed generated files are stale |
| `framework make feature NAME` | Create a complete feature and regenerate adapters |
| `framework make migration NAME` | Create the next numbered Goose migration |
| `go run ./cmd/appctl db status` | Inspect migrations while the desktop app is closed |
| `go run ./cmd/appctl db up` | Apply pending migrations while the desktop app is closed |
| `go run ./cmd/appctl db backup FILE` | Write a consistent copy of the database; safe while the app runs |
| `go run ./cmd/appctl db restore FILE` | Replace the database with a backup while the desktop app is closed |
| `go run ./cmd/appctl support-bundle FILE` | Write versions, migration status and logs to a zip for a bug report |

MyGo flags pass through `framework dev`, `framework build`, `framework devices`,
`framework doctor`, and `framework publish`. Use each command's `--help` output
for the pinned MyGo options.

## Learn the framework

- [Capability recipes](../docs/framework/recipes.md) show settings, secrets, HTTP, forms,
  migrations, MCP exposure, runtime defaults, and the verification commands.
- [Native applications](../docs/framework/native.md) cover the native Go UI starter.
- [Phones and tablets](../docs/framework/mobile.md) cover prerequisites, devices, building,
  signing and publishing on iOS and Android.

The framework intentionally has no Goravel dependency, mandatory UI server,
global service facade, automatic database repair, plaintext secret fallback, or
second file watcher.

## Development

See [development and releases](../docs/framework/development.md) for mise setup, repository
hooks, checks, builds, and the release-please workflow.

## License

[MIT](LICENSE).
