package main

import (
	mygomcp "github.com/auron-labs/mygo/mygomcp"
	"github.com/auron-labs/mygo/onevra/theme"
)

func fixture() mygomcp.Fixture {
	return mygomcp.Fixture{
		Name: appName, Width: 1000, Height: 760,
		Factory: func() (func(), func(), error) {
			s := newScreen(newRecording())
			return func() { theme.Apply(); s.view() }, s.close, nil
		},
	}
}
