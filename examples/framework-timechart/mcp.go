package main

import (
	mygomcp "github.com/auron-labs/mygo/mygomcp"
	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func fixture() mygomcp.Fixture {
	return mygomcp.Fixture{
		Name: appName, Width: 1000, Height: 760,
		Factory: func() (func(*ui.Context), func(), error) {
			s := newScreen(newRecording())
			return func(c *ui.Context) { theme.Apply(c); s.view(c) }, s.close, nil
		},
	}
}
