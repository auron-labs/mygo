//go:build !(darwin && !ios) && !(linux && !android && (amd64 || arm64)) && !(windows && (amd64 || arm64))

package mygo

import "github.com/auron-labs/mygo/internal/platform"

func launchExecutable(string, platform.LaunchOptions) error { return platform.ErrUnsupported }
