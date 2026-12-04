//go:build js

package web

import "github.com/auron-labs/mygo/internal/platform"

func (app) AddRecentDocument(string) error      { return errUnsupported }
func (app) ClearRecentDocuments() error         { return errUnsupported }
func (app) SetJumpList(platform.JumpList) error { return errUnsupported }
