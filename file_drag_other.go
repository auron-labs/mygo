//go:build !(darwin && !ios) && !(windows && (amd64 || arm64))

package mygo

import "github.com/auron-labs/mygo/internal/platform"

var fileDragStarter = func(platform.Surface) platform.FileDrag {
	return nil
}
