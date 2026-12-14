//go:build ios || android

package mygo

import (
	"github.com/auron-labs/mygo/internal/mobile"
	"github.com/auron-labs/mygo/internal/platform"
)

func newBackend() platform.Backend { return mobile.New() }

func systemFileManager() platform.FileManager { return nil }
