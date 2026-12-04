//go:build darwin && !ios

package e2e

import (
	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/internal/darwin"
	"github.com/auron-labs/mygo/transfer"
)

func dropNativeData(w *mygo.Window, x, y float64, d transfer.Data, ops transfer.Operation) (operation transfer.Operation, dropped, supported bool) {
	mygo.RunOnMain(func() { operation, dropped = darwin.TestDropData(w.NativeHandle(), x, y, d, ops) })
	return operation, dropped, true
}
