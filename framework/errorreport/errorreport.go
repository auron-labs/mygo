// Package errorreport sends unexpected errors and panics, with stack traces,
// to Sentry. Nothing is initialised or sent unless a DSN is configured: a DSN
// compiled in with
// -ldflags "-X github.com/auron-labs/mygo/framework/errorreport.buildDSN=...",
// which always wins, or else SENTRY_DSN in the process environment.
package errorreport

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/auron-labs/mygo/framework/datadir"

	"github.com/getsentry/sentry-go"
)

const (
	dsnEnvironment = "SENTRY_DSN"
	flushTimeout   = 2 * time.Second
)

// buildDSN is set at build time. A build that has one reports to it whatever
// the environment says, so a packaged application cannot be redirected.
var buildDSN string

// dsn is the DSN the client was initialised with; empty while reporting is off.
var dsn atomic.Pointer[string]

// disabled is the user's choice to stop sending reports; see SetEnabled.
var disabled atomic.Bool

// tracing says Init enabled performance tracing.
var tracing atomic.Bool

// redactor is resolved on first use rather than at init: MyGo's Android host
// sets HOME and the XDG directories after package init.
var redactor = sync.OnceValue(datadir.Redactor)

// Option changes what Init starts.
type Option func(*options)

type options struct {
	tracing    bool
	sampleRate float64
}

// Tracing enables Sentry performance tracing, sampling transactions at
// sampleRate (0–1).
func Tracing(sampleRate float64) Option {
	return func(o *options) { o.tracing, o.sampleRate = true, sampleRate }
}

// Init starts error reporting for release when a DSN is configured. It does
// nothing without one, and leaves reporting off with an error when the DSN is
// invalid.
func Init(release string, opts ...Option) error {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	value := buildDSN
	if value == "" {
		value = os.Getenv(dsnEnvironment)
	}
	if value == "" {
		return nil
	}
	err := sentry.Init(sentry.ClientOptions{
		Dsn:     value,
		Release: release,
		// The SDK defaults to sending the machine's host name, which identifies the user's computer.
		ServerName:            "desktop",
		BeforeSend:            redactPaths,
		EnableTracing:         o.tracing,
		TracesSampleRate:      o.sampleRate,
		BeforeSendTransaction: redactTransaction,
		BeforeBreadcrumb:      redactBreadcrumb,
		// Errors get a stack trace from the SDK; this adds one to panics with a
		// string or other non-error value, which are sent as messages.
		AttachStacktrace: true,
	})
	if err != nil {
		return fmt.Errorf("start error reporting: %w", err)
	}
	dsn.Store(&value)
	tracing.Store(o.tracing)
	return nil
}

// redactPaths keeps the user's name out of reports, and on phones the
// installation-specific data directory too: file errors quote paths.
func redactPaths(event *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	redact := redactor()
	event.Message = redact(event.Message)
	event.Transaction = redact(event.Transaction)
	for i := range event.Exception {
		event.Exception[i].Value = redact(event.Exception[i].Value)
	}
	// A transaction's own description and data, or those of the span an
	// error happened in.
	if trace := event.Contexts["trace"]; trace != nil {
		event.Contexts["trace"] = redactData(redact, trace)
	}
	for _, span := range event.Spans {
		span.Name, span.Description = redact(span.Name), redact(span.Description)
		span.Data = redactData(redact, span.Data)
	}
	// The envelope header repeats the transaction's name where it cannot be
	// edited: a copy of the exported fields leaves the header behind.
	if name := event.GetDynamicSamplingContext()["transaction"]; redact(name) != name {
		clean := &sentry.Event{}
		from, to := reflect.ValueOf(event).Elem(), reflect.ValueOf(clean).Elem()
		for i := range from.NumField() {
			if to.Field(i).CanSet() {
				to.Field(i).Set(from.Field(i))
			}
		}
		return clean
	}
	return event
}

func redactTransaction(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
	if disabled.Load() {
		return nil
	}
	return redactPaths(event, hint)
}

// redactBreadcrumb redacts a breadcrumb as it is recorded: BeforeSend
// does not see them, and log records quote paths.
func redactBreadcrumb(breadcrumb *sentry.Breadcrumb, _ *sentry.BreadcrumbHint) *sentry.Breadcrumb {
	if disabled.Load() {
		return nil
	}
	redact := redactor()
	breadcrumb.Message = redact(breadcrumb.Message)
	breadcrumb.Data = redactData(redact, breadcrumb.Data)
	return breadcrumb
}

// redactData returns a redacted copy of a span's data, whatever its values'
// types. Data that cannot be encoded is dropped rather than sent unredacted.
func redactData(redact func(string) string, data map[string]any) map[string]any {
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil
	}
	var decoded map[string]any
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	if err := decoder.Decode(&decoded); err != nil {
		return nil
	}
	redactValue(redact, decoded)
	return decoded
}

func redactValue(redact func(string) string, value any) any {
	switch value := value.(type) {
	case string:
		return redact(value)
	case []any:
		for i := range value {
			value[i] = redactValue(redact, value[i])
		}
	case map[string]any:
		for key := range value {
			value[key] = redactValue(redact, value[key])
		}
	}
	return value
}

// SetEnabled lets the user turn reporting off and on. Reports are on by
// default when a DSN is configured; a disabled client sends neither errors
// nor transactions, and DSN returns "" so the frontend stops too.
func SetEnabled(enabled bool) { disabled.Store(!enabled) }

// Configured reports whether a DSN is set, whatever the user's choice, so an
// application shows the switch only when it has something to switch.
func Configured() bool { return dsn.Load() != nil }

// DSN returns the DSN errors are reported to, or "" when reporting is off. The
// frontend reads it through a bound service so its errors reach the same project.
func DSN() string {
	if value := dsn.Load(); value != nil && !disabled.Load() {
		return *value
	}
	return ""
}

// Capture reports err, tagged with the operation and component that failed.
func Capture(err error, operation, component string) {
	if DSN() == "" || err == nil {
		return
	}
	sentry.WithScope(func(scope *sentry.Scope) {
		scope.SetTag("operation", operation)
		scope.SetTag("component", component)
		sentry.CaptureException(err)
	})
}

// CapturePanic reports a value returned by recover.
func CapturePanic(recovered any, operation, component string) {
	if DSN() == "" || recovered == nil {
		return
	}
	sentry.WithScope(func(scope *sentry.Scope) {
		scope.SetTag("operation", operation)
		scope.SetTag("component", component)
		sentry.CurrentHub().Recover(recovered)
	})
}

// Flush delivers pending events. Call it before the process exits.
func Flush() {
	if DSN() != "" {
		sentry.Flush(flushTimeout)
	}
}

// RecoverAndRepanic is deferred at the top of the program: it reports a panic,
// flushes the report, and panics again so the process still crashes with its
// stack trace. Flushing here means a panic in a goroutine is reported even
// though the process exits without running main's deferred Flush. Normal exits
// still need Flush for errors captured outside the panic path.
func RecoverAndRepanic() {
	if recovered := recover(); recovered != nil {
		captureFlushAndRepanic(recovered, "main", "runtime")
	}
}

// RecoverAndRepanicWithTags is RecoverAndRepanic for work outside main, tagged
// with the operation and component that panicked.
func RecoverAndRepanicWithTags(operation, component string) {
	if recovered := recover(); recovered != nil {
		captureFlushAndRepanic(recovered, operation, component)
	}
}

func captureFlushAndRepanic(recovered any, operation, component string) {
	CapturePanic(recovered, operation, component)
	Flush()
	panic(recovered)
}
