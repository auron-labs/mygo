package desktop

import (
	"context"

	"github.com/auron-labs/mygo/framework/errorreport"

	"github.com/auron-labs/mygo"
)

// ErrorReporting tells pages where to report their errors.
type ErrorReporting struct{}

// NewErrorReporting constructs the service bound to pages.
func NewErrorReporting() *ErrorReporting { return &ErrorReporting{} }

// DSN returns the DSN the application reports errors to, or "" when error
// reporting is off.
func (*ErrorReporting) DSN() string { return errorreport.DSN() }

// ReportCallPanics is a mygo.Middleware that reports a panic in a bound method.
// MyGo recovers such a panic and fails the call with it, so error reporting
// never sees it otherwise. The panic continues to MyGo once the report is sent.
func ReportCallPanics(ctx context.Context, call mygo.CallInfo, next func(context.Context) (any, error)) (any, error) {
	defer errorreport.RecoverAndRepanicWithTags(call.Method, "ipc")
	return next(ctx)
}
