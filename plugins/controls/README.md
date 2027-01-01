# controls

The system's own controls for [MyGo](https://github.com/auron-labs/mygo) apps of
native UI: AppKit's on macOS, UIKit's on iOS, their glass buttons included,
Material's on Android, and package `ui`'s elsewhere.

```go
import "github.com/auron-labs/mygo/plugins/controls"

controls.Switch(wifi, "Wi-Fi")
controls.Button("Save", save, controls.ButtonOptions{Look: controls.Prominent})
```

See [the documentation](../../docs/plugins/controls.md), and
`examples/controls`.
