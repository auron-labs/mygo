//go:build windows && (amd64 || arm64)

package e2e

import (
	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/internal/windows"
	"github.com/auron-labs/mygo/transfer"
)

func dropNativeData(w *mygo.Window, x, y float64, d transfer.Data, ops transfer.Operation) (operation transfer.Operation, dropped, supported bool) {
	mygo.RunOnMain(func() { operation, dropped = windows.TestDropData(w.NativeHandle(), x, y, d, ops) })
	return operation, dropped, true
}
