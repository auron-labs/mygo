package logging

import (
	"context"
	"errors"
	"log/slog"

	"github.com/auron-labs/mygo/framework/errorreport"
)

// ReportUnexpected logs an unexpected failure at the adapter boundary and
// reports it when error reporting is configured.
func ReportUnexpected(
	ctx context.Context,
	logger *slog.Logger,
	operation string,
	component string,
	err error,
	attrs ...slog.Attr,
) {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return
	}

	fields := make([]slog.Attr, 0, len(attrs)+3)
	fields = append(fields,
		slog.String("operation", operation),
		slog.String("component", component),
		slog.Any("error", err),
	)
	fields = append(fields, attrs...)
	// Reported here, with its tags: the log's reports leave the record out.
	logger.LogAttrs(context.WithValue(ctx, reportedKey{}, true), slog.LevelError, "operation failed", fields...)
	errorreport.Capture(err, operation, component)
}
