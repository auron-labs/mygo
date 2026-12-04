//go:build !ios && !android

package datadir

import "errors"

// phoneUserData is unreachable on desktop and wasm because their data paths are
// derived from the operating system's user directories. Keep the same function
// available so shared code does not import the phone runtime.
func phoneUserData() (string, error) {
	return "", errors.New("application data path is available only on iOS and Android")
}
