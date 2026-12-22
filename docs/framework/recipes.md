# Capability recipes

These task guides use the reference application in `examples/framework-notes`.
Run the Go commands from that directory. Framework packages are imported from
`github.com/auron-labs/mygo/framework`; application packages start with the
`module` value from `go.mod`. After importing a framework package for the first
time, run `go mod tidy` to add its dependencies.

The generated starter already demonstrates a complete Notes feature. Start with
that code when a recipe needs bootstrap registration, validation, or a database
transaction.

## Add a complete feature

Use the feature scaffold when the feature owns a model and migration:

```sh
framework make feature Bookmark
bun run generate
```

The command creates these hand-written files and refreshes the four
framework-owned Go files:

```text
app/models/bookmark.go
app/requests/bookmark.go
app/services/bookmark.go
app/bootstrap/bookmark.go
database/migrations/<sequence>_create_bookmark_records.sql
```

Implement the service and frontend without editing generated files. If an
exposed method signature or annotation changes, refresh both generator layers:

```sh
framework generate
bun run generate
framework generate --check
```

Method-body-only edits do not need `framework generate`.

In a native project (one with `mygo.json`) the same command writes
`bookmark.go`, `bookmark_test.go` and a migration instead, and there is nothing
to regenerate; see [Adding a feature](native.md#adding-a-feature).

## Report errors to Sentry

Set `SENTRY_DSN` in the environment the app is launched from:

```sh
SENTRY_DSN=https://<key>@<host>/<project> framework dev
```

Without it the Go and browser SDKs stay uninitialised and send nothing. The Go
side initialises in `main` with `errorreport.Init`; `logging.ReportUnexpected`,
failed and panicked `jobs` and startup failures report through
`errorreport.Capture`. The page asks the bound `ErrorReporting.dsn()` service
for the DSN at startup, so no DSN is compiled into the frontend.
`errorreport.RecoverAndRepanic` flushes a panic event itself before re-panicking,
so one deferred call is enough in `main` or in a goroutine; use
`errorreport.RecoverAndRepanicWithTags` where the operation and component are
not `main` and `runtime`. Normal exits still need `errorreport.Flush()` for
ordinary captured errors: call it before any new exit path.

A packaged build has no launch environment: compile the DSN in with
`MYGO_LDFLAGS="-X github.com/auron-labs/mygo/framework/errorreport.buildDSN=<dsn>"`.
A build with a compiled-in DSN always reports to it, whatever `SENTRY_DSN`
says; `mise run build` compiles in the `SENTRY_DSN` it is run with. Errors,
and panics with any value, are sent with stack traces. Call `errorreport.SetEnabled(false)` when the
user turns reporting off; `errorreport.Configured()` tells a settings screen
whether there is anything to turn off.

Loggers made with `logging.Open` or `logging.New` feed the reports too: records
at info and above become breadcrumbs, shown before the next error, and records
at error level are reported, their `error` attribute as the exception and their
`operation` and `component` attributes as tags. The log's redaction applies,
and home paths are shortened as in errors. `logging.ReportUnexpected` already
reports its error, so its record is not sent a second time.

Pass `errorreport.Tracing(rate)` to `Init` for performance data. The native
starters do, and call `uireport.Install` (package
`framework/errorreport/uireport`) before the first window. It sends a
transaction for each click, tap or key whose result took over 100 ms to show
(`ui.OnSlowInteraction`), and for a frame over 50 ms (`ui.OnSlowFrame`) at most
once every 10 seconds, with a span for each phase of the frame. Both are sent
whatever the rate, with a breadcrumb each.
`errorreport.Startup` records the time from launch to the first window, and
`errorreport.StartSpan` times your own work, nested under the transaction in
its context or as a transaction of its own:

```go
ctx, finish := errorreport.StartSpan(ctx, "import.run", "import notes")
err := importNotes(ctx)
finish(err)
```

sentry-go dropped its profiler in 0.31, so no profiles are sent. The frame spans
show where the time of a slow frame went.

## Save a typed setting

Define keys once and register them with one `settings.Values` instance. The
SQLite store borrows the application's existing `database.SQL` pool; it does
not own or close that pool.

For example, add `app/bootstrap/settings.go`:

```go
package bootstrap

import (
	"fmt"

	"github.com/auron-labs/mygo/framework/database"
	"github.com/auron-labs/mygo/framework/settings"
	settingssqlite "github.com/auron-labs/mygo/framework/settings/sqlite"

	"github.com/samber/do/v2"
)

var noteSortOrder = settings.NewKey("notes.sort_order", "oldest", func(value string) error {
	if value != "oldest" && value != "newest" {
		return fmt.Errorf("sort order must be oldest or newest")
	}
	return nil
})

func provideSettings(injector do.Injector) (*settings.Values, error) {
	database, err := do.Invoke[*database.Database](injector)
	if err != nil {
		return nil, fmt.Errorf("resolve database for settings: %w", err)
	}
	store, err := settingssqlite.New(database.SQL)
	if err != nil {
		return nil, err
	}
	return settings.New(store, noteSortOrder)
}
```

Register `provideSettings` in `app/bootstrap.New` next to the database provider.
Resolve it from `resolveRequired` if startup must fail when its definitions are
invalid. Inject `*settings.Values` into the service that owns the preference,
then save and read it with the request context:

```go
if err := settings.Set(ctx, values, noteSortOrder, "newest"); err != nil {
	return fmt.Errorf("save note sort order: %w", err)
}

sortOrder, err := settings.Get(ctx, values, noteSortOrder)
if err != nil {
	return fmt.Errorf("read note sort order: %w", err)
}
```

The embedded `00002_create_mygo_framework_settings.sql` migration owns the
table. Do not create it with GORM `AutoMigrate`. Missing values return the key's
declared default; invalid stored JSON returns an error.

To let a command-line flag or environment variable override a stored value,
map it explicitly. The framework intentionally does not discover flag or
environment names: the application owns that mapping, parses environment text
into the key's type, and only turns values that were actually set into
overrides. `settings.NewOverride` validates through the typed key, flags beat
environment values, environment values beat storage, and storage beats the
default:

```go
var flags, environment []settings.Override
// Record sortOrderFlagSet with flag.Visit after flag.Parse.
if sortOrderFlagSet {
	override, err := settings.NewOverride(noteSortOrder, *sortOrderFlag)
	if err != nil {
		return fmt.Errorf("invalid sort order flag: %w", err)
	}
	flags = append(flags, override)
}
if value, set := os.LookupEnv("APP_NOTE_SORT_ORDER"); set {
	override, err := settings.NewOverride(noteSortOrder, value)
	if err != nil {
		return fmt.Errorf("invalid APP_NOTE_SORT_ORDER: %w", err)
	}
	environment = append(environment, override)
}
overlaid, err := settings.NewOverlay(store, flags, environment)
if err != nil {
	return err
}
values, err := settings.New(overlaid, noteSortOrder)
```

Overrides are never saved: `Set` and `Delete` still change the stored value,
but the override wins while it is in force.

To keep settings in their own file rather than the application database, use
`settingsbbolt.Open(path)` from `github.com/auron-labs/mygo/framework/settings/bbolt` as the store and
close it on shutdown. It fails after one second if another process holds the
file.

For a human-readable preferences file, use `settingsjsonfile.New(path)` from
`github.com/auron-labs/mygo/framework/settings/jsonfile`. It keeps one JSON
object in the file, preserves keys it does not know, writes owner-only files,
and replaces the file atomically instead of writing it in place. There is no
interprocess lock or transaction: sequential writers share the file because
every write re-reads it, while overlapping writers are last-complete-rename-wins
and one update can be lost. Rename atomicity is strongest on Unix-like systems
and is not promised equally on every non-Unix or wasm filesystem; browser-hosted
wasm also needs a host filesystem. A malformed hand edit blocks the store until
repaired rather than being silently discarded. Applications needing coordinated
multi-writer transactions should use the SQLite store.

## Read an OS-protected secret

Create the MyGo secret adapter after desktop startup. Use a stable application
and environment namespace, then inject the `secrets.SecretStore` interface into
the service that needs it:

```go
store, err := mygosecrets.New(profile.Name, "development")
if err != nil {
	return fmt.Errorf("create secret store: %w", err)
}

token, err := store.Get(ctx, "sync-token")
if errors.Is(err, secrets.ErrNotFound) {
	return errors.New("configure the sync token first")
}
if err != nil {
	return fmt.Errorf("read sync token: %w", err)
}
```

The snippet needs these imports:

```go
import (
	"errors"
	"fmt"

	"github.com/auron-labs/mygo/examples/framework-notes/app/profile"
	"github.com/auron-labs/mygo/framework/secrets"
	mygosecrets "github.com/auron-labs/mygo/framework/secrets/mygo"
)
```

Use `store.Set` to provision the value and `store.Delete` to remove it. The
adapter never falls back to plaintext. Where the platform has no credential
store, such as Linux without a Secret Service on the session bus, calls fail
with an error for which `errors.Is(err, errors.ErrUnsupported)` holds; keep the
secret elsewhere or ask for it each time. Keep the in-memory adapter for tests
and handle a locked credential store as an operational error. Do not assume MyGo's OS secret API works from the GUI-independent
`appctl` process.

## Call an HTTP JSON API

Construct one configured client in bootstrap and inject it into services. Every
request receives the caller's context and an operation name for safe metrics:

```go
client, err := httpclient.New(httpclient.Options{
	BaseURL: "https://api.example.com",
	Timeout: 10 * time.Second,
	Logger:  logger,
})
if err != nil {
	return fmt.Errorf("create catalog client: %w", err)
}

var result struct {
	Name string `json:"name"`
}
_, err = client.Request(ctx, "catalog.get").
	SetResult(&result).
	Get("/items/42")
if err != nil {
	return fmt.Errorf("get catalog item: %w", err)
}
```

Add these imports:

```go
import (
	"fmt"
	"time"

	"github.com/auron-labs/mygo/framework/httpclient"
)
```

The default timeout is 30 seconds and retries are off. Enable bounded retries
only with `RetryOptions`. Reads may retry; writes remain single-attempt unless
`Writes` is explicitly true. Do not log authorization headers or response
bodies.

### Conditional polling and rate limits

Send a cached validator with `ConditionalRequest`. A `304 Not Modified` is not
an error: the call returns a nil error and `httpclient.NotModified(response)`
is true, so keep using your cached body. On a `200`, store
`httpclient.ValidatorFrom(response)` for next time.

```go
response, err := client.ConditionalRequest(ctx, "releases.latest", cached.Validator).
	SetResult(&release).
	Get("/repos/example/app/releases/latest")
var limited *httpclient.ResponseError
switch {
case errors.As(err, &limited):
	// Back off until limited.RetryAfter has passed or limited.RateLimit.Reset.
	return limited.RetryAfter, err
case err != nil:
	return 0, err
case httpclient.NotModified(response):
	return 0, nil // unchanged
default:
	cached.Validator = httpclient.ValidatorFrom(response)
}
```

`ResponseError` carries the parsed `RetryAfter` and `RateLimit` (`Limit`,
`Remaining`, `Used`, `Reset`, `Resource`; absent values are nil or zero).
Set `Options.OnResponse` to see the headers of every response, successful or
not, to track the remaining allowance. The hook runs once per attempt when
retries are enabled, must be cheap, and never receives the body. Retries do not
yet honor `Retry-After`.

### Read an error response body

`ResponseError.Error()` never includes the response body. To act on a JSON
error body, such as a 422's field errors or a 409's current revision, opt in
when constructing the client with `ErrorBodyLimit`. The client then keeps up
to that many bytes on `ResponseError.Body` and sets `ResponseError.BodyTruncated`
when the body was longer; values above `MaxErrorBodyLimit` (1 MiB) are capped.
Captured bodies never enter the error string or the client's logs, and the
client does not log them; do not log them yourself.

```go
client, err := httpclient.New(httpclient.Options{
	BaseURL:        "https://api.example.com",
	Timeout:        10 * time.Second,
	ErrorBodyLimit: 16 << 10,
	Logger:         logger,
})
if err != nil {
	return fmt.Errorf("create catalog client: %w", err)
}

type apiError struct {
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields"`
}
_, err = client.Request(ctx, "catalog.update").SetBody(input).Put("/items/42")
if responseError, ok := errors.AsType[*httpclient.ResponseError](err); ok {
	switch responseError.StatusCode {
	case http.StatusUnprocessableEntity:
		var apiErr apiError
		if err := responseError.DecodeBody(&apiErr); err == nil {
			// apiErr.Fields has the per-field validation messages.
			_ = apiErr
		}
	case http.StatusConflict:
		var apiErr apiError
		if err := responseError.DecodeBody(&apiErr); err == nil {
			// apiErr.Message explains the conflict.
			_ = apiErr
		}
	}
} else if err != nil {
	return fmt.Errorf("update catalog item: %w", err)
}
```

`DecodeBody` returns an error when no body was captured, when `ErrorBodyLimit`
is zero, or when the body is not valid JSON (including after truncation).
Downloads fill `Body` the same way when `ErrorBodyLimit` is set.

## Download a large file

`Client.Download` streams a file to disk with progress, SHA-256 hashing and
resume. It writes to `<dest>.part` and renames it to `dest` only after the whole
body arrived and matched the optional expected digest:

```go
result, err := client.Download(ctx, "installer.download", "https://example.com/app.zip", dest,
	httpclient.DownloadOptions{
		Progress:       func(done, total int64) { /* total <= 0 while unknown */ },
		ExpectedSHA256: expectedHex,
	})
