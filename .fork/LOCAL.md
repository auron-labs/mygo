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

- Paths: `internal/gpu/metal/`, `internal/gpu/d3d11/d3d11.go`, `internal/scene/scene.go`, `ui/window.go`, `ui/occluded_test.go`
- Check: `go test ./internal/gpu/... ./ui`
- Upstream changes: prefer upstream's implementation where it fixes the same behaviour; drop the local one then. `windowHost.capture` also builds a frame again when the last drew masks for itself alone (`rt.transient`, `rt.partTransient`), which upstream's atlas check does not cover; `TestCaptureAfterAnotherWindowsMasks` checks it.

## Web view side buttons on macOS

A mouse's back and forward buttons over a web view reach the surface as `KeyBack` and `KeyForward`.

- Paths: `internal/darwin/webview.go`
- Check: manual, on macOS: press a mouse's side buttons over a web view.
- Upstream changes: prefer upstream's implementation where it does the same.


## Thin frameless windows on Windows

A frameless window that cannot be resized, minimized or maximized is a `WS_POPUP` without caption or frame, so it can be thinner than a title bar (Windows keeps overlapped windows at least `SM_CYMIN` tall). webar's bars depend on it.

- Paths: `internal/windows/window.go` (`styles`), `internal/windows/styles_test.go`
- Check: `GOOS=windows go vet ./internal/windows`; on Windows, `go test -run TestFixedFramelessWindowIsAPopup ./internal/windows` and a 24px frameless window shows 24px tall.
- Upstream changes: take upstream's changes to window styles and keep this case.

## Repository tooling

Dependabot opens one grouped weekly pull request (`.github/dependabot.yml`), and the agent skills live in `.agents/skills` and `.claude/skills`.

- Paths: `.github/dependabot.yml`, `.agents/skills/`, `.claude/skills/`
- Check: none
- Upstream changes: skip changes to these paths.

## Middle-drag column selection in the code editor

A middle-button drag in the code editor selects columns, with a caret on every non-empty line (ending at the line's end when it is shorter) and none on empty lines.

- Paths: `ui/editor/editor.go` (`gesture.button`, `gesture.nonEmpty`), `ui/editor/input.go` (`pointerDown`, `columnSelect`, `pointerMove`), `ui/editor/editor_test.go`, `docs/ui/code-editor.md`
- Check: `go test ./ui/editor`
- Upstream changes: port upstream's changes to multi-cursor input (`MultiCursorModifier`) onto this gesture; keep the middle drag.

## Module path

The fork's module is `github.com/auron-labs/mygo`, not `github.com/egoist/mygo`, so upstream's commits are applied with the path rewritten, not cherry-picked as they are (a plain cherry-pick conflicts on most import blocks). The rewrite keeps `/releases/` URLs, which fetch upstream's prebuilt assets, other repositories such as `github.com/egoist/mygo-showcase`, and the credit to upstream in `README.md`; `.fork/` is never rewritten. The Kotlin package of a native module follows its import path (`com.github.auron_labs.mygo`), and so does its JNI name (`com_github_auron_1labs_mygo`). Replay a commit from its full sha, keeping its author, date and message and the `(cherry picked from commit ...)` line that marks it as accounted for:

```sh
SHA=<full upstream sha>
git show --format= $SHA | perl -pe 's{github\.com/egoist/mygo(?![\w-])(?!/releases/)}{github.com/auron-labs/mygo}g; s{com\.github\.egoist\.mygo}{com.github.auron_labs.mygo}g; s{com/github/egoist/mygo}{com/github/auron_labs/mygo}g; s{com_github_egoist_mygo}{com_github_auron_1labs_mygo}g' | git apply --3way --index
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
