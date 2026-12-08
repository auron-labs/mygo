# Local changes

## Several documents in one window

`DocumentsOptions.Window` lets a window show several open documents one at a time, as tabs do (`Document.Select`, `OnSelect`, `OnClosed`); `DocumentsOptions.KeepWindow` keeps a window open after its last document closes. Folio depends on both.

- Paths: `document.go`, `document_flow.go`, `document_test.go`, `docs/documents.md`
- Check: `go test -run Document .`
- Upstream changes: port upstream's changes to documents onto these options; keep both options' behaviour.

## Rich text task boxes

`richtext.Theme.CheckboxOutline` draws tasks done as outlined boxes with a check in the `Checkbox` color.

- Paths: `ui/richtext/theme.go`, `ui/richtext/paint.go`
- Check: `go test ./ui/richtext`
- Upstream changes: take upstream's changes to the paint code and keep this option.

## Rendering fixes ahead of upstream

Metal keeps canvases' textures through an idle trim, a window paints again for a capture whose masks another window drew over, and `MYGO_ATLAS_LOG=1` logs the atlas generations of Direct3D frames.

- Paths: `internal/gpu/metal/`, `internal/gpu/d3d11/d3d11.go`, `internal/scene/scene.go`, `ui/window.go` (`windowHost.capture`), `ui/occluded_test.go`
- Check: `go test ./internal/gpu/... ./ui`
- Upstream changes: prefer upstream's implementation where it fixes the same behaviour; drop the local one then. `windowHost.capture` also paints again when the last frame drew masks for itself alone (the root node's `fleeting`), which upstream's atlas check does not cover; `TestCaptureAfterAnotherWindowsMasks` checks it.

## Web view side buttons on macOS

A mouse's back and forward buttons over a web view reach the surface as `KeyBack` and `KeyForward`.

- Paths: `internal/darwin/webview.go`
- Check: manual, on macOS: press a mouse's side buttons over a web view.
- Upstream changes: prefer upstream's implementation where it does the same.


## Thin frameless windows on Windows

A frameless window that cannot be resized, minimized or maximized is a `WS_POPUP` without caption or frame, so it can be thinner than a title bar (Windows keeps overlapped windows at least `SM_CYMIN` tall). webar's bars depend on it.