if errors.Is(err, httpclient.ErrChecksumMismatch) {
	// The partial file was discarded; do not retry blindly.
}
// result.Path, result.Size, result.SHA256 (hex), result.Resumed
```

- Cancelling `ctx` or losing the connection keeps the `.part` file (and a small
  `.part.json` with the server's validator). The next call to the same `dest`
  continues with `Range` and `If-Range`. If the server ignores ranges, answers
  with another range, returns 416, or its ETag/Last-Modified changed, the file
  is downloaded again from the start. Weak ETags and responses without a
  validator are never resumed.
- A checksum mismatch deletes the partial file so a bad download is not resumed.
- The client's `Timeout` and `Retry` options do not apply to downloads; use
  `ctx` to bound them. Do not download to the same `dest` concurrently.
- Progress callbacks are throttled to roughly every 100 ms plus a final call.

## Submit a form from the frontend

`src/framework/request.ts` and `src/framework/form.ts` wrap generated MyGo
methods for the page. `runRequest` turns a call into `{ ok: true, data }` or
`{ ok: false, problem }`, and `createForm` tracks values, submission, and
errors:

```ts
import { createForm } from "./framework/form";
import { runRequest } from "./framework/request";
import { Notes, type CreateNoteInput, type CreateNoteOutput } from "./mygo";

