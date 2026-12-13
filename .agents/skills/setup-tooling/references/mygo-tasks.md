# MyGo Task Set

Use for a MyGo desktop app: a Go module with `mygo.json` or `mygo.config.ts`. Every MyGo project gets the same tasks, so `mise run build` and `mise run build:install` behave the same in each app on macOS, Linux, and Windows. This set takes the place of the [standard task set](mise-config.md#standard-task-set) where the two differ.

## Tasks

| Task | Purpose | Definition |
| --- | --- | --- |
| `deps` | Install every dependency from the lockfiles | `mise.toml`: `go mod download`, plus the frontend's frozen install in a web project |
| `dev` | Run from source with live reload | `mise.toml`: `go tool mygo dev` |
| `test` | Run the tests against an empty home directory | [`assets/mygo/mise-tasks/test`](../assets/mygo/mise-tasks/test) |
| `check`, `fix` | Lint and format | As in the standard task set |
| `build` | Build the app and everything it ships for this machine into `build/<os>-<arch>/`, signed on macOS | [`assets/mygo/mise-tasks/build/_default`](../assets/mygo/mise-tasks/build/_default) |
| `build:cli` | Build the project's command-line tools into the app's resources; only when it has any | [`assets/mygo/mise-tasks/build/cli`](../assets/mygo/mise-tasks/build/cli) |
| `build:install` | Run `build`, then install the app and its command-line tools for the current user | [`assets/mygo/mise-tasks/build/install`](../assets/mygo/mise-tasks/build/install) |

- `mygo build` compiles and packages in one step, so `build` is also the packaging task. Do not add a separate `dist`.
- `build:install` takes the place of `install`. A MyGo project defines no `install` task, which also keeps `mise install`, mise's own tool installer, unambiguous.
- Output is `build/<os>-<arch>/`, such as `build/darwin-arm64/`. MyGo always adds the architecture to the directory name.

One-command tasks live in `mise.toml`:

```toml
[tasks.deps]
description = "Install all project dependencies"
run = "go mod download"

[tasks.dev]
description = "Run the app from source with live reload; on macOS, signed so it keeps its permissions"
run = "go tool mygo dev"
```

Copy the file tasks into `.mise/tasks/` with the same relative paths (`build/_default` is the `build` task), keep them executable, and replace the placeholders in the scripts and their `#MISE description` lines:

| Placeholder | Replace with |
| --- | --- |
| `My App` | `name` in the MyGo configuration |
| `my-app` | its `slug`; by default the name in lower case with hyphens |
| `MYAPP` | the app's environment-variable prefix, such as `BLUELINE` |
| `my-cli`, `./cmd/my-cli` | each command-line tool and its package |
| `clis=""` | the tools `build:cli` builds, such as `clis="my-cli"` |

Set `"out": "build"` in the MyGo configuration, whose default is `dist`, so a release build that calls `mygo build` directly writes to the same directory. Update `.gitignore` and any CI artifact paths that named the old directory.

Use the project's pinned CLI in `dev` and `build`:

- **Native project:** `go tool mygo`, which needs the MyGo CLI as a `tool` in `go.mod`. Do not `go run` the CLI's import path.
- **mygo-framework project:** `go tool framework`, with the same subcommands and flags.
- **Web project:** `bunx mygo`, or the package manager the project already uses.

## Other Components

`build` produces everything the app ships, not only its main executable.

- **Command-line tools:** `build:cli` builds each one into `resources/<os>-<arch>/`. MyGo ships that directory inside the app and signs the programs in it, so the tool lands in `build/<os>-<arch>/` beside the executable on Linux and Windows and in `Contents/Resources` of the bundle on macOS. Add one `go build` line per tool, and ignore the built files in `.gitignore`.
- **One place builds them:** set `buildCommand` in the MyGo configuration to `mise run build:cli`, after an existing frontend build with `&&`. `mygo build` then runs it for `build` and for the release workflow alike. Do not also list it in the `build` task's `depends`.
- **In development:** when the running app starts the tool, give `dev` `depends = ["build:cli"]`; `mygo dev` does not run `buildCommand`.
- **Anything else** the app needs at run time, such as an embedded web build or a helper in another language, gets its own `build:<name>` task joined into `buildCommand` the same way.
- `build:cli` builds for this machine. A release build for several platforms runs it once per target with `GOOS` and `GOARCH` set.

Leave `build:cli`, the `buildCommand` change, and `clis` out of a project with no command-line tool.

## Installing

`build:install` depends on `build`, then installs what it produced:

| System | App | Command-line tools |
| --- | --- | --- |
| macOS | Replaces `My App.app` in `MYAPP_APP_DIR`, by default `/Applications` | Links from the installed bundle's `Contents/Resources` |
| Linux | The build's `install.sh` installs into `~/.local/my-app.app` with the desktop entry | Links from `~/.local/my-app.app` |
| Windows (Git Bash) | Runs the per-user installer silently | Copies from `build/windows-<arch>/` |

Tools go into `MYAPP_BIN_DIR`, by default `~/.local/bin`. The task warns when that directory is not on `PATH`; it does not edit shell startup files. Nothing needs `sudo`.

## Signing On macOS

macOS keeps what the user allowed an app (Screen Recording, Accessibility, Keychain "Always Allow") by its signing identity. An ad hoc signature changes with every build, so an ad hoc app asks again after each one. `build` therefore signs with the developer's **Apple Development** identity, as Xcode signs Debug builds, and `build:install` installs that signed bundle.

- Resolve the identity in `build`, never in `build:install`, so a built app and an installed one carry the same signature.
- `build` reads `MYAPP_SIGN_IDENTITY` first, then finds the identity in the keychain, and passes `-skip-notarize` because notarization needs a Developer ID. `mygo dev` finds the identity itself.
- Do not write a personal identity into the MyGo configuration. `macos.signingIdentity` and `macos.notarize` describe the release build.
- Sign by the certificate's SHA-1 hash, as the template does. `codesign` rejects a name that two certificates share.
- Without an identity the template warns and builds as the configuration says. A free certificate comes from Xcode: Settings > Accounts > Manage Certificates.

## Migrating Existing Tasks

Rename a task with every `depends`, hook, CI step, and document that calls it.

| Existing task | Becomes |
| --- | --- |
| `dist`, `package`, or another task that runs `mygo build` | `build` |
| `install` or `local-install` that installs the app | `build:install` |
| `install` that only fetches dependencies | `deps` |
| `build` that only compiles into `bin/` with `go build` | Removed. Point `run` at `go run`, and keep a build other tasks need under `build:<name>` |

Keep project-specific steps the old tasks carried, such as build-time values passed through `MYGO_LDFLAGS`, when moving them into the templates.

## Optional Tasks

Add these only when the project uses the feature.

| Task | Command | When |
| --- | --- | --- |
| `vet` | `go tool mygo vet .` | Native UI: Go vet plus frame-lifetime checks. Call it from `check` as well |
| `doctor` | `go tool mygo doctor` | Checks the machine for the toolchain, webview, NSIS, and signing tools |
| `generate` | `go tool mygo generate` | A web frontend or `i18n` catalogs whose generated files are committed |
| `i18n:check` | `go tool mygo i18n check -generated` | `i18n` in the configuration |

## Verify

- Lint the file tasks with the project's shell checks, then run `mise tasks` and confirm each task is listed with its description.
- Run `mise run test` and `mise run build`. Confirm `build/<os>-<arch>/` holds only the current version's packages, and each command-line tool where the table above says.
- Do not run `mise run build:install` unless the user asked: it replaces the installed app.
- On a Mac, `codesign -dv --verbose=2 "build/darwin-<arch>/My App.app"` must show `Authority=Apple Development: …` and a `TeamIdentifier`, not `Signature=adhoc`.
- Signing cannot be checked from Linux or Windows, and each system's install branch only on that system. Report what was not run.

## Sources

Adapted from the `mygo` skill's mise task reference (version 1.3.0, local, MIT). MyGo v0.12.0: [CLI](https://github.com/auron-labs/mygo/blob/v0.12.0/docs/cli.md) and [distribution guide](https://github.com/auron-labs/mygo/blob/v0.12.0/docs/distribution.md). The templates' Linux branches were run against a native MyGo project; their macOS and Windows branches follow the same sources and have not been executed.
