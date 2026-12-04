//go:build darwin && !ios

package darwin

import "github.com/auron-labs/mygo/internal/platform"

// The core reaches a window's input region through the interface alone.
var _ platform.InputRegionWindow = (*window)(nil)
