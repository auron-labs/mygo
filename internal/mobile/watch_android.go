//go:build android

package mobile

import (
	"github.com/auron-labs/mygo/internal/inotify"
	"github.com/auron-labs/mygo/internal/platform"
)

func (*Backend) NewFileWatch(notify func(platform.FileWatchNotice)) (platform.FileWatch, error) {
	return inotify.New(notify)
}
