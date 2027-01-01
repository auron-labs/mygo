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

Metal, Vulkan and Direct3D 11 keep live canvases' textures through an idle trim, as nothing can draw their content again, a window paints again for a capture whose masks another window drew over, and `MYGO_ATLAS_LOG=1` logs the atlas generations of Direct3D frames.

- Paths: `internal/gpu/metal/`, `internal/gpu/d3d11/d3d11.go`, `internal/gpu/vulkan/vulkan.go` (`releaseImages`), `TestIdleTrimKeepsCanvases`, `internal/scene/scene.go`, `ui/window.go` (`windowHost.capture`), `ui/occluded_test.go`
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

Dependabot opens one grouped weekly pull request (`.github/dependabot.yml`), `.blueline/` holds Blueline's models of the code, and agent skills and settings (`.agents/`, `.claude/`) are not tracked, upstream's `.claude/settings.json` among them.

- Paths: `.github/dependabot.yml`, `.blueline/`, `.agents/`, `.claude/`
- Check: `git ls-files .agents .claude` prints nothing
- Upstream changes: skip changes to these paths; take upstream's `.gitignore` changes, keeping out lines that un-ignore `.agents` or `.claude`.

## Releases and workflows

A release is a tag of the Go module in a version line of the fork's own, which release-please makes through `auron-labs/release-actions`; nothing is published to npm, and `mygo.Version` and the npm packages' versions stay upstream's. Upstream's workflows that feed its website and its npm packages are not here: `bench.yml`, `comparison.yml`, `contributors.yml`, `website.yml`, and its `release.yml`, replaced by the fork's.

- Paths: `.github/workflows/release.yml`, `release-please-config.json`, `.release-please-manifest.json`, `.goreleaser.yaml`, `CHANGELOG.md`, `framework/internal/generator/project.go` (`Version`)
- Check: `goreleaser check`
- Upstream changes: skip changes to the five workflows above, and take the rest of an upstream release commit (`mygo.Version`, the `package.json` versions, `bun.lock`). Port changes to `ci.yml`. Skip upstream's pinning of `go get`, `go run` and `go install` to `@v<mygo.Version>` (in `mygo init` and in the install passages of the docs, the website and `packages/cli/README.md`): that version is upstream's, which the fork's module does not tag, so they stay on `@latest`. Never push upstream's `v*` tags to origin: their commits declare upstream's module path, and Go resolves `@latest` to the highest release tag.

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

