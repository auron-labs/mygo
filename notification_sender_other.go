//go:build !(darwin && !ios)

package mygo

import "github.com/auron-labs/mygo/internal/platform"

func enableNotificationSenders() {}

func notificationSendersSupported(platform.Backend) bool { return false }
