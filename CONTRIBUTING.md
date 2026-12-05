# Contributing

This repository is a fork of [MyGo](https://github.com/egoist/mygo) that
follows upstream: its changes are replayed here, and
[.fork/LOCAL.md](.fork/LOCAL.md) lists what the fork changes or adds. The
framework (`framework/`), Onevra (`onevra/`) and MyGo MCP (`mygomcp/`) exist
only here.

## Set up

Install [Go](https://go.dev/dl/) and [Bun](https://bun.sh) at the versions
`go.mod` and `.bun-version` name, or with `mise install`, then:

```sh
bun install
bun run build
```

## Check a change

[AGENTS.md](AGENTS.md) lists every command. The ones most changes need:

```sh
go build ./... && GOOS=linux go build ./... && GOOS=windows go build ./...
go vet ./... && GOOS=linux go vet ./... && GOOS=windows go vet ./...
go test ./...
bun run test && bun run typecheck
```

Read [docs/architecture.md](docs/architecture.md) before changing `mygo`,
`ui` or a backend, and
[docs/framework/development.md](docs/framework/development.md) before
changing the framework.

## Commits and releases

Write commit subjects as
[conventional commits](https://www.conventionalcommits.org), such as
`fix(ui): keep the caret in view` or `feat(framework): add a jobs page`:
release-please builds the changelog and the next version from them, and
`feat!:` marks a breaking change. Merging its release pull request tags and
publishes the release; never tag by hand.

Pull requests fill in the template, its AI disclosure included.
