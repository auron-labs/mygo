//go:build ios || android

package flow

// Install does nothing on a phone, which a flow drives as it is, through
// plugins/automation.
func Install() {}
