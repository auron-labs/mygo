//go:build ios

package mobile

import (
	"github.com/auron-labs/mygo/internal/kqueue"
	"github.com/auron-labs/mygo/internal/platform"
)

func (*Backend) NewFileWatch(notify func(platform.FileWatchNotice)) (platform.FileWatch, error) {
	return kqueue.New(notify)
}
