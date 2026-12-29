// Package formfactor tells whether an app lays out for a phone. Apps that
// branch on it rather than on runtime.GOOS also take their phone paths when
// a desktop stands in for a phone, as in a headless flow (apptest/flow).
package formfactor

import (
	"runtime"
	"sync/atomic"
)

var emulated atomic.Value // string

// Phone reports whether the app runs on a phone's system, iOS's or
// Android's, or stands in for one (Emulate).
func Phone() bool {
	s, _ := emulated.Load().(string)
	if s == "" {
		s = runtime.GOOS
	}
	return s == "ios" || s == "android"
}

// Emulate makes Phone answer as on platform, "ios" or "android"; "" goes
// back to the system the app runs on. It is for tests: call it before the
// app reads Phone.
func Emulate(platform string) { emulated.Store(platform) }
