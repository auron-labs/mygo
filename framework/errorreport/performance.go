package errorreport

import (
	"context"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
)

// processStart is when the process started, near enough: when this
// package was initialised.
var processStart = time.Now()

// Span is a part of a Transaction.
type Span struct {
	Op, Description string
	Start, End      time.Time
}

// Transaction records a finished transaction, which ran from start to end,
// with its spans and data, while tracing is on (Init's Tracing). It is
// always sent, whatever the sample rate: it is for what is rare and
// wanted, as a slow interaction.
func Transaction(op, name string, start, end time.Time, spans []Span, data map[string]any) {
	if !tracing.Load() || DSN() == "" {
		return
	}
	// A hub of its own, so the transaction stays off the scope of the
	// errors reported after it.
	ctx := sentry.SetHubOnContext(context.Background(), sentry.CurrentHub().Clone())
	transaction := sentry.StartTransaction(ctx, name, sentry.WithOpName(op), sentry.WithSpanSampled(sentry.SampledTrue))
	transaction.StartTime = start
	for key, value := range data {
		transaction.SetData(key, value)
	}
	for _, s := range spans {
		child := transaction.StartChild(s.Op, sentry.WithDescription(s.Description))
		child.StartTime, child.EndTime = s.Start, s.End
		child.Finish()
	}
	transaction.EndTime = end
	transaction.Finish()
}

// StartSpan times work: a span of the transaction in ctx, or a
// transaction of its own when ctx has none, sampled at Init's rate. The
// returned context carries it, for the spans of the work within; finish
// ends it, failed when err is not nil. Without tracing it times nothing.
func StartSpan(ctx context.Context, op, name string) (_ context.Context, finish func(err error)) {
	if !tracing.Load() || DSN() == "" {
		return ctx, func(error) {}
	}
	var span *sentry.Span
	if sentry.SpanFromContext(ctx) != nil {
		span = sentry.StartSpan(ctx, op, sentry.WithDescription(name))
	} else {
		if !sentry.HasHubOnContext(ctx) {
			ctx = sentry.SetHubOnContext(ctx, sentry.CurrentHub().Clone())
		}
		span = sentry.StartTransaction(ctx, name, sentry.WithOpName(op))
	}
	return span.Context(), func(err error) {
		span.Status = sentry.SpanStatusOK
		if err != nil {
			span.Status = sentry.SpanStatusInternalError
		}
		span.Finish()
	}
}

var startupOnce sync.Once

// Startup records the application's start, from the process starting to
// ready, as an app.start transaction. Only its first call counts.
func Startup(ready time.Time) {
	startupOnce.Do(func() {
		Transaction("app.start", "startup", processStart, ready, nil, nil)
	})
}
