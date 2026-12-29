//go:build flow

package main

import (
	"github.com/auron-labs/mygo/apptest/flow"
	_ "github.com/auron-labs/mygo/plugins/automation"
)

func init() { flow.Install() }