- Paths: `internal/windows/window.go` (`styles`), `internal/windows/styles_test.go`, `internal/windows/window_frame_test.go` (`TestFramelessWindowDrawingAll`: such a window is a popup with a shadow or rounded corners too, which upstream's is not)
- Check: `GOOS=windows go vet ./internal/windows`; on Windows, `go test -run 'TestFixedFramelessWindowIsAPopup|TestFramelessWindowDrawingAll' ./internal/windows` and a 24px frameless window shows 24px tall.
- Upstream changes: take upstream's changes to window styles and keep this case, in upstream's tests of the styles too. Upstream makes a frameless window without a shadow a popup itself (`drawsAll`): once the apps that need thin windows set `DisableShadow`, drop this change.

## Repository tooling

Dependabot opens one grouped weekly pull request (`.github/dependabot.yml`), and the agent skills live in `.agents/skills` and `.claude/skills`.

- Paths: `.github/dependabot.yml`, `.agents/skills/`, `.claude/skills/`
- Check: none
- Upstream changes: skip changes to these paths.

## Releases and workflows

A release is a tag of the Go module in a version line of the fork's own, which release-please makes through `auron-labs/release-actions`; nothing is published to npm, and `mygo.Version` and the npm packages' versions stay upstream's. Upstream's workflows that feed its website and its npm packages are not here: `bench.yml`, `comparison.yml`, `contributors.yml`, `website.yml`, and its `release.yml`, replaced by the fork's.

- Paths: `.github/workflows/release.yml`, `release-please-config.json`, `.release-please-manifest.json`, `.goreleaser.yaml`, `CHANGELOG.md`, `framework/internal/generator/project.go` (`Version`)
- Check: `goreleaser check`
- Upstream changes: skip changes to the five workflows above, and take the rest of an upstream release commit (`mygo.Version`, the `package.json` versions, `bun.lock`). Port changes to `ci.yml`. Skip upstream's pinning of `go get`, `go run` and `go install` to `@v<mygo.Version>` (in `mygo init` and in the install passages of the docs and the website): that version is upstream's, which the fork's module does not tag, so they stay on `@latest`. Never push upstream's `v*` tags to origin: their commits declare upstream's module path, and Go resolves `@latest` to the highest release tag.

## The web template runs the CLI as a Go tool

`mygo init`'s web project has the CLI as a tool of its module, like the native one, and its `package.json` scripts run `go tool mygo`: upstream's template installs the npm `mygo-cli`, whose build creates and builds apps on upstream's module. `mygo.config.ts` is a plain default export, without `defineConfig`, so it imports nothing from `mygo-cli`.

- Paths: `cmd/mygo/init.go` (`templateData`, `runInit`), `cmd/mygo/template/web/package.json.tmpl`, `cmd/mygo/template/web/mygo.config.ts.tmpl`, `cmd/mygo/cli_test.go` (`TestTemplate`), `docs/configuration.md` (the examples), `docs/github-actions.md` (the NSIS cache), `docs/architecture.md` (`init`), and the same passages of `docs-zh/configuration.md` and `docs-zh/github-actions.md`
- Check: `go test -run TestTemplate ./cmd/mygo`
- Upstream changes: take upstream's changes to the template and `init`, and keep the scripts on `go tool mygo` and the configuration free of `mygo-cli`. `moduleSpecifier`, which upstream uses for `-mygo` checkouts' `defineConfig`, is gone here.

## Documentation for the fork

The entry points say what the fork is and how to install it: its CLIs run with Go (`go run`, `go tool mygo`, `go tool framework`), not from upstream's npm `mygo-cli`, and its releases and workflows are the fork's.

- Paths: `README.md`, `CONTRIBUTING.md`, `AGENTS.md`, `docs/README.md` (the introduction, "The framework"), `docs/getting-started.md` and `docs/cli.md` ("Install"), `docs/github-actions.md` ("With release-actions"), `docs/architecture.md` ("Benchmarks", "Comparison with other frameworks", "Releasing"), and the same passages of `docs-zh/getting-started.md` and `docs-zh/cli.md`
- Check: none
- Upstream changes: port upstream's changes around these passages and keep them. `website/`, `benchmarks/` and the rest of `docs/` and `docs-zh/` are upstream's, taken as they are.

## Middle-drag column selection in the code editor

A middle-button drag in the code editor selects columns, with a caret on every non-empty line (ending at the line's end when it is shorter) and none on empty lines.

- Paths: `ui/editor/editor.go` (`gesture.button`, `gesture.nonEmpty`), `ui/editor/input.go` (`pointerDown`, `columnSelect`, `pointerMove`), `ui/editor/editor_test.go`, `docs/ui/code-editor.md`
- Check: `go test ./ui/editor`
- Upstream changes: port upstream's changes to multi-cursor input (`MultiCursorModifier`) onto this gesture; keep the middle drag.

## Module path

The fork's module is `github.com/auron-labs/mygo`, not `github.com/egoist/mygo`, so upstream's commits are applied with the path rewritten, not cherry-picked as they are (a plain cherry-pick conflicts on most import blocks). The rewrite keeps `/releases/` URLs, which fetch upstream's prebuilt assets, other repositories such as `github.com/egoist/mygo-showcase`, and the credit to upstream in `README.md` and `CONTRIBUTING.md`; `.fork/` is never rewritten. Regular expressions that spell the path escaped (`github\.com\/egoist\/mygo`) are rewritten too. The Kotlin package of a native module follows its import path (`com.github.auron_labs.mygo`), and so does its JNI name (`com_github_auron_1labs_mygo`). Replay a commit from its full sha, keeping its author, date and message and the `(cherry picked from commit ...)` line that marks it as accounted for:

```sh
SHA=<full upstream sha>
git show --format= $SHA | perl -pe 's{github\.com/egoist/mygo(?![\w-])(?!/releases/)}{github.com/auron-labs/mygo}g; s{com\.github\.egoist\.mygo}{com.github.auron_labs.mygo}g; s{com/github/egoist/mygo}{com/github/auron_labs/mygo}g; s{com_github_egoist_mygo}{com_github_auron_1labs_mygo}g; s{github\\\.com\\/egoist\\/mygo}{github\\.com\\/auron-labs\\/mygo}g' | git apply --3way --index
{ git log -1 --format=%B $SHA; echo; echo "(cherry picked from commit $SHA)"; } | git commit -F - --author="$(git log -1 --format='%an <%ae>' $SHA)" --date="$(git log -1 --format=%aI $SHA)"
```

- Paths: `go.mod` and every Go import, `cmd/mygo` (the `-X github.com/auron-labs/mygo.production=1` flag), `packages/cli/index.js`, the Kotlin of `native/internal/roundtrip` and `plugins/sqlite/internal/sqlitecore`
- Check: `git grep -nI 'egoist/mygo' -- ':!.fork'` lists only `/releases/` URLs, other repositories and the credit; `go build ./... && go test ./internal/nativegen`
- Upstream changes: use the pipeline above instead of `upstream apply`'s plain cherry-pick; when `git apply --3way` leaves conflicts, resolve them on the rewritten text. Skip no part of an upstream change for this rule.

## Fork-only trees

`framework/` (the app framework, its `framework` CLI and project generator), `onevra/` (a component library on `ui`), `mygomcp/` (an MCP server for driving apps), `examples/framework-*/` and `docs/framework/` come from the former `mygo-framework` repository. Generated apps build with the fork's CLI (`go tool mygo`), not the npm `mygo-cli`, because only the fork's CLI sets `-X github.com/auron-labs/mygo.production=1`; they keep the npm `mygo-runtime`.

- Paths: `framework/`, `onevra/`, `mygomcp/`, `examples/framework-*/`, `docs/framework/`, `.github/workflows/framework-phones.yml`
- Check: `go test ./framework/... ./onevra/... ./mygomcp/... ./examples/framework-...`, and `MYGO_GENERATOR_ACCEPTANCE=1 go test -count=1 ./framework/internal/generator`
- Upstream changes: upstream never touches these. When an upstream change to the APIs of `mygo` or `ui` breaks them, fix them in the same replay.

## The terminal's foreground program

`Terminal.Foreground` names the program a shell in the terminal runs in front of it (as "vim"), and `Terminal.ForegroundArgs` gives its arguments, through `pty`'s `Foreground`, `ProcessName` and `ProcessArgs` on each platform (none on Windows).

- Paths: `plugins/terminal/terminal.go` (`Foreground`, `ForegroundArgs`, `foreground`), `plugins/terminal/internal/pty/`, `plugins/terminal/terminal_test.go`, `go.mod` (`golang.org/x/sys` direct)
- Check: `go test ./plugins/terminal/...`
- Upstream changes: take upstream's changes to the terminal and its pty, keeping these methods; prefer upstream's API if it adds the same.

## CI

`ci.yml` runs the cross-platform builds and vets as a matrix with Go's caches kept per job, and the framework's commands delegate to `go tool mygo`, web projects included. A few tests that only checked constants or logged numbers are gone or benchmarks (`BenchmarkValueFrameRetainedHeap`).

- Paths: `.github/workflows/ci.yml`, `framework/internal/cli/mygo.go`, `ui/api_bench_test.go`, `ui/layout_bench_test.go`, `internal/windows/apps_match_test.go`
- Check: none
- Upstream changes: port upstream's changes to `ci.yml` onto the matrix; take upstream's changes to these tests as they come.

## Migration and vetting diagnostics

`mygo vet` always attempts the native-UI checks after `go vet`, in text and JSON modes, so a Go analyzer failure cannot hide independent UI findings; both classes make the command fail. `migrate-ui` treats predecessor module imports (`github.com/egoist/mygo`, `github.com/oneo-me/onevra/source`, and `github.com/auron-labs/mygo-framework`) as an explicit precondition failure instead of reporting `nothing to migrate`, and its syntax migration adds `TODO(mygo 1.0)` notes where `&x` is still passed to a fork Onevra constructor whose parameter is now `*ui.Signal[T]`.

- Paths: `cmd/mygo/vet.go`, `cmd/mygo/vet_test.go`, `cmd/mygo/migrate_ui.go`, `cmd/mygo/migrate_ui_test.go`, `internal/uimigrate/legacy.go`, `internal/uimigrate/legacy_test.go`, `internal/uimigrate/onevra.go`, `internal/uimigrate/onevra_test.go`, `internal/uimigrate/migrate.go`
- Check: `go test ./internal/uimigrate ./cmd/mygo -run 'TestVet|TestMigrateUI|TestOnevraSignal|TestLegacy'`
- Upstream changes: prefer upstream implementations that report the same complete diagnostics; keep the fork's legacy-module diagnostic and Onevra TODO table because upstream has neither fork.

## Per-target build preparation command

`buildTargetCommand` is an opt-in configuration key for target-specific command-line tools: unlike `buildCommand`, which still builds the frontend once, it runs before each concrete compile with `GOOS` and `GOARCH` in its environment. Universal macOS expands to `arm64` and `amd64`, browser builds use `js/wasm`, and phone builds use each concrete Go architecture.

- Paths: `cmd/mygo/config.go`, `cmd/mygo/build.go`, `cmd/mygo/proc.go`, `cmd/mygo/web.go`, `cmd/mygo/ios.go`, `cmd/mygo/android.go`, `cmd/mygo/build_target_test.go`, `cmd/mygo/cli_test.go`, `packages/cli/index.d.ts`, `docs/configuration.md`, `docs-zh/configuration.md`
- Check: `go test ./cmd/mygo -run 'TestBuildTargetCommand|TestConfigTypes'`
- Upstream changes: port upstream build/config changes without moving frontend work into `buildTargetCommand`; prefer an upstream equivalent if it appears with the same concrete-target semantics.

## Starter and documentation corrections

The native CLI starter declares `linux.webview: false` because it opens no web view, so Linux packaging and doctor do not require WebKitGTK. The embedded-webview example and web-view threading documentation now say bound methods run on goroutines and commit shared native-UI state through the window update queue or another main-thread mechanism. The Linux renderer text says Vulkan, the migration guide notes GTK 4.14/WebKitGTK 6.0, and the web template points to `mygo.config.ts`.

- Paths: `cmd/mygo/template/native/mygo.json.tmpl`, `cmd/mygo/template/web/main.go.tmpl`, `examples/embed-webview/main.go`, `examples/embed-webview/notes.html`, `docs/ui/web-view.md`, `docs-zh/ui/web-view.md`, `docs/ui/README.md`, `docs-zh/ui/README.md`, `docs/ui/migration.md`, `cmd/mygo/cli_test.go`
- Check: `go test ./examples/embed-webview ./cmd/mygo -run TestBuildLinuxSlug`
- Upstream changes: take upstream wording or templates where they make the same correction; keep the native starter's `webview: false` unless the starter embeds a web view.
