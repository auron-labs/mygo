# Native Go applications

The framework's packages are usable from MyGo's native `ui.View` as well as
from a webview. The native example stores typed settings in the same SQLite database
package the web starter uses (WAL, foreign keys, embedded Goose migrations),
without the reference app's service MCP server or TypeScript frontend.

The native starter includes the framework's `mygomcp` harness.

Create a native project with Go 1.27.3 or newer and the framework CLI installed:

```sh
framework new my-native-app --native
cd my-native-app
go mod download
go tool framework doctor
go tool framework dev
```

Inside a generated project the CLI is the pinned `go tool framework`; the
global install is only needed for `framework new`.

Add `--shell sidebar` for a starter on Onevra's `sidebar` shell instead of the
`plain` one: `framework new my-native-app --native --shell sidebar`. It has a
navigation list with optional count badges, a footer (account card, Settings,
version and the update prompt), a top bar title, and a page router. The router
selects a page view by navigation id; each page is its own file that takes the
shared app state and does not reference the others (`pages.go` is the route
table). The window size and position are restored from the `main` state key,
opening at 960x640 with a minimum of 520x480. Below 720 DIPs wide the sidebar
becomes an icon-only rail, implemented with the window size and `SetLeftWidth` because
Onevra's shell has no breakpoint; the width the user dragged to returns when the
window widens. When `framework dev` restarts the app after a code change, it
returns to the page that was showing (`mygo.KeepState` in `main.go`); MyGo
restores scroll offsets on its own. Its headless tests and MCP fixture cover
navigation and the rail. The rest of the starter (preferences, jobs, updates, menu) is the plain starter's.

The starter imports the maintained Onevra packages from
`github.com/auron-labs/mygo/onevra`, versioned with the framework and MyGo.
See [Onevra installation and migration](../../onevra/README.md) for use in existing
applications. The plain starter includes a Onevra plain shell, retained Go view
state, and typed settings in SQLite.
The shell stays hidden until its first frame is drawn, so it opens with its
content ready while the preference-saving close handler is already installed.
`framework build` packages it through the pinned `go tool mygo`; no Bun or
TypeScript frontend is required. `go run .` also runs the application.

Toggle **Compact spacing**, choose units and a theme, close the window, and
reopen it. The preferences are stored in `my-native-app/app.db`, under
`~/Library/Application Support` on macOS, `%AppData%` on Windows and
`$XDG_CONFIG_HOME` (usually `~/.config`) on Linux. On iOS and Android it is in
MyGo's directory for the app inside the sandbox. Pass
`-data-dir DIR` on desktop to use another directory. Startup
opens the database and applies pending migrations from `database/migrations`
before the window is created. When an existing database has pending
migrations, `database.Open` first copies it to `backups/` beside it and keeps
the newest five copies. Add your own migrations there, numbered after `00001`. The database is closed by the synchronous lifecycle shutdown owner.

