//go:build ios || android

package datadir

import "github.com/auron-labs/mygo"

// phoneUserData resolves the sandboxed per-application data directory. It is
// compiled only on phones so headless desktop and wasm packages never link the
// MyGo application runtime.
func phoneUserData() (string, error) {
	return mygo.App.Path(mygo.PathUserData)
}