const noteForm = createForm<CreateNoteInput, CreateNoteOutput>({
  initialValues: { body: "" },
  submit: (values) => runRequest(() => Notes.create({ body: values.body })),
});

noteForm.subscribe((state) => {
  // Render state.values, state.submitting, state.fieldErrors and state.formError.
});
input.addEventListener("input", () => noteForm.setField("body", input.value));
```

Backend problems keep their code, message, and field errors. Field errors for
fields the form does not have, and a problem with no field errors, become
`formError`. A failure to reach the backend becomes an `unavailable` problem
with a generic message. While a submission is pending, `submit()` returns the
same promise to every caller. After `reset()` or `dispose()`, a late result no
longer changes the form state, but the Go request still runs. See `src/main.ts`
for the complete Notes form.

## Define and apply a migration

Create the next stable five-digit migration:

```sh
framework make migration add_note_pinned
```

Edit the generated SQL file:

```sql
-- +goose Up
ALTER TABLE notes ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE notes DROP COLUMN pinned;
```

Desktop startup applies pending forward migrations before publishing readiness.
For an offline check, close the desktop process and run:

```sh
go run ./cmd/appctl db status
go run ./cmd/appctl db up
go run ./cmd/appctl db status
```

The data directory is per app: `~/Library/Application Support/<app>` on macOS,
`%AppData%\<app>` on Windows and `$XDG_CONFIG_HOME/<app>` (usually
`~/.config/<app>`) on Linux; iOS and Android use MyGo's directory for the app
inside the sandbox. Use `--data-directory PATH` before `db` for a portable test
profile; phones have no command line and always use the default. `db status`
does not create a missing database or apply a migration. Never rewrite an
applied migration; add the next migration instead.

## Add a focused scaffold or appctl command

`framework make service|request|model NAME` writes one hand-written file in the
matching `app/` directory, and `make migration` works as shown above.
`framework make command NAME` writes a Cobra command constructor in
`app/commands`; register it on the application-owned root in
`internal/appctl/root.go`:

```go
root.AddCommand(commands.NewBackupCommand(func(ctx context.Context) error {
	return runBackup(ctx)
}))
```

Command scaffolds are not wired by `framework generate`; registration stays
explicit and offline commands still expect the desktop process to be closed.

## Expose a service method as an MCP tool

MCP exposure is opt-in. The generated Bookmark service already has the required
method shape: `context.Context`, one named request struct, one named output
struct, and `error`. Add the MCP marker below its existing command marker:

```go
// Create validates and stores one bookmark.
// framework:command bookmark.create
// framework:mcp bookmarks_create readonly=false destructive=false
```

Regenerate both adapter layers:

```sh
framework generate
bun run generate
framework generate --check
```

Start a development launch with an explicit loopback port and one-time
credential disclosure:

```sh
MYGO_MCP_ENABLED=true \
MYGO_MCP_PORT=48123 \
MYGO_MCP_DISCLOSE=true \
framework dev
```

The process prints the Streamable HTTP endpoint and its per-launch bearer token.
Configure a standard MCP client with both values. Omit `MYGO_MCP_DISCLOSE` in
normal launches so credentials do not enter routine output. The endpoint binds
only to `127.0.0.1`, rejects invalid Host, origin, and bearer credentials, and
shares the desktop service and database.

## Runtime defaults

- **Database.** GORM, Goose, and the settings store share one SQLite
  connection, so queries and transactions run one at a time; keep transactions
  short. The connection waits up to 5 seconds for a lock, enforces foreign
  keys, and uses WAL journaling. Startup fails if SQLite cannot enable WAL.
- **Migrations.** Before pending migrations run on a database that already has
  data, a copy is written to `backups/` beside it, named with the time and the
  schema version it holds; the newest five are kept. A database that a newer
  version of the application has migrated is not opened: startup fails with
  `database.ErrSchemaNewer` instead of running against tables it does not know.
  `appctl db backup FILE` exports the data and `appctl db restore FILE` replaces
  it, keeping a copy of what it replaced in `backups/`.
- **Logs.** Development builds log to stderr at debug level and above.
  Packaged builds also write `app.log`, at info level and above, to
  `~/Library/Logs/<app>` on macOS, `%LocalAppData%\<app>\Logs` on Windows,
  `$XDG_STATE_HOME/<app>` (default `~/.local/state/<app>`) on Linux, and the
  `logs` folder of the data directory on iOS and Android. Set
  `logging.Options.Filename` to another base name, such as `daemon.log`, when
  two processes share one log directory; path-like names are rejected. A
  packaged app also has MyGo write `crash.log`, the panic that ended it, to
  this directory, because the starters set `mygo.PathLogs` to it; support
  bundles include it, and attribute redaction does not apply to it. The
  levels are debug, info, success, warn and error; `logging.Success` writes
  the success level, which ranks between info and warn. The file rotates at
  10 MB and keeps three compressed backups for up to 28 days; change the
  level, filename and retention with `logging.Options`. Attributes named
  authorization, cookie, password, payload, request or response body, secret,
  settings, or token are
  redacted, as is everything in a group with one of those names. Every log
  starts with a `logging started` record naming the version
  (`logging.Options.Version`), the system and the log's path. When the log
  directory cannot be written, `logging.Open` logs to a folder of the
  temporary directory instead (`mygo-logs-<hash>`, the same on every launch),
  warns in that log, reports the failure, and sets `Log.Fallback`; the native
  starters then show and bundle that folder. The file is written even where
  stderr is unusable, as in a Windows GUI app.
- **Quit.** Quitting cancels the application context, then gives runtime
  shutdown up to 5 seconds before the process exits. Long-running work should
  return when that context is canceled.
- **Suspend.** Phones may end an app in the background without a quit. When the
  system suspends the app, it checkpoints the SQLite write-ahead log within a
  bounded time, then sends queued error reports with their own bound. Nothing
  is released, so requests keep working on resume. The page hands its unsaved
  note draft to Go, which `App.OnSaveState` keeps, and the next page load puts
  it back in the form.

## Develop, build, and test

Use the project-pinned MyGo CLI through the framework wrapper:

```sh
framework doctor
framework dev
framework build
```

Run the repository checks from its root:

```sh
go test ./...
go test -race ./...
CGO_ENABLED=0 go test ./...
go vet ./...
golangci-lint run ./...
bun run test:web
bun run typecheck
bun run build:web
framework generate --check
```

Race testing is a host-toolchain check and may use CGO. Shipping builds and the
separate CGO-free suite must continue to pass with `CGO_ENABLED=0`.
