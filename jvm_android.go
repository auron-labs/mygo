package mygo

import "github.com/auron-labs/mygo/internal/mobile"

func javaVM() uintptr { return mobile.JavaVM() }

func androidContext() uintptr { return mobile.AppContext() }