The typed keys in `preferences.go` cover compact spacing, time zone, units,
theme, profile name, and last import folder. The window edits compact spacing,
units, and theme; the theme applies immediately. Time zone, profile name, and
the import folder are validated and persisted, ready for your own views.
Preferences live in a [reactive cell](#reactive-state) and are saved 300 ms
after the last change. Closing the window, including during application quit,
first saves anything still pending. If a save fails, the window shows an error
and stays open so the user can try again.

Phones may end an app in the background without a quit. When the system
suspends the app, it saves any pending preferences and checkpoints the SQLite
write-ahead log within a bounded time, then sends queued error reports with
their own bound. On iOS and Android it also cancels a running import, which
shows as canceled when the user returns; if the system ended the app instead,
the next launch says why the import stopped. Nothing is released, so the app
keeps working on resume.

## Background lifecycle

`github.com/auron-labs/mygo/framework/lifecycle` adds the desktop
background behavior used by both native starters. Construct it before
`App.Run` with an options struct, then attach the app's main window:

```go
helper := lifecycle.New(mygo.App, lifecycle.Options{
	TrayID:            "main",
	TrayIcon:          trayIconPNG(),
	TrayIconIsTemplate: true,
	TrayTooltip:       appName,
	OpenLabel:         locales.Open(),
	OpenAtLoginLabel:  locales.OpenAtLogin(),
	CloseToTray:       func() bool { return prefs.Get().CloseToTray },
	Open:              showWindow,
	Shutdown:          shutdownOwner.Do,
	ReportError:       reportLifecycleError,
	NotificationRoutes: lifecycle.NotificationRoutes{
		importJobName: pageImport,
	},
})
helper.AttachWindow(win)
```

The helper owns orchestration only. The app keeps ownership of the window,
saver, jobs, database, strings and the shutdown implementation. In `WhenReady`
it creates the tray menu (**Open**, an **Open at Login** checkbox backed by
MyGo's OS login-item state, and MyGo's quit role). Because login-item state can
be changed in system settings, the helper asks the OS rather than duplicating it
in SQLite. If updating it fails, the checkbox is reverted and the error is
reported.

Closing the window first runs the app's existing close handlers. If one of
those prevents the close, the helper leaves it prevented. Otherwise, when the
desktop **Close to tray** setting is enabled, the tray exists, and the app is
not already quitting, the helper prevents the close and hides the window. A
disabled setting, an unavailable tray, or an application quit lets the close
proceed, preserving `OnClosed(App.Quit)`. **Open** and notification routes call
the supplied `Open(page)` callback on MyGo's main thread; use it to navigate,
restore, show and focus the window. The plain starter's page ids are inert
because it has one page; the sidebar starter uses `pageImport` to select Import.

MyGo close events do not say whether they belong to an application quit, so the
helper tracks `OnBeforeQuit` and clears that state in `OnQuitCanceled`. It runs
the bounded shutdown callback once, synchronously, in `OnQuit`. Do not move this
work to a goroutine: operating-system logout may end the process as soon as the
quit listeners return. The starter's shutdown owner uses `sync.Once` and keeps
the existing order — stop jobs within five seconds, close and flush the saver
within two seconds, close the database, then flush queued error reports — while
the startup defers call the same owner as an idempotent fallback.

Notifications do not have action buttons in MyGo, only clicks. Register
deterministic notification-id to page-id routes at startup instead of relying
on a notification object's click callback, because a click can arrive after a
process restart. A route id must be stable and non-empty. The import
notification uses `importJobName` as its deterministic id.

The helper does not change `ActivationPolicy`; the app remains a normal windowed
desktop app with a tray. When launched by the operating system at login, the
starter still creates its window, jobs and update check, but `OnReadyToShow`
does not present the window. Reopening it from the tray, a notification, a
second instance, or Dock activation shows the existing window rather than
creating another one.

Tray support depends on the desktop. On Linux it requires the AppIndicator
service/library used by MyGo; when tray creation fails, the error is reported
and close-to-tray is treated as unavailable so the window cannot become hidden
with no reopen path. Phones do not render the desktop lifecycle controls. The
final quit path still flushes state and stops jobs in the same order whether it
came from the window close, tray menu, application quit, or operating-system
shutdown.

```sh
go test ./...
CGO_ENABLED=0 go test ./...
go tool mygo vet .
```

The headless tests cover the preference controls, theme changes, database
creation and migration, saving without closing the window, persistence across
restarts, validation, and visible save errors. Check resizing, focus, keyboard
traversal, and light/dark appearance in the actual window on your target
platform.

The same example is available from this checkout:

```sh
go run ./examples/framework-native
go test ./examples/framework-native
```

On desktop its preference directory is `mygo-framework-native`; iOS and Android
use MyGo's directory for the app inside the sandbox.

## Background jobs

`github.com/auron-labs/mygo/framework/jobs` runs named, cancellable jobs with
progress. It has no UI dependency, so the web starter can import it too.

```go
manager := jobs.New(ctx) // jobs stop when ctx is canceled
err := manager.Start("export", func(ctx context.Context, report jobs.Report) error {
	for i := 1; i <= total; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		report(i, total, "Exported "+name(i))
	}
	return nil
})
manager.Cancel("export")
status, ok := manager.Status("export")
off := manager.Subscribe(func(s jobs.Status) { /* every change, including the final one */ })
err = manager.Shutdown(shutdownCtx)
```

`httpclient.JobProgress` adapts a download's progress to `jobs.Report`; an
unknown size shows as an indeterminate bar:

```go
err := manager.Start("update", func(ctx context.Context, report jobs.Report) error {
	_, err := client.Download(ctx, "update.download", url, dest,
		httpclient.DownloadOptions{Progress: httpclient.JobProgress(report, "Downloading")})
	return err
})
```

- Only one job per name runs at a time. Starting a name that is still running
  returns `jobs.ErrRunning` and leaves the running job untouched; cancel it or
  wait for it first. A finished job's name can be started again.
- Lanes limit concurrency. `manager.SetLane("installs", 1)` and
  `manager.SetLane("checks", 4)` define lanes; `manager.StartIn("installs",
  name, fn)` runs a job in one. When the lane is full the job is `Queued`, shown
  in a view as "Waiting in queue", and starts in first-in-first-out order as
  running jobs finish. `Queued` and `Running` are both non-terminal, and
  `ErrRunning` applies to either. `Start` jobs belong to no lane and run at
  once. `StartIn` with an undefined lane returns `jobs.ErrUnknownLane`; `SetLane`
  rejects an empty name (`jobs.ErrEmptyLane`) or a limit below one.
- `manager.List()` returns every job's latest status, including finished
  ones, in start order, for a queue or activity view. Finished jobs stay listed
  until their name is started again. `Cancel` works on queued jobs too.
- A job ends as `Done` (returned nil), `Canceled` (returned an error wrapping
  `context.Canceled`), or `Failed` (any other error, or a panic, which is
  recovered and reported in `Status.Err`). A job that returns nil after being
  canceled is `Done`.
- `Subscribe` delivers events in order, one at a time. Callbacks must not
  block and can run on any goroutine that publishes events. A job's first
  event is `Queued` if its lane is full and `Running` otherwise. Its function
  starts after the `Running` event is delivered, and its last event is its
  terminal state. The native starter's callback posts to the window with
  `ui.Context.Post`, which sets a signal to the job's `Status` on the main
  thread; the view reads that signal. A web app can forward the callback's status to the page
  through a `mygo.Event` or a bound method's `*mygo.Channel`.
- `Shutdown` rejects new jobs, cancels queued and running jobs, and waits
  within its context for the jobs to finish and their events to be delivered.
  Queued jobs end as `Canceled` without running when the parent context is
  canceled or `Shutdown` is called.
  The native starter calls it with a five-second deadline after the event
  loop stops and before the database closes. Jobs must return promptly when
  their context is canceled.

### Scheduled tasks

`jobs.Scheduler` runs a task every interval through a `Manager`, so `Status`,
`Subscribe` and `Cancel` work as for any job (the job name is the task name).
It remembers the last successful run, so an interval survives restarts.

```go
runs := jobsettings.New(settingsStore, "") // jobs/jobsettings; keys "schedule.<name>.last_run"
sched := jobs.NewScheduler(manager, runs)  // a nil store keeps times in memory only
err := sched.Schedule("update-check", 24*time.Hour, checkForUpdates)
sched.Start(ctx)
sched.Nudge()                    // after a network reconnect, resume or focus
err = sched.RunNow("update-check") // runs now; on success the interval restarts
next, ok := sched.NextRun("update-check")
err = sched.Shutdown(shutdownCtx)  // stops the loop; Manager.Shutdown stops tasks
```

- A task with no stored last run is due as soon as the scheduler starts.
- Due means the wall-clock time since the last success is at least the
  interval. The scheduler checks every minute (`WithPollInterval`) and on
  `Nudge`, so after sleep a task that came due runs once, not once per missed
  interval. A last run in the future (clock moved back) restarts the interval.
- Only successful runs are saved. A failed, canceled or panicked run is retried
  after `WithRetryDelay` (default one minute), not a full interval later.
- A task never overlaps itself: a due check while it runs is skipped, and
  `RunNow` returns `jobs.ErrRunning`. `RunNow` on an unknown name returns
  `jobs.ErrUnknownTask`.
- A failing store is reported and the scheduler falls back to in-memory times.

The starter's import flow runs `sampleImport` in `importjob.go` on a folder,
or `sampleImportFiles` on the files a phone picked from the document picker,
renders `components.Progress` from `Status.Fraction()` and offers **Cancel
import**; replace the function with real work. See
[Importing a folder](#importing-a-folder) for how the folder is chosen.

## Importing a folder

A native window accepts a folder dragged from Finder, Explorer or a Linux file
manager. MyGo reports the dropped paths to the element that asks for them:

```go
over := ui.NewSignal(false)
zone := ui.Column().Style(style.Width(style.Fill), style.Padding(16),
	style.Dynamic(func() style.Attr {
		if over.Get() { // files are over the zone and it would take them
			return style.Of(style.BorderWidth(2), style.BorderColor(style.Palette.Accent))
		}
		return style.Of(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	}))
zone.OnFileDragOver(func(in bool) { over.Set(in) })
zone.OnFileDrop(func(files []string) { startImport(files) }) // absolute paths
```

`Element.OnFileDrop` and `Element.OnFileDragOver` work on Linux, Windows and
macOS. A window can also take files anywhere with `Window.OnFileDrop`, which
gets the files no element took. A drop is a list of files and folders, so
check `os.Stat(path)` before treating one as a folder.

The starter wires the desktop entry points to the same job and to the
persisted last import folder (`native.import_folder`, saved automatically):

- the drop zone in `importjob.go` takes the first dropped folder and says so
  when only files were dropped;
- **Choose folder...** calls `mygo.Dialog.Open(OpenDialogOptions{Directory:
  true})`. The call blocks until the dialog closes, so it runs in a goroutine
  and returns its result through `Window.Update`;
- **Start import** re-imports the remembered folder, or opens the picker when
  none was chosen.

On iOS and Android the starter imports files instead. MyGo's folder picker
does not open a folder on Android (`ACTION_OPEN_DOCUMENT_TREE` returns a tree
URI that MyGo cannot copy), so the import view hides the drop zone, the
remembered folder and **Start import**, and offers **Choose files...**. It
opens `mygo.Dialog.Open(OpenDialogOptions{Multiple: true})`; the picker copies
the chosen files into a temporary directory. `sampleImportFiles` runs the same
per-entry loop on the copies, which the starter removes when the job ends,
however it ends. The copies are not saved as `native.import_folder`.

In tests, `ui.Tester.DropFiles` delivers the same events as a real drop.

## PDF reports

A native `ui.View` cannot be exported to PDF: `Page.PrintToPDF` only prints web
pages. `github.com/auron-labs/mygo/framework/pdfreport` lays out report PDFs directly instead. It is
pure Go (builds with `CGO_ENABLED=0`), wraps
[`signintech/gopdf`](https://github.com/signintech/gopdf), and is imported by
native projects only. Its embedded Go fonts cover Latin scripts; embed another
font with gopdf directly for other scripts.

```go
r, err := pdfreport.New(pdfreport.Options{Title: "Weekly report", Footer: "Acme"})
r.Heading("Weekly report", 20)
r.Paragraph("Text wraps to the page width.")
r.Table([]pdfreport.Column{{Title: "Night", Width: 2}, {Title: "Hours", Width: 1, Right: true}}, rows)
r.LineChart(pdfreport.LineChart{Title: "Hours", Series: []pdfreport.Series{{Name: "Hours", Points: points}}})
data, err := r.Bytes() // write it with os.WriteFile or mygo.Dialog.Save's path
```

A4 portrait, a header with the title and a footer with the text and page number
on every page. Tables and paragraphs continue on the next page, and a table
repeats its header row there; a chart stays whole on one page. Content errors
(ragged table rows, an empty chart, non-finite values) are reported by `Bytes`.
Not included: images, cell wrapping inside tables, other page sizes, pie or bar
charts.

`go run ./examples/framework-report -o report.pdf` writes a one-page report with a table
and a line chart.

## Large tables and long lists

Onevra's `components.TableVirtualized` and `components.List` build only the rows
on screen, so the cost of a frame does not grow with the number of rows. Run
`go test -bench . ./examples/framework-tablebench` to measure them on your hardware.

- Your `cell` and `row` callbacks run during layout and must index into data
  already in memory. Sorting, filtering or querying 100,000 rows belongs in a
  job, with the view reading the result.
- A table with many columns or heavy cells (images, rich text) costs
  proportionally more per visible row.

## Remote images

`github.com/auron-labs/mygo/framework/imagecache` loads remote avatars and
icons for native views without doing network, disk, or decode work in the view
builder. It fetches through the framework's `httpclient`, stores response bytes
in a bounded disk cache, decodes on worker goroutines, keeps decoded images in
a bounded LRU, deduplicates concurrent requests for the same URL, and
updates the view when an image arrives.

Create one cache for the application and shut it down with the rest of the
runtime. Put it below MyGo's cache directory so the operating system can
reclaim it when space is needed:

```go
cacheRoot, err := mygo.App.Path(mygo.PathCache)
if err != nil {
	return err
}
images, err := imagecache.New(appCtx, imagecache.Options{
	Client: client, // the app's configured *httpclient.Client
	Dir:    filepath.Join(cacheRoot, "images"),
})
if err != nil {
	return err
}
// During runtime shutdown:
err = images.Shutdown(shutdownCtx)
```

The cache intentionally uses the application-provided `httpclient` so same-origin
image requests keep the app's logging, retry, and authentication behavior. That
also means client-wide headers are sent to every image URL: if
`httpclient.Options.Headers` contains `Authorization`, API keys, or other
credentials, do not use that client for third-party CDN, Gravatar, or user-supplied
image origins. Create a dedicated `httpclient.Client` without those headers for
the image cache, or limit it to trusted same-origin images.

`Watch` is for custom drawing, including avatars. Call it while building the
view. It returns a reader that is `nil` while the image is loading or after a
failure; Onevra's avatar then keeps
showing the person's initials. The reader changes when the image arrives, and a
failure is asked again once its backoff ends. `Load` is the same lookup without
the reader, for code outside a view:

```go
photo, _ := images.Watch(person.AvatarURL, imagecache.LoadOptions{
	MaxSide: 96, // pixels: about 2-3x a 36-40 DIP avatar
})
components.Avatar(person.Name, components.AvatarOptions{
	Image: photo,
	Size:  36,
})
```

`Image` is the direct element form. It draws a theme-colored placeholder while
loading and after a failure, then replaces it with the decoded image:

```go
images.Image(card.IconURL, imagecache.ImageOptions{
	MaxSide: 144, // pixels: 3x a 48 DIP display size
	Fit:     ui.Cover,
}).Style(s.Width(48), s.Height(48), s.Radius(8))
```

The exact URL string is the cache key. Different `MaxSide` values have separate
decoded entries but share one network fetch while they are in flight. Fresh
disk entries are used without a request; stale entries are revalidated with
ETag/Last-Modified when available, and stale bytes are used when the network is
unreachable or the server returns a 5xx response. Responses larger than 64 MiB,
rasters over 16 million pixels, and undecodable bodies are rejected rather than
cached. At most two full-size raster decodes run concurrently, bounding the
transient memory spike before images are scaled down.

The cache key does not include an account or tenant. On logout or account
switching, call `images.Clear()`; call `images.Forget(url)` for individual
images that must be removed. Both perform disk I/O, so call them from logout or
privacy workflows rather than from a view builder.

## Time-series charts

`github.com/auron-labs/mygo/framework/timechart` draws continuous time series: a clock-aligned time
(or plain numeric) x-axis, line, step and min/max band series, point and
interval event markers, and a hover crosshair with a readout. Wheel or pinch
zooms around the cursor, dragging pans, and a double click resets; with the
plot focused, the arrow keys pan, `=` and `-` zoom and Home resets. It builds
on MyGo's `ui/chart` scales and `Draw` callbacks and depends on nothing else
in this framework.

```go
rng := timechart.NewRange(start, end) // Unix seconds; bounds the zoom and pan
flow := &timechart.Chart{
	Range: rng, Label: "Airflow", HideXAxis: true,
	Series: []timechart.Series{{ID: "flow", Label: "Airflow", Provider: provider}},
	Events: []timechart.Event{{Start: t0, End: t1, Label: "Apnea"}, {Start: t2, Label: "Arousal"}},
}
spo2 := &timechart.Chart{Range: rng, Label: "Oxygen", YMin: 80, YMax: 100, Series: ...} // linked
// In the view, once:
flow.Build()
spo2.Build()
// When discarding the charts:
flow.Close()
```

- **Linking.** Charts built with the same `*Range` zoom, pan and show the
  crosshair together. Each row's y-axis column has the same width, so stacked
  plots line up; set `HideXAxis` on all but the last row. `Range.Set`,
  `ZoomAt`, `Pan` and `Reset` move the range from code, and `Crosshair` reads
  the shared position. The range never leaves its bounds and never narrows
  below `Range.MinSpan` (a millionth of the bounds by default).
- **Data.** A `Provider` receives `(ctx, from, to, pixelWidth)` and returns
  ascending `Points` decimated for that width. The chart calls it off the UI
  thread for a window 25% wider than the view on each side, keeps drawing the
  previous points while it runs, drops answers for a view it has since left,
  and updates the chart when an answer arrives. It asks again only when the
  view leaves the fetched window or zooms in far enough to make it coarse.
  Providers should return when `ctx` is canceled and log their own errors: a
  failed window leaves the previous points on screen and is not retried until
  the view moves out of it. `Chart.Loaded` reports when the visible window has
  arrived, which is useful in tests.
- **In-memory samples.** `timechart.Decimate(xs, ys, from, to, pixelWidth)`
  finds the window by binary search and keeps the lowest and highest sample of
  each pixel column in time order, plus one neighbour past each edge. The
  result is at most `2*pixelWidth+2` points whatever the zoom, and narrow
  spikes survive. Use it as the provider for slices; a database-backed
  provider returns the same shape from a grouped query.
- **Series kinds.** `Line` joins points, `Step` holds each value until the
  next, and `Band` fills between the lowest and highest point of each pixel
  column, so the same decimated points serve any kind. Colors default to theme
  tokens by series order; set `Series.Color` or `Event.Color` to override.
- **Axes.** Time ticks are clock-aligned in `Chart.Location` (default local
  time), from milliseconds to days, with at most one label per 90 DIPs;
  midnight is labelled with the date. `Numeric` switches the x-axis to plain
  numbers. The y-axis fits the visible data unless `YMin`/`YMax` fix it;
  `FormatY` formats its labels and the readout.

`examples/framework-timechart` stacks three linked charts over a synthetic eight-hour,
25 Hz night (720,000 samples per channel). Run it with
`go run ./examples/framework-timechart`, or serve it to an MCP client with
`go run ./examples/framework-timechart -mcp 127.0.0.1:8080`.
`go test -bench . ./examples/framework-timechart` measures a full frame and the provider
work done off the UI thread.

## Assistant sidebar

`chat.Sidebar` from `onevra/components/chat` is a complete panel for talking
to an LLM or a local agent: a header with the conversation's title, History
and New; the transcript, or an empty state with suggestions; a card for the
permission a running turn waits on; and a composer with agent, model and
reasoning pickers. It renders application data and reports what the user did.
Finding agents, running turns and keeping conversations are the application's
work.

```go
// In the sidebar shell's Right builder. The options function runs again when
// a signal it reads changes, so keep the conversation in signals.
r := chat.Sidebar(a.sidebar, func() chat.SidebarOptions { // a.sidebar is a *chat.SidebarState
	return chat.SidebarOptions{
		TopInset:      sidebar.HeaderHeight(),
		Conversation:  a.current.Get().ID,
		Title:         a.current.Get().Title,
		Turns:         a.current.Get().Turns(), // []chat.TurnOptions
		Running:       a.running.Get(),
		Permissions:   a.pending.Get(),
		OnAnswer:      a.answer,
		Conversations: a.history(), // []chat.Option; nil hides History
		OnNew:         a.newConversation,
		OnOpen:        a.open,
		Agents:        a.agents, Agent: a.prefs.Get().Agent,
		OnAgent:       a.setAgent,
		Models:        a.models, Model: a.prefs.Get().Model,
		EmptyTitle:    "Ask about this project",
		Suggestions:   []chat.Suggestion{{Label: "Summarize the open file"}},
		Composer: chat.ComposerOptions{
			OnSend: a.send, // reads a.sidebar.Draft and starts the turn off the UI thread
			OnStop: a.cancel,
		},
	}
})
```

- **State.** Make one `chat.NewSidebarState()` per sidebar. It holds the draft
  as a signal and the presentation: scroll, open pickers, whether History shows, and each
  turn's folding. Changing `Conversation` resets the scroll and folding.
- **Turns.** Give each request one `chat.TurnOptions` with a stable `ID`.
  `Prompt` and `Final` are views, so render text with
  `github.com/auron-labs/mygo/ui/markdown` or anything else. The sidebar keeps
  step groups and expanded activities open across frames, keyed by their IDs,
  so turns can be rebuilt from application data whenever it changes.
- **Running.** Run the agent off the UI thread and apply its events with
  `win.Update(func() { ... })`. While `Running` is set the composer shows
  Stop, and New, History and the pickers are disabled. A permission the turn
  waits on goes in `Permissions`; its card scrolls into view when it arrives,
  and `OnAnswer` gets the chosen option. Remove the permission once it is
  answered.
- **Customizing.** `Composer` passes options to the composer: add an attach
  button in `Accessory`, attachment chips in `Attachments`, file drops with
  `AcceptFiles`, and status in `Footer`; the sidebar adds its pickers next to
  yours. `HeaderActions` adds header buttons, `Top` adds content under the
  header, `Notice` shows status above the composer, and `Empty` replaces the
  empty state. `Transcript` replaces the turn list with your own content;
  build its turns with `SidebarState.Turn` to keep their folding.
- **Your own panel.** Outside the sidebar, put a `chat.Turn` for each request
  in `chat.ConversationWith` and keep its `ConversationState` with the
  conversation, so it stays where the user scrolled. Wrap each turn in
  `ConversationState.Build` when something inside the conversation makes it, as
  a `ui.For` over the turns, a `ui.Show` or a `ui.Dynamic` does; without it,
  expanding the turn's steps scrolls them out of view:

  ```go
  chat.ConversationWith(&conversation, chat.ConversationOptions{JumpLabel: "Latest"}, func() {
      ui.For(requests, func(r Request) string { return r.ID }, func(r Request) {
          conversation.Build(func() { chat.Turn(turnState(r.ID), turnOptions(r)) })
      })
  })
  ```

  Give a turn that is still growing `TurnOptions.StepsFunc`. Change a step's
  `Version` when its message, title or heading changes, and an activity's
  `Version` when that activity changes, so that only what changed is built
  again. Call `ConversationState.Pause` as a disclosure of your own in the
  transcript opens or closes. Under the conversation, `chat.Composer` offers
  each key to `ComposerOptions.OnKey` before it sends on Enter, so a menu the
  draft opened can take it.
- **Labels.** The sidebar names its own controls (Send, Stop, New
  conversation, History) from Onevra's catalog in the window's language.
  Override them with `onevra.chat…` keys in your catalogs, or set the
  composer's labels in `Composer`.
- **Local agents.** To list the agent CLIs installed on the user's machine,
  convert [harness-detect](https://github.com/auron-labs/harness-detect)
  results, such as `harnessdetect.DetectInstalledACPLaunches`, into
  `chat.Option` values for `Agents`.

## Translations

User-visible strings come from MyGo i18n catalogs, so a language can be added
without touching the views. `locales/en.json` is the only shipped catalog and
`mygo.json` enables it (`"i18n": {"dir": "locales", "source": "en"}`).
`locales/catalog_gen.go` is generated from the catalogs by `go tool mygo
generate`, and `framework dev` and `framework build` refresh it; commit it so
`go build` and `go test` work without the CLI.

```go
components.Checkbox(compact, locales.CompactSpacing())
ui.Text(func() string { return locales.ImportFailed(job.Get().Err) })
```

Views call the typed function per message, inside a function-valued text so it
follows the language as it changes. To add a language, copy `en.json` to `<tag>.json` (for example
`de.json`), translate the values, and run `go tool mygo generate`; the app
shows the catalog language that best matches the user's system languages. The
starter has no language picker. The application name and other product names
are not translated, and `framework make feature` writes plain English strings
that you move into the catalog when the feature is stable.

## Signed updates

`mygo.Updater` installs signed updates, and it is off until the build is
configured for it. Add an `updates` section with your public key and a release
location to `mygo.json`:

```json
{ "updates": { "publicKey": "<contents of mygo-update.pub>", "github": "you/my-app" } }
```

Create the key pair with `go tool mygo keygen` and keep `mygo-update.key` out of
the repository, in your CI secrets; `mygo build` signs the update files with it
through `MYGO_UPDATER_PRIVATE_KEY`. Without an `updates` section
`mygo.Updater.Enabled()` is false, so the starter never checks for updates and
contacts no server, and the screen shows nothing about updates. With one, the
starter checks once in the background at launch (`updates.go`). A failed check,
such as being offline, is logged and ignored. When a newer version is found, the
screen offers **Install update**, shows download progress, and then **Restart to
finish updating**. MyGo verifies the archive's signature against the public key
built into the app. Web projects call `mygo.Updater` from their own Go service
in the same way; the build configuration is `updates` in `mygo.config.ts`.

Updating a package-manager install, an AppImage, or an app directory the user
cannot write is left to MyGo, which reports it as a failed install.

## Profiles

`github.com/auron-labs/mygo/framework/profiles` gives each named profile its own SQLite file,
`<data dir>/profiles/<name>.db`, opened with the same `database.Open` and
migrations as the preferences database. The helper is not wired into the
starter's window.

```go
db, err := profiles.Open(ctx, dataDir, prefs.Profile, migrations.FS())
```

Nothing in the schema or any query has to know about profiles: the same
migrations and queries serve every profile, and deleting or exporting a profile
is a single-file operation. A query cannot span profiles; that needs opening
each file.

The active profile name stays in the preferences database as the existing
`native.profile` setting, so the profile choice is shared across profiles.
`profiles.Validate` (also the setting's validator) accepts 1 to 64 ASCII
letters, digits, spaces, underscores and hyphens, starting and ending with a
letter or digit, and rejects names Windows reserves (`CON`, `NUL`, `COM1`...).
Dots and path separators are not allowed, so a name cannot leave the profiles
directory. Names that differ only in case share a file, as they would on
macOS and Windows file systems. Switching profiles means closing the current
profile database and opening another; services holding the old handle must be
rebuilt.

## Reporting errors

The Go side reports unexpected errors and panics to Sentry when a DSN is
configured: a DSN compiled into the build, or else `SENTRY_DSN` in the
environment the app is launched from. With no DSN the SDK is not initialised
and nothing is sent. Only errors are reported, with stack traces, unless the app
asks for tracing: no profiling or session replay. `github.com/auron-labs/mygo/framework/errorreport` wraps
`sentry-go` and is shared with the web starter.

```sh
SENTRY_DSN=https://<key>@<host>/<project> go run .
```

Compile the DSN in with `MYGO_LDFLAGS`; the release workflow does this from a
`SENTRY_DSN` repository secret and fails when it is not set. A build with a compiled-in DSN always reports
to it, whatever `SENTRY_DSN` says at run time.

```sh
MYGO_LDFLAGS="-X github.com/auron-labs/mygo/framework/errorreport.buildDSN=https://<key>@<host>/<project>" go tool mygo build
```

`errorreport.Init(release, errorreport.Tracing(0.1))` also samples a tenth of the
transactions the app starts with `sentry.StartTransaction`. Home and app data
directories are redacted from their names and their spans' descriptions and data,
and none are sent while reporting is turned off.

When a DSN is configured, the native starter shows **Send error reports** in the
window, on by default and saved with the other preferences.
`errorreport.SetEnabled` is the switch behind it; web applications call it from
their own settings.

Reported: errors returned from `run` (startup failures), failed and panicked
background jobs (`jobs.Manager`), a failed preference save when closing, and a
panic that reaches `errorreport.RecoverAndRepanic`. The panic recovery flushes
its own event before re-panicking, so one deferred call also works in a
goroutine; use `errorreport.RecoverAndRepanicWithTags` to give that work its
operation and component. Normal exits still flush explicitly so ordinary
captured errors are delivered. Cancelled jobs are not reported. The home
directory is replaced with `~` in error text; on iOS and Android the app data
directory becomes `<app data>`.

MyGo recovers a panic in a bound method and fails the page's call with it, so it
does not reach the recovery above. The web starter reports these with
`desktop.ReportCallPanics`, a `mygo.Middleware` registered with
`mygo.Intercept` before `App.Run`; the report is tagged with the
`Service.Method` name as its operation and `ipc` as its component. Sending it
can delay the failed call by up to 2 seconds. Native starters bind no methods
and need none. [Upgrading to MyGo 0.11](../../framework/README.md#upgrading-to-mygo-011)
has the code for an existing application.

## Logs and support bundles

The native starter writes its logs to `app.log` in the operating system's log
location: `~/Library/Logs/<app>` on macOS, `%LocalAppData%\<app>\Logs` on
Windows, `$XDG_STATE_HOME/<app>` (default `~/.local/state/<app>`) on Linux and
the `logs` folder of the app data directory on iOS and Android. With
`-data-dir` they go to `logs/` inside that directory instead. The file rotates
at 10 MB with three compressed backups kept for up to 28 days. Set
`logging.Options.Filename` to another base name, such as `daemon.log`, when two
processes share one log directory; path-like names are rejected. The
standard `log` package writes there too.

A packaged app also keeps `crash.log` in the same directory: the starter sets
MyGo's `PathLogs` to it, and MyGo writes the panic or fatal error that ends the
app there, with its goroutines' stacks. Builds run with `mygo dev`, `go run` or
`go test` write none. The file starts empty, so a bundle holds an empty
`crash.log` when nothing has crashed, and it starts over at launch once it
passes 1 MiB. The redaction of sensitive log attributes does not apply to it: a
panic message appears as it was raised, so do not put secrets or user content
in one.

**Save support bundle...** is a button
in the window, and also an item in the desktop **Help** menu. It writes a zip
with the app version, operating system, migration status and those files, with
the home directory replaced by `~` and, on iOS and Android, the app data
directory by `<app data>`, for the user to attach to a bug report. On phones it
writes the zip to a temporary file and hands it to `Dialog.SaveCopy`, which
copies it where the user chooses; the temporary file is removed afterwards.
The web starter writes the same bundle with `appctl support-bundle FILE`.

## Releases

Each starter includes `.github/workflows/release.yml`. Pushing a `v*` tag builds
the app for macOS, Windows and Linux and uploads it, with its signed update
files, to a draft release. Publish the draft and installed apps offer the
update. The workflow needs `updates.github` in the app's configuration and the
update signing key in the `MYGO_UPDATER_PRIVATE_KEY` secret, as described in
[Signed updates](#signed-updates). It builds unsigned installers; MyGo's
[GitHub Actions guide](https://github.com/auron-labs/mygo/blob/main/docs/github-actions.md)
adds macOS and Windows code signing.

## Continuous integration

The native starter includes `.github/workflows/ci.yml`. On every push to `main`
and every pull request it builds, vets (`go vet` and `go tool mygo vet .`) and
tests (`CGO_ENABLED=0 go test ./...`) the app on `ubuntu-latest` and
`windows-latest`, runs `golangci-lint` with the starter's `.golangci.yml`, and
fails if `go tool mygo generate` changes the locale catalog or any other
generated file. Hosted runners are headless, so the tests never open a window.
`mise.toml` pins the tools; keep its Go version equal to `go.mod`. Run the same
checks locally with `golangci-lint run` and `go tool mygo generate`.

## Reactive state

`github.com/auron-labs/mygo/framework/state` holds values that views, background goroutines and
storage share, and tells subscribers when they change. Both starters include
it, and the native starter keeps its preferences in a cell. It uses only the
standard library.

A `Cell` holds one value:

```go
prefs := state.NewCell(loaded)

p := prefs.Get()
prefs.Update(func(p *preferences) { p.Compact = true })
prefs.Set(next)
stop := prefs.Subscribe(func(p preferences) { log.Print(p.Theme) })
```

`Update` edits a copy and commits it; `Set` replaces the value. `Subscribe`
calls back after later changes, not with the current value, and returns a
function that stops it.

Use a cell for values that something besides the view reads or writes, such as
preferences, the results of background work, or anything you save. Keep values
only the view uses, such as a status message or a text draft, in plain fields.
Treat stored values as immutable and replace a slice or map rather than
changing it in place. `Update` runs its function while holding the cell's
lock, so the function must not call the same cell; if it panics, nothing is
committed.

A view runs once, so it cannot read the cell directly: it reads signals. Make
a signal of the cell when the view first needs it, and set it from the cell's
subscriber through `ui.Context.Post`, which runs the function on the main
thread. Bind controls to signals of single values and commit in `OnChange`:

```go
c := ui.Current()
prefs := ui.NewSignal(s.prefs.Get())
stop := s.prefs.Subscribe(func(p preferences) { c.Post(func() { prefs.Set(p) }) })
compact := ui.NewSignal(prefs.Peek().Compact)
components.Checkbox(compact, "Compact spacing").OnChange(func() {
	s.prefs.Update(func(p *preferences) { p.Compact = compact.Peek() })
})
```

Stop the subscription when the window closes (`win.OnClosed(stop)`). Bindings
that read `prefs` redraw on their own; nothing asks the window to redraw.

**Threading.** Any goroutine may read or write a cell. Subscribers run on the
goroutine that wrote, outside the cell's lock, and must not block. The
callbacks of one cell never run at the same time and never see a value older
than one they have already seen. Rapid changes can arrive as one call, and a
write can return before its subscribers run when another goroutine is already
delivering. A subscriber may write to the cell it listens to. Call MyGo APIs
that are not documented as safe from other goroutines, such as
`mygo.Theme.SetSource`, through `mygo.RunOnMain`.

**Derived values.** `state.Select` derives a value from a cell:

```go
themes := state.Select(prefs, func(p preferences) string { return p.Theme })
themes.Subscribe(func(name string) { mygo.RunOnMain(func() { /* apply name */ }) })
```

Its `Get` recomputes only after the cell changes, and its `Subscribe` calls
back only when the selected value changes, so the starter's theme listener
ignores the other preferences. `SelectFunc` takes an equality function for
values that `==` cannot compare. A derived value can be selected from again,
and needs no cleanup.

**Autosave.** `state.Autosave(prefs, 300*time.Millisecond, save)` calls `save`
with the latest value once it has stayed unchanged for 300 ms. The value at the
time of the call counts as saved. Saves run on their own goroutine and never
overlap; a change during a save causes one more save. A failed save is retried
on the next change or `Flush`. `Err()` holds the latest failure, or nil after a
successful save, and can be subscribed to like a cell. `Flush(ctx)` saves now
and waits; if `ctx` ends first, the save keeps running. `Close(ctx)` saves
anything pending and stops the saver; if `ctx` ends first, it cancels the save.
Close it before closing the storage that `save` writes to; in the starters the
lifecycle shutdown owner does this synchronously during application quit.

## Desktop integration

Both starters run one instance per user: starting the app again brings the
running window to the front instead of opening the database a second time.
The native starter skips the lock when you pass `-data-dir`, so separate data
directories can run side by side.

The native starter also shows:

- **A menu bar.** `desktop.go` builds it from `mygo.NewMenu`: **File** has
  **Choose folder...** (`Ctrl/Cmd+O`) and **Start import** (`Ctrl/Cmd+I`),
  then the standard Edit and Window menus. Menu items call the same methods as
  the buttons.
- **A notification** when an import finishes or fails while the window is not
  in front. Clicking it brings the window forward. Nothing is shown where the
  system has no notification service or the user has declined them.
- **A deep link**, `<app-slug>://import?folder=/path`. It selects the folder and
  brings the window forward; the user still starts the import. The scheme is
  listed under `urlSchemes` in `mygo.json`, which registers it when the app is
  installed. A packaged build registered another way can call
  `mygo.App.RegisterURLScheme`.

For an app that opens files, list the types in `fileAssociations` in
`mygo.json` and handle them with `mygo.App.OnOpenFile`, registered before
`Run`. With the single instance lock, files opened while the app runs reach
the first instance.

## Platform support

The native starter builds with `CGO_ENABLED=0` for Linux, macOS and Windows on
amd64 and arm64. CI runs the Go tests on Linux, macOS and Windows, and builds
the examples and freshly generated projects on macOS and Windows.

CI does not open a window, so check window behaviour, dialogs, dark mode, file
drops and packaging on each platform you ship to. Signing and notarisation need
your own certificates.

## Inspect native views through MCP

Generated native projects include a headless MCP harness for their real view:

```sh
go run . -mcp 127.0.0.1:8080
```

From this checkout, use `go run ./examples/framework-native -mcp 127.0.0.1:8080`.
Connect an MCP client using Streamable HTTP to `http://127.0.0.1:8080/mcp`.
Ask it to list sessions, inspect the view, click **Toggle compact spacing**,
and capture a screenshot. Stop the harness with Ctrl+C.

The harness reuses the desktop view and Onevra theme with independent in-memory
state; it does not open a window or load or save preferences. Restart to reset it.
Extend `nativeFixture` in `mcp.go` with test state and services as your view grows.
Only an explicit loopback IP and port are accepted. The endpoint has no
authentication, so keep it local.

MyGo MCP operates on isolated native fixtures. It cannot control running windows,
OS dialogs, or webviews. The web starter's authenticated service MCP server is
separate. See the [MyGo MCP agent guide](https://github.com/auron-labs/mygo/blob/main/mygomcp/docs/AGENT_GUIDE.md)
for tools and observation rules. The included MCP integration test covers
discovery, inspection, checkbox interaction, screenshots, fixture isolation,
and shutdown over a real loopback connection.

## Adding a feature

Run `framework make feature Bookmark` in a native project. It writes three
files and changes nothing else, so there are no adapters to regenerate:

```text
bookmark.go                                          model, store and view
bookmark_test.go                                     store and view tests
database/migrations/<sequence>_create_bookmark_records.sql
```

`BookmarkStore` (GORM over the shared pool) creates and lists records, and
`bookmarkView` is a Onevra view with a text box, an **Add** button and the
record list; the button runs the store call from its click callback, outside
view construction. The files are the starting point for your own code. Wire the
view in by creating `newBookmarkStore(db.GORM)`, loading it, and calling
`bookmarkView.view` from your screen. Existing files are never overwritten. A
web project (no `mygo.json`) still gets the web feature scaffold.

## Reusing the packages in a separate application

Generated applications import the framework packages from
`github.com/auron-labs/mygo/framework`, so they are versioned with Go modules
and update with `go get`:

```sh
go get github.com/auron-labs/mygo@latest
go mod tidy
```

`framework new` pins the release the CLI was installed from; a CLI built from a
checkout uses `main`. To develop an application against a local framework
checkout, create it with `framework new NAME --framework ../mygo`,
which adds a `replace` directive. Import `.../settings` and a store such as
`.../settings/sqlite` or `.../settings/jsonfile` directly in any other
application. The JSON-file store keeps one human-readable object and has no
interprocess lock: sequential writers share the file, overlapping writers are
last-complete-rename-wins, and applications needing coordinated multi-writer
transactions should use SQLite.

Use MyGo's native `ui.View` for window content and native `mygo.json`
configuration for packaging. The framework's `onevra/components` and
`onevra/shells` packages supply native controls and window shells. Onevra and
`mygomcp` share the framework's release tags and MyGo requirement. Go selects
the higher MyGo requirement if the application requests another version, so
verify the UI and framework packages together when upgrading.

## Current CLI boundary

`framework new` creates the web starter; `framework new NAME --native` creates
the native starter. For native projects identified by `mygo.json`, `framework
dev`, `build`, `doctor`, `devices`, and `publish` skip web adapter generation.
Web projects retain generation, except for `framework devices`, which only
lists devices and generates nothing. Both delegate through `go tool mygo`.

The native starter intentionally uses direct Go calls and typed settings.
Framework web/MCP adapter generation targets the web starter, so in a native
project `framework generate` and `framework make service`, `request`, `model`
and `command` stop with an error and write nothing. Generate locales with `go
tool mygo generate`. `framework make migration` works in both. `framework make
feature NAME` detects a native project by its `mygo.json` and writes a native
feature instead; see [Adding a feature](#adding-a-feature).

Native dependencies still need their target-platform review. In particular,
MyGo's packager builds with cgo disabled; an application using a cgo-backed
storage engine must use a cgo-enabled Go build or provide a separate packaging
step. The example itself adds no cgo dependency.
