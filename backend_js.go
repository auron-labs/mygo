//go:build js

package mygo

import (
	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/internal/web"
)

func newBackend() platform.Backend { return web.New() }

func systemFileManager() platform.FileManager { return nil }
