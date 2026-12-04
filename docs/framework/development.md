# Development and releases

## Set up a checkout

Install [mise](https://mise.jdx.dev/getting-started.html) and Git, then run from
the repository root:

```sh
mise trust
mise install
mise run install
mise exec -- hk install --mise
```

`mise.toml` pins Go, Bun, Node, hk, and the tools used by the existing hooks.
TypeScript, Vite, and MyGo CLI stay in the Bun dependency graph. Node runs the
package CLI launchers; Bun owns dependency installation and frontend scripts.
No shell configuration changes are needed to run mise tasks.

The pre-commit hook applies the configured Go formatting, lint fixes, module
tidying, and repository hygiene checks to matching staged files. It stashes
unstaged changes to protect partial commits. The commit-msg hook requires a
conventional commit header, such as `feat: add bookmarks` or `fix: close storage`.
Tests run separately from pre-commit.

## Check and build changes

| Command | Purpose |
| --- | --- |
| `mise run test` | Run Go tests and Bun frontend tests |
| `mise run typecheck` | Check frontend types |
| `mise run check` | Run the configured hk checks across the repository |
| `mise run fix` | Apply configured fixes across the repository |
| `mise run check:generated` | Detect stale framework-owned adapters |
| `mise run build:web` | Typecheck and build the frontend |
| `mise run build` | Package the reference desktop app through MyGo |

Desktop development and packaging also need the native libraries required by
MyGo on your operating system. Run `mise exec -- go run ./framework/cmd/framework doctor`
to inspect those requirements. CI runs checks, generated-file verification,
tests, and the frontend build on Linux; it does not launch or package a desktop
window.

Phone builds are checked by the `Phones` workflow, which generates a web and a
native starter and builds both with `framework build`, unsigned or debug-signed:
`-platform android` on Linux with the Android SDK, NDK and a JDK, and
`-platform ios/simulator` on macOS with Xcode. Because the starters link the
framework with cgo, the builds also compile `onevra` and `mygomcp` for the
phone. The workflow runs on pull requests that touch the CLI, the generator,
`onevra`, `mygomcp` or the Go module files, weekly on Mondays, and on demand
from the Actions tab, so other pull requests stay fast. To run it locally with
the toolchain installed:

```sh
mise exec -- env MYGO_PHONE_BUILD_PLATFORM=android go test -run '^TestGeneratedPhoneBuilds$' -v ./internal/generator
```

For the opt-in fresh-project acceptance flow, run:

```sh
mise exec -- env MYGO_GENERATOR_ACCEPTANCE=1 go test -run '^TestGeneratedProjectAcceptance$' -v ./internal/generator
```

This creates a disposable project, installs its dependencies, generates a
feature and both adapter layers, then tests and builds it. It requires access
to the pinned Go and Bun dependencies.

## Change native starter messages

The native starter's messages are in
`internal/generator/_native/locales/en.json`, and `locales/` holds the same
catalog for `examples/framework-native`. After editing the starter's catalog, copy it and
regenerate the Go accessors with the MyGo version pinned in `go.mod`:

```sh
cp internal/generator/_native/locales/en.json locales/en.json
mise exec -- go run github.com/auron-labs/mygo/cmd/mygo generate internal/generator/_native
cp internal/generator/_native/locales/catalog_gen.go locales/catalog_gen.go
```

Generated native projects run the same generator as `go tool mygo generate`.

The sidebar variant (`framework new NAME --native --shell sidebar`) is an overlay,
`internal/generator/_native_sidebar/`: its files replace the files with the same
path in `_native/` and add the rest. It has its own `locales/en.json`, which must
contain every key of the plain catalog because the shared files still use them.
Regenerate `catalog_gen.go` the same way, with the sidebar catalog in a scratch
directory that has the starter's `mygo.json`. `examples/framework-native` mirrors only the
plain starter. Changes to the plain `main.go` need mirroring in the overlay's.

The native starter's `_native/mise.toml` pins Go and `golangci-lint` for the
generated CI workflow. Keep its Go version equal to the one in
`_native/go.mod.tmpl`; a test checks this. Keep the starter's
`_native/.golangci.yml` aligned with the shared lint rules in the repository's
`.golangci.yml`.

## Prepare a release

[Release Please](https://github.com/googleapis/release-please-action) owns the
framework changelog, `vX.Y.Z` tags, and GitHub Releases. The manifest starts at
the existing `v0.0.1` tag; the bootstrap commit limits the first automated
changelog to changes after that tag. The private Notes frontend and generated
starter metadata do not represent separately published packages.

After these files are committed and pushed to `main`, the release workflow uses
the built-in `GITHUB_TOKEN`. In the repository's Actions settings, allow GitHub
Actions to create and approve pull requests. Organization policy must also
permit the workflow's write permissions.

Use conventional commits for releasable changes: `feat:`, `fix:`, or a breaking
change such as `feat!: change the generator API`. Squash merging keeps the
commit history and changelog clear. Release Please opens or updates a release
pull request when releasable commits reach `main`. Review its version and
changelog, then merge it to create the tag and GitHub Release. The workflow can
also be started manually from the Actions tab.

The default token does not trigger other workflows for bot-created release
pull requests. If CI is required before merging one, run CI manually with
`workflow_dispatch` on the release branch. See the action's
[token behavior](https://github.com/googleapis/release-please-action#github-credentials).

Releases contain source archives. Install the framework CLI from a checkout
using the README instructions. No registry publishing, binary upload, desktop
signing, or installer publication is configured.

## Regenerate the TypeScript client

`src/mygo.ts` is generated by `bun run generate` (`go tool mygo`, pinned by the
module's tool line). Copy the result to `internal/generator/_template/src/mygo.ts`
so new projects get the same client. Since MyGo 0.9 the client uses `bind()`,
so calls can be cancelled with an `AbortSignal`, for example
`Notes.list.with({ signal })`. This is not adopted in the app UI yet.