A middle-button drag in the code editor selects columns, with a caret on every non-empty line (ending at the line's end when it is shorter) and none on empty lines. Linux's PRIMARY selection is pasted as a middle click is released, not on the press, and not after a drag (`PrimaryPasteOnRelease`).

- Paths: `ui/primaryselection.go` (`pastePrimary`), `ui/input.go` and `ui/engine.go` (`releasePaste`), `ui/editor/mount.go` (`PrimaryPasteOnRelease`), `ui/export_test.go`, `ui/primaryselection_editor_test.go`, `ui/editor/editor.go` (`gesture.button`, `gesture.nonEmpty`), `ui/editor/input.go` (`pointerDown`, `columnSelect`, `pointerMove`), `ui/editor/editor_test.go`, `docs/ui/code-editor.md`
- Check: `go test ./ui/editor && go test -run PrimarySelectionCodeEditor ./ui`
- Upstream changes: port upstream's changes to multi-cursor input (`MultiCursorModifier`) onto this gesture; keep the middle drag.

## Module path

The fork's module is `github.com/auron-labs/mygo`, not `github.com/egoist/mygo`, so upstream's commits are applied with the path rewritten, not cherry-picked as they are (a plain cherry-pick conflicts on most import blocks). The rewrite keeps `/releases/` URLs, which fetch upstream's prebuilt assets, other repositories such as `github.com/egoist/mygo-showcase`, and the credit to upstream in `README.md` and `CONTRIBUTING.md`; `.fork/` is never rewritten. Regular expressions that spell the path escaped (`github\.com\/egoist\/mygo`) are rewritten too. The Kotlin package of a native module follows its import path (`com.github.auron_labs.mygo`), and so does its JNI name (`com_github_auron_1labs_mygo`). The rewrite renames no files: move new Kotlin sources from `com/github/egoist/mygo` to `com/github/auron_labs/mygo` by hand. Replay a commit as a three-way merge between its parent and itself, both rewritten, keeping its author, date and message and the `(cherry picked from commit ...)` line that marks it as accounted for. Rewriting the patch and applying it does not work: `git apply --3way` fails on hunks whose context names the module.

```sh
SHA=<full upstream sha>
rewrite() { perl -pe 's{github\.com/egoist/mygo(?![\w-])(?!/releases/)}{github.com/auron-labs/mygo}g; s{com\.github\.egoist\.mygo}{com.github.auron_labs.mygo}g; s{com/github/egoist/mygo}{com/github/auron_labs/mygo}g; s{com_github_egoist_mygo}{com_github_auron_1labs_mygo}g; s{github\\\.com\\/egoist\\/mygo}{github\\.com\\/auron-labs\\/mygo}g'; }
tree() { # the tree of $1, the files the commit changes rewritten
  export GIT_INDEX_FILE=$(mktemp -u)
  git read-tree "$1"
  git diff --name-only --no-renames $SHA^ $SHA | grep -vx 'cmd/mygo/migrate_ui\(_test\)\?\.go' | while read -r f; do
    read -r mode _ blob _ < <(git ls-tree "$1" -- "$f") || continue
    git cat-file blob $blob | grep -qI egoist && git update-index --cacheinfo $mode,$(git cat-file blob $blob | rewrite | git hash-object -w --stdin),"$f"
  done
  git write-tree; unset GIT_INDEX_FILE
}
base=$(git commit-tree $(tree $SHA^) -m base)
git cherry-pick -n $(git commit-tree $(tree $SHA) -p $base -m theirs)
{ git log -1 --format=%B $SHA; echo; echo "(cherry picked from commit $SHA)"; } | git commit -F - --author="$(git log -1 --format='%an <%ae>' $SHA)" --date="$(git log -1 --format=%aI $SHA)"
bun .claude/skills/maintain-github-fork/scripts/upstream.ts scrub
```

The rewrite leaves partial paths in strings, such as `"egoist/mygo/ui/"` matched against a function's name in `ui/tester.go`: change those by hand where the check below lists them.

Conflicts in generated files (`internal/uimigrate/uiapi.go`, the wire code of `internal/mobile`) are resolved by regenerating them.

- Paths: `go.mod` and every Go import, `cmd/mygo` (the `-X github.com/auron-labs/mygo.production=1` flag), `packages/cli/index.js`, the Kotlin of `native/internal/roundtrip` and `plugins/sqlite/internal/sqlitecore`
- Check: `git grep -nI 'egoist/mygo' -- ':!.fork'` lists only `/releases/` URLs, other repositories, the credit and the old paths `migrate-ui` recognises (`cmd/mygo/migrate_ui.go` and its test, which are never rewritten); `go build ./... && go test ./internal/nativegen`
- Upstream changes: use the commands above instead of `upstream apply`'s plain cherry-pick. Check changes to `cmd/mygo/migrate_ui.go` and its test by hand, as they keep the old paths. Skip no part of an upstream change for this rule.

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

## Terminal command events

`terminal.Options.OnCommand` reports shell commands from OSC 133 C and D markers, with their command lines (`cmdline` or `cmdline_url`) and finish statuses, for local shells and `Conn` sources. The zsh shell integration emits the typed command line; when Powerlevel10k emits its own integration marks, the integration uses those and suppresses only its empty-prompt C/D pair. A job's unfinished program statuses (OSC 7501) end as the shell takes the terminal back from it (`shellTookBack`); finished ones stay. `Mirror`'s synthetic C and D row marks carry `aid=mygo-mirror`, which the tracker suppresses as command events while retaining their prompt-row semantics. `ShellStatus` and `OnShellStatus` (upstream's) read the same markers, also when only `OnCommand` is set (idle or running, last exit code), and zsh's directory report (OSC 7) skips subshells, command substitutions and redirected output.

- Paths: `plugins/terminal/terminal.go` (`Options.OnCommand`, `Options.OnShellStatus`, `events`, `write`, `fire`), `plugins/terminal/osc133.go` (`promptTracker`, `ShellStatus`, and the OSC 7501 of upstream's `OnProgramStatus`), `plugins/terminal/shell_status_test.go`, `plugins/terminal/shell_integration.go`, `plugins/terminal/mirror.go`, their tests, `docs/plugins/terminal.md`, `docs-zh/plugins/terminal.md`
- Check: `go test ./plugins/terminal`
- Upstream changes: take upstream's changes to the terminal, shell integration and mirror, keeping this callback and the mirror's marker suppression; upstream's `promptTracker` is in `shell_integration.go`, so port its changes to `osc133.go`, whose OSC payloads are bounded by `maxOSCPayload` rather than 64 bytes; prefer upstream's API if it adds the same.

## `mygo vet` reports both checks

`mygo vet` runs its native UI checks when `go vet` fails too, reports both and exits non-zero if either does.

- Paths: `cmd/mygo/vet.go`, `cmd/mygo/vet_test.go`
- Check: `go test -run Vet ./cmd/mygo`
- Upstream changes: port upstream's changes to `vet` and keep both checks running; prefer upstream's implementation where it does the same.

## `migrate-ui` on old module paths

When `migrate-ui` changes nothing and a file imports a module the fork's packages came from (`github.com/egoist/mygo`, `github.com/oneo-me/onevra/source`, `github.com/auron-labs/mygo-framework`), it says the import paths must be rewritten first and fails, instead of printing `nothing to migrate`.

- Paths: `cmd/mygo/migrate_ui.go` (`oldModulePaths`, `oldModuleImport`), `cmd/mygo/migrate_ui_test.go`
- Check: `go test -run MigrateUI ./cmd/mygo`
- Upstream changes: port upstream's changes to the command and keep this case.

## The native template needs no web view

`mygo init`'s native project sets `linux.webview` to false, so `mygo doctor` and its Linux packages do not ask for WebKitGTK.

- Paths: `cmd/mygo/template/native/mygo.json.tmpl`, `cmd/mygo/cli_test.go` (`TestNativeTemplate`)
- Check: `go test -run TestNativeTemplate ./cmd/mygo`
- Upstream changes: take upstream's changes to the template and keep this setting.

## `migrate-ui` notes pointers given to Onevra

`migrate-ui` leaves a TODO where old code passes `&x` to a function of `onevra/components` (and its `chat` and `command` packages) that now takes a `*ui.Signal`.

- Paths: `internal/uimigrate/onevra.go` (`onevraSignals`), `internal/uimigrate/onevra_test.go`, `internal/uimigrate/migrate.go` (the call of `onevraArgs` in `leftovers`)
- Check: `go test -run Onevra ./internal/uimigrate`
- Upstream changes: port upstream's changes to `leftovers` and keep the call.

## Bound methods in the web view docs

The web view page and `examples/embed-webview` say that bound methods run on goroutines, and change signals through `Window.Update`.

- Paths: `docs/ui/web-view.md`, `docs-zh/ui/web-view.md`, `examples/embed-webview/`
- Check: `go vet ./examples/embed-webview`
- Upstream changes: prefer upstream's text and example once they say the same.

## Corrections to upstream's text

The native UI docs say Linux draws with Vulkan, the migration guide mentions the move to GTK 4.14 and WebKitGTK 6.0, and the web template's `main.go` points to `mygo.config.ts`.

- Paths: `docs/ui/README.md`, `docs/ui/migration.md`, `docs-zh/ui/README.md`, `docs-zh/ui/migration.md`, `cmd/mygo/template/web/main.go.tmpl`
- Check: none
- Upstream changes: prefer upstream's text once it says the same.

## A build command per target

`targetBuildCommand` runs before `mygo build` packages each desktop target, with `GOOS` and `GOARCH` set, so an app can build helper programs into its platform resources. `buildCommand` still runs once per build.

- Paths: `cmd/mygo/config.go` (`TargetBuildCommand`), `cmd/mygo/build.go` (`runBuild`), `cmd/mygo/target_command_test.go`, `packages/cli/index.d.ts`, `docs/configuration.md`, `docs/cli.md` ("mygo build"), `docs/distribution.md` ("Building programs per target"), and the same passages of `docs-zh/`
- Check: `go test -run 'TestTargetBuildCommand|TestConfigTypes' ./cmd/mygo`
- Upstream changes: port upstream's changes to the build around the command; prefer upstream's option if it adds the same, and keep apps' configurations working.

## CI

`ci.yml` runs the cross-platform builds and vets as a matrix (its `vet` job, one entry for Android's vet and one for other platforms), tests in shards (macOS in one job; Linux and Windows in core, tools and gui jobs, the tools' packages named by `TOOLS_PACKAGES`), and skips release pull requests (`release-please--*`), each job with a Go cache of its own scope (upstream's `.github/actions/setup-go`), its `Modernize` step (`go fix -diff`) runs for every platform of the `vet` job but Android and other platforms, filtering the browsers' packages as the vet does, and the framework's commands delegate to `go tool mygo`, web projects included. The framework, onevra and mygomcp are kept `go fix`-clean too. A few tests that only checked constants or logged numbers are gone or benchmarks (`BenchmarkValueFrameRetainedHeap`).

- Paths: `.github/workflows/ci.yml`, `.github/workflows/framework-phones.yml`, `.github/actions/setup-go/action.yml`, `framework/internal/cli/mygo.go`, `ui/api_bench_test.go`, `ui/layout_bench_test.go`, `internal/windows/apps_match_test.go`
- Check: none
- Upstream changes: port upstream's changes to `ci.yml` onto the matrix (upstream's `build` job is the fork's `vet` job); take upstream's changes to these tests as they come.

## Scroll containers keep to their axes

A box scrolls only the axes its overflow names: a vertical `ScrollView` with content wider than itself has `ScrollState.MaxX` 0, and `ScrollTo` leaves its `X` at 0. Onevra's `ScrollView` depends on it.

- Paths: `ui/layout.go` (`arrange`, where it records `contentW` and `contentH`), `ui/scroll_axes_test.go`
- Check: `go test -run TestScrollViewKeepsToItsAxis ./ui && go test -run TestScrollViewAxes ./onevra/components`
- Upstream changes: prefer upstream's implementation where the check passes; drop the local one then.

## Shell integration for every major shell

`terminal.Options.ShellIntegration` makes zsh, bash, Git Bash, fish, PowerShell and `cmd.exe` report their directory (OSC 7, or OSC 9;9 for cmd) and mark prompts and commands (OSC 133 A–D), without modifying the user's startup files and surviving a profile sourced again; `ShellIntegrationExcept` leaves chosen shells alone, and `Dir` gives Windows paths (drives and shares) without a leading slash. Upstream integrates zsh alone.

- Paths: `plugins/terminal/shell_integration.go`, `plugins/terminal/shell_integration_test.go`, `plugins/terminal/terminal.go` (`Options.ShellIntegrationExcept`, `Dir`), `docs/plugins/terminal.md`, `docs-zh/plugins/terminal.md` ("ShellIntegration")
- Check: `go test ./plugins/terminal`
- Upstream changes: take upstream's changes to zsh's integration into the per-shell setup and keep the other shells; prefer upstream's implementation for a shell it integrates the same way.

## Slow frame reports

`ui.OnSlowFrame(threshold, fn)` calls `fn` with a `ui.FrameTiming` (total and per-phase times, draw path) after any window's frame that took at least `threshold`, without `MYGO_FRAME_STATS`; frames of `ui.Render` and `ui.Recorder` are not reported. Apps report slow frames from the field with it (the framework's `errorreport`).

- Paths: `ui/framestats.go` (`FrameTiming`, `OnSlowFrame`, `frameStats.quiet`, `drawPath`), `ui/engine.go` (`engine.offscreen`, `frame`), `ui/render.go`, `ui/recorder.go`, `ui/framestats_test.go`, `docs/ui/rendering.md`, `internal/uimigrate/uiapi.go` (generated: `go test ./internal/uimigrate -update`)
- Check: `go test -run SlowFrame ./ui`
- Upstream changes: take upstream's changes to frame stats and keep the hook; regenerate `uiapi.go` instead of resolving conflicts in it.

## Slow interaction reports

`ui.OnSlowInteraction(threshold, fn)` calls `fn` with a `ui.Interaction` when a click, tap or key that an element acted on took at least `threshold` to show its result, waiting for the fetches it started (`NewAsync`) and for work held with `Context.HoldInteraction`; an app that never sets it follows nothing. `platform.RoleName` names accessibility roles for automation and these reports. The framework's `errorreport/uireport` sends them.

- Paths: `ui/interaction.go`, `ui/interaction_test.go`, `ui/async.go`, `ui/engine.go` (`engine.inter`, `frame`), `ui/input.go` (`event`, `click`), `internal/platform/access.go` (`RoleName`), `plugins/automation/`, `internal/uimigrate/uiapi.go` (generated: `go test ./internal/uimigrate -update`)
- Check: `go test -run 'Interaction' ./ui && go test ./internal/platform ./plugins/automation`
- Upstream changes: take upstream's changes to events, clicks and async fetches and keep the hook's calls; regenerate `uiapi.go` instead of resolving conflicts in it.

## Homebrew casks

`macos.homebrew` has `mygo build` write a Homebrew cask of the disk images (`<cask>.rb`), which `-upload` publishes with them, and generated projects carry a `homebrew.yml` workflow that commits it to the tap once the release is published. `-upload` also publishes the macOS installer package, except one signed for the Mac App Store. AppImages (`"appimage"` in `linux.formats`) are upstream's, which replaced the fork's own.

- Paths: `cmd/mygo/homebrew.go`, its tests, `cmd/mygo/build.go` (`runBuild`: `writeCask`, `shipped`), `cmd/mygo/publish.go` (`uploads`, `shipped`, `storeInstaller`, `uploadHeader`, `contentTypes`), `cmd/mygo/config.go` (`MacOS.Homebrew`, `validateHomebrew`), `packages/cli/index.d.ts`, `framework/internal/generator/_native/.github/workflows/homebrew.yml` and `_template/`'s, `docs/distribution.md`, `docs/github-actions.md`, `docs/configuration.md`, `docs/updates.md`
- Check: `go test -run 'TestAppImage|TestLinuxFormats|TestCask|TestValidateHomebrew|TestConfigTypes|Checksum' ./cmd/mygo`
- Upstream changes: port upstream's changes to packaging and uploads around these; prefer upstream's option if it adds the same, and keep apps' configurations working.

## macOS popover tests wait for the popover to open

A click that the macOS GUI tests make on a flyout's popover waits until it has finished animating in (`popoverDidShow:`), as a click on it before reaches nothing. `macos-tests.sh` runs the whole macOS test suite.

- Paths: `internal/darwin/popover.go` (`popoverOpened`), `internal/darwin/testhooks.go` (`TestPopoverOpening`), `internal/darwin/window.go`, `internal/e2e/hooks_darwin_test.go` (`waitOnScreen`), `macos-tests.sh`
- Check: `MYGO_E2E=1 go test ./internal/e2e` on macOS
- Upstream changes: prefer upstream's implementation where it makes the tests wait for the popover the same way; drop the local one then.

## Retail barcodes and the torch in the camera plugin

`camera.Options.Formats` chooses the codes `OnCode` is told of (QR, EAN-13, EAN-8, UPC-A, UPC-E; QR alone by default), `Code.Format` says which was read, and `Camera.SetTorch` lights the torch (`errors.ErrUnsupported` without one). Reading barcodes without QR codes, the camera zooms to where its lens focuses on one. Android reads barcodes in 1440x1080 frames, then at half the size. Apps scan products' boxes with it.

- Paths: `plugins/camera/camera.go`, `plugins/camera/ios/CameraPlugin.swift`, `plugins/camera/android/CameraPlugin.kt`, `examples/mobile/main.go`, `docs/mobile/plugins.md`
- Check: `GOOS=android GOARCH=arm64 CGO_ENABLED=1 go vet ./plugins/camera` (with the NDK's clang); manual, on a phone: `examples/mobile` reads an EAN-13 code and lights the torch.
- Upstream changes: take upstream's changes to the camera and keep the formats and the torch, with `Code.Format` set by `ReadCodes` too (`QR`); prefer upstream's API if it adds the same.

## Paste on a password's caret

A finger tapping the caret of a password input again shows the edit menu, as it does for other inputs. Upstream asks the input method's client for the selection, which passwords do not have.

- Paths: `ui/touch_text.go` (`caretSelection`, `textDown`, `textTapped`), `ui/touch_more_test.go`
- Check: `go test -run TestTouchEditMenuOnPassword ./ui`
- Upstream changes: prefer upstream's implementation where the check passes; drop the local one then.

## Growing text is shaped again only at its end

A text that grows at its end, as a reply streamed into a panel, keeps the lines before the last two of its last paragraph and shapes only the rest, on every platform, in any style and script but those read right to left or with OpenType features (which layout may drop for the whole text). Streaming a long reply stays cheap.

- Paths: `internal/text/layout.go` (`grownFrom`, `hasRTL`, `keptGlyphs`, `LayoutInto`, `LayoutFrom`, `populateLayout`, `populateLayoutOnce`), `ui/text.go` (`shape`), `internal/text/grow_test.go`, `ui/textgrow_bench_test.go`
- Check: `go test -run Growing ./internal/text`
- Upstream changes: upstream keeps lines on Windows alone, for paragraphs of one span (`stableLines`): skip changes to that and take its test cases; prefer upstream's implementation once it covers as much.

## Phone sheets fit their content

`SheetOptions.FitContent` makes a `ui/mobile` sheet hug its content plus the bottom safe inset, up to `MaxDetent` of the window (0.9 by default), scrolling past it. A sheet's content ends at the visible edge of its current detent (above the safe area), so a scrolling list in a half-open sheet reaches its last row, which upstream's `hidden` box now does.

- Paths: `ui/mobile/sheet.go`, `ui/mobile/sheet_more_test.go`, `ui/mobile/mobile_test.go`, `docs/mobile/interface.md`
- Check: `go test -run 'TestSheet' ./ui/mobile`
- Upstream changes: take upstream's changes to sheets and keep `FitContent`; prefer upstream's option if it adds the same.

## `Tester.Focus` finds the control

`ui.Tester.Focus` looks at every match, not only the first: it prefers a text input, skips matches with nothing to focus (a label named like its field), and skips a focusable container (a `Router` page titled like its button) for a control inside it.

- Paths: `ui/tester.go` (`Focus`), `ui/tester_find_test.go`
- Check: `go test -run TestTesterFocus ./ui`
- Upstream changes: take upstream's changes to the tester and keep this choice of target; prefer upstream's implementation where the check passes.

## Content above a list's rows

`ListElement.Leading(el)` puts an element above row 0 inside a `ui.List`'s scroll content, scrolling with the rows while the list stays virtual and keeps `EndReached`, `ScrollTo`, `FollowEnd`, sticky headers and its empty state.

- Paths: `ui/list_leading.go`, `ui/list_leading_test.go`, `ui/layout.go`, `ui/virtual.go`, `docs/ui/list.md`, `internal/uimigrate/uiapi.go` (generated: `go test ./internal/uimigrate -update`)
- Check: `go test -run Leading ./ui`
- Upstream changes: take upstream's changes to lists and keep `Leading`; prefer upstream's API if it adds the same; regenerate `uiapi.go` instead of resolving conflicts in it.

## The phone's model and name, and TVs

`mygo.Device` gives the phone's model (iOS marketing names, Android's manufacturer and model) and its name where the system allows, through the host message `DeviceInfo`. `Device.IsTV` tells Android TV, Google TV and Fire TV, from the `TV` field of the host message `AppInfo`.

- Paths: `device.go`, `device_test.go`, `internal/mobile/device.go`, `internal/mobile/device_test.go`, `internal/mobile/wire/` (`DeviceInfo`, generated: `go generate ./internal/mobile/wire`), `internal/mobile/ios/Sources/MyGoHost/Host.swift`, `internal/mobile/android/.../HostImpl.kt`, `internal/platform/platform.go` (`DeviceBackend`), `docs/mobile/plugins.md`, `docs-zh/mobile/plugins.md`
- Check: `go test -run Device . ./internal/mobile`
- Upstream changes: take upstream's changes to the wire messages and the hosts, regenerating the wire code, and keep `DeviceInfo` and `AppInfo`'s `TV`; prefer upstream's API if it adds the same.

## `Tester.Click` hits what takes the press

`ui.Tester.Click` chooses among every match the one that handles the press (a real handler or a web view before selectable text), then one that takes the focus, then plain text, and returns an error rather than clicking text in place of a control it cannot reach. `RightClick` keeps the choice by reach alone.

- Paths: `ui/tester.go` (`clickTarget`, `clickReaches`, `clickTargetByReach`, `textSelectionTarget`, `rightClickTarget`), `ui/tester_find_test.go`, `docs/ui/testing.md`
- Check: `go test -run 'Tester' ./ui`
- Upstream changes: take upstream's changes to the tester and keep this ranking; prefer upstream's implementation where the check passes.

## Layouts are safe across goroutines

The layouts the text system shares may have their caret and selection methods called from any goroutine: caret geometry is kept in the layout's side record, not its lines, under `caretMu`.

- Paths: `internal/text/caret.go` (`caretMu`), `internal/text/edit.go`, `internal/text/layout.go` (`layoutExtra`, `caretOf`)
- Check: `go test -race -run TestShapeTextOnOtherGoroutines ./ui`
- Upstream changes: take upstream's changes to carets onto `caretOf` and the locked methods (inside the package, call the unlocked `caretAt` and its like); prefer upstream's implementation if it makes layouts safe itself.

## Media keys in native UI

`ui.KeyMediaPlayPause`, `KeyMediaNext`, `KeyMediaRewind` and the other `KeyMedia` keys reach `OnKey` and `Shortcut` from TV remotes and keyboards on Android, browsers, Windows and Linux.

- Paths: `ui/keys.go`, `internal/platform/surface.go`, `internal/mobile/surface.go`, `internal/mobile/keyplace_test.go`, `internal/mobile/android/.../SurfaceWindow.kt`, `internal/web/surface.go`, `internal/web/web_test.go`, `internal/windows/surface.go`, `internal/linux/surface.go`, `docs/ui/input.md`, `docs-zh/ui/input.md`, `internal/uimigrate/uiapi.go` (generated: `go test ./internal/uimigrate -update`)
- Check: `go test -run TestHardwareKeyPlaces ./internal/mobile`
- Upstream changes: prefer upstream's keys if it adds the same; regenerate `uiapi.go` instead of resolving conflicts in it.

## Password managers fill sign-in forms on phones

A `ui.TextInput` marked as a username, email, password or new password is offered to the phone's password manager with the others of its form: Android sees virtual autofill children, iOS real `UITextField`s under the surface. Covered, clipped and read-only fields stay in the session, a filled value keeps to `MaxLength`, and exiting fields leave with their inputs.

- Paths: `ui/autofill.go`, `ui/autofill_test.go`, `ui/engine.go`, `ui/keyboard.go`, `ui/textedit.go`, `ui/textedit_paint.go`, `ui/textinput.go`, `ui/touch_text.go`, `ui/webview.go`, `internal/platform/surface.go` (`AutofillSurface`), `internal/mobile/autofill.go`, `internal/mobile/wire/` (generated: `go generate ./internal/mobile/wire`), `internal/mobile/ios/Sources/MyGoHost/AutofillFields.swift`, `SurfaceWindow.swift` and `SurfaceWindow.kt`, `docs/mobile/interface.md`, `docs/ui/text-input.md`
- Check: `go test -run Autofill ./ui ./internal/mobile`; manual, on phones: `examples/mobile`'s sign-in screen is filled.
- Upstream changes: take upstream's changes to text inputs and the hosts, keeping what the hosts are told of marked inputs, and place web views and marked inputs by the same `placeBox` (`ui/webview.go`); regenerate the wire code; prefer upstream's API if it adds the same.

## Hidden windows of native UI are ready on phones

A window of native UI made `Hidden` on a phone is ready to show as soon as it is made, so an app that shows it from `OnReadyToShow`, as the framework's native starters do, is not left blank.

- Paths: `window.go`, `content_test.go`, `docs/windows.md`, `docs-zh/windows.md`
- Check: `go test -run 'Hidden|Ready' .`
- Upstream changes: prefer upstream's implementation where it does the same.

## Phones by name in tests, and flows

`devices` holds phones' screens as data, which `ui.Tester`, the MCP server's fixtures and `mygo_set_viewport` take by name, and `apptest/flow` walks an app through a journey, headless or attached to a device.

- Paths: `devices/`, `apptest/flow/`, `internal/fake`, `mygomcp/`, `docs/mobile/interface.md`, `docs/plugins/automation.md`, and the same passages of `docs-zh/`
- Check: `go test ./devices/... ./apptest/... ./mygomcp/...`
- Upstream changes: take upstream's changes to `apptest` and the fake backend and keep these working.

## Faster image scaling on the CPU

On amd64 the CPU renderer blends scaled images' channels at once in SSE2, byte for byte what the Go code draws, and `Image.TakeRGBA` converts a frame in its own memory.

- Paths: `internal/raster/image_scale.go`, `internal/raster/texels_amd64.go`, `texels_amd64.s`, `texels_other.go`, `internal/raster/transform.go`, `internal/raster/raster.go` (`TakeRGBA`), `ui/render.go`, `ui/tester.go`, `ui/window.go`
- Check: `go test ./internal/raster`
- Upstream changes: take upstream's changes to what is drawn into both the Go code and the assembly; prefer upstream's implementation where it is as fast.

## Discarded canvases are freed

A `Canvas` whose paths spilled into a layer is collected once dropped: each scene that is not a window's owns its spill images (`Scene.NextSpillImage`), and the layer keeps only its buffers after the paint.

- Paths: `internal/scene/scene.go`, `internal/scene/spill_test.go`, `ui/path_spill.go`, `ui/path_spill_test.go`, `ui/canvas.go`, `ui/effect.go`, `ui/paint.go`, `ui/richtext_blur.go`
- Check: `go test -run Spill ./ui ./internal/scene`
- Upstream changes: take upstream's changes to spilled paths and keep canvases collectable; prefer upstream's implementation where the checks pass.

## iOS builds on Linux

`mygo build -platform ios` builds, signs and `mygo publish -platform ios` uploads device IPAs on Linux with apple-cross-action v2, checking the provisioning profile against the PKCS#12 identity (`MYGO_IOS_CERTIFICATE`) before it compiles. On macOS the Xcode workflow is unchanged.

- Paths: `cmd/mygo/ios_cross.go`, `cmd/mygo/ios_cross_test.go`, `cmd/mygo/ios.go`, `cmd/mygo/store.go`, `cmd/mygo/build.go`, `cmd/mygo/config.go`, `cmd/mygo/doctor.go`, `cmd/mygo/mobile_modules.go`, `cmd/mygo/uti_other.go`, `packages/cli/index.d.ts`, `docs/mobile/building.md`, `docs/cli.md`, `docs/configuration.md`, `docs/architecture.md` ("Phones")
- Check: `go test -run 'IOS|Cross|TestConfigTypes' ./cmd/mygo`
- Upstream changes: port upstream's changes to iOS packaging, signing and publishing onto both hosts; prefer upstream's implementation if it builds for iOS on Linux itself.

## A toast's time left

`ui.ToastParts.OnTime` tells a toast's look how long it shows and how much is left as its time starts, stops and runs on. Onevra's `ToastOptions.Countdown` draws it.

- Paths: `ui/toast.go`, `docs/ui/toast.md`, `internal/uimigrate/uiapi.go` (generated: `go test ./internal/uimigrate -update`)
- Check: `go test -run Toast ./ui ./onevra/components`
- Upstream changes: take upstream's changes to toasts and keep `OnTime`; prefer upstream's API if it adds the same; regenerate `uiapi.go` instead of resolving conflicts in it.

## An app's own drag is no file drop on its window

`Window.OnFileDrop` is told only of files dragged from outside the app; an element's `OnFileDrop` takes the files of an in-app drag too.

- Paths: `content.go` (`windowHandler.SurfaceEvent`), `drag_test.go` (`TestOwnDataDragIsNoWindowFileDrop`), `docs/windows.md`
- Check: `go test -run TestOwnDataDragIsNoWindowFileDrop .`
- Upstream changes: take upstream's changes to drags and keep this; prefer upstream's implementation where the check passes.

## Line starts are counted without scanning their chunk

`TextSnapshot.LineRange` and the text editor find the rune a line starts at with `rope.LineStartRunes`, which keeps large texts cheap to edit.

- Paths: `ui/textbuffer.go` (`LineRange`), `ui/textedit.go` (`start`)
- Check: `go test -run 'Text' ./ui`
- Upstream changes: prefer upstream's implementation where it is as fast.
