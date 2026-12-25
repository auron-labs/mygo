<p align="center">
<img width="800" height="360" alt="MyGo!!!!!" src="https://github.com/user-attachments/assets/c3eee9bc-5f22-4032-95b6-776e8381910a" />
</p>

**Desktop apps in Go, with native UI or a web frontend.**

This is [Auron Labs](https://github.com/auron-labs)' fork of
[MyGo](https://github.com/egoist/mygo), kept current with upstream. It is
MyGo under the module path `github.com/auron-labs/mygo`, with:

- **[An application framework](framework/README.md)**: a project layout,
  SQLite persistence with migrations, settings, secrets, logging, error
  reporting, background jobs and generators, behind the `framework` CLI
  that creates, runs and builds apps.
- **[Onevra](onevra/README.md)**: components, themes, shells and icons for
  native UI.
- **[MyGo MCP](mygomcp/README.md)**: tools with which an MCP client
  inspects and drives an app's views.
- A few [changes ahead of upstream](.fork/LOCAL.md), such as several
  documents in one window.

---

Each MyGo window shows one of two kinds of interface, and one app, or one
window, can mix them:

- **A web page**, in the webview the OS already has: WKWebView on macOS,
  WebKitGTK on Linux, WebView2 on Windows. Build the frontend with any web
  tools; it calls your Go code through a TypeScript client generated from it.
- **Native UI**, written in Go alone with package `ui` and
  drawn by MyGo itself on the GPU: no HTML, no JavaScript and no webview, so
  the window opens at once and takes little memory.

Either way, an app is a single Go binary of a few megabytes, focused on low
memory and CPU use.

- **Pure Go, no cgo**: build for every desktop from any machine.
- **Phones too**: the same app on iOS and Android, pages in their web
  views and native UI on their GPUs, with live reload on a simulator,
  an emulator or a device, and builds for the App Store and Google Play.
- **Typed IPC** for pages: bind Go services, stream values through channels
  and send typed events; the TypeScript client is generated from your Go
  code.
- **A Go UI toolkit** for native UI: flexbox and grid layout, widgets, text
  editing with input methods, virtualized lists, SVG icons, animations,
  screen reader support, and views you test without a window; Liquid Glass
  on every platform with the [glass plugin](docs/plugins/glass.md). On
  macOS 26 and later, native glass can also sample a web view beneath it.
  The shader on other platforms samples content drawn in the same frame.
  Native menus and dialogs can appear over embedded web pages.
- **Desktop APIs** for both: windows, menus, tray, dialogs, notifications,
  global shortcuts, deep links, file associations, recent documents, Now
  Playing and the media keys, the system accent color and accessibility
  settings, watching files, and more.
- **Ready to ship**: app bundles and disk images, Windows installers, Debian
  and RPM packages, PKGBUILDs for Arch Linux and a Linux install script, code signing, notarization, and signed
  auto-updates with delta updates and an update window in the manner of
  Sparkle.

A window with a web page, whose frontend calls Go:

```go
type Greeter struct{}

// Greet returns a greeting.
func (Greeter) Greet(name string) string { return "Hello, " + name }

func main() {
	mygo.Bind(Greeter{})
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Hello", URL: "/"})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

```ts
import { Greeter } from "./mygo"; // generated

document.body.textContent = await Greeter.greet("Ada");
```

A window with native UI, whose view runs once and follows the app's state in
signals:

```go
var page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12))

func view() {
	n := ui.NewSignal(0)
	ui.Column().Style(page).Children(func() {
		ui.Textf("%d", n).Style(s.FontSize(40), s.FontWeight(s.Bold))
		ui.PrimaryButton("Increment").OnClick(func() { n.Update(func(v int) int { return v + 1 }) })
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Counter",
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Getting started

You need [Go](https://go.dev/dl/) 1.27.3 or later, and [Bun](https://bun.sh)
for an app with a web frontend.

An app on the framework, with a web frontend:

```sh
go run github.com/auron-labs/mygo/framework/cmd/framework@latest new my-notes
cd my-notes
bun install --frozen-lockfile
go tool framework dev
```

`framework new my-app --native` creates one with native UI instead, which
needs Go alone.

MyGo without the framework, with a web frontend (`-template native` for
native UI, which needs Go alone):

```sh
go run github.com/auron-labs/mygo/cmd/mygo@latest init my-app
cd my-app
bun run dev
```

Apps run the CLIs as Go tools (`go tool mygo`, `go tool framework`), at the
version their `go.mod` pins. The npm package `mygo-cli` is upstream's build
of the CLI and creates apps on upstream's module, not on this fork.

## Documentation

- [MyGo](docs/README.md): windows, native UI, the frontend, menus,
  packaging and updates.
- The framework: [its packages and the web starter](framework/README.md),
  [native apps](docs/framework/native.md),
  [recipes](docs/framework/recipes.md) and
  [phones](docs/framework/mobile.md).
- [Releasing an app with GitHub Actions](docs/github-actions.md).

## Versions

Releases are tagged `vX.Y.Z` here, in a version line of the fork's own:
see the [releases](https://github.com/auron-labs/mygo/releases).
`mygo.Version`, which `mygo version`
prints, is the upstream MyGo release the fork is based on, and the version
of upstream's npm packages (`mygo-runtime`, the plugins') that apps
install.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT
