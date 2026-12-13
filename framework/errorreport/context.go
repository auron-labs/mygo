package errorreport

import (
	"log/slog"
	"time"

	"github.com/getsentry/sentry-go"
)

// Breadcrumb records something that happened, which the next report sent
// shows before its error: a log record, a slow interaction. data is
// redacted as reports are.
func Breadcrumb(category, message string, level slog.Level, data map[string]any) {
	if DSN() == "" {
		return
	}
	sentry.AddBreadcrumb(&sentry.Breadcrumb{
		Category:  category,
		Message:   message,
		Level:     sentryLevel(level),
		Data:      data,
		Timestamp: time.Now(),
	})
}

// CaptureLog reports a log record at error level: err as an exception when
// the record holds one, else message, tagged with the operation and
// component when the record names them, with the message and data,
// redacted, as its log context.
func CaptureLog(err error, message, operation, component string, data map[string]any) {
	if DSN() == "" {
		return
	}
	sentry.WithScope(func(scope *sentry.Scope) {
		if operation != "" {
			scope.SetTag("operation", operation)
		}
		if component != "" {
			scope.SetTag("component", component)
		}
		redact := redactor()
		log := redactData(redact, data)
		if log == nil {
			log = map[string]any{}
		}
		log["message"] = redact(message)
		scope.SetContext("log", log)
		if err != nil {
			sentry.CaptureException(err)
			return
		}
		scope.SetLevel(sentry.LevelError)
		sentry.CaptureMessage(message)
	})
}

func sentryLevel(level slog.Level) sentry.Level {
	switch {
	case level >= slog.LevelError:
		return sentry.LevelError
	case level >= slog.LevelWarn:
		return sentry.LevelWarning
	case level >= slog.LevelInfo:
		return sentry.LevelInfo
	default:
		return sentry.LevelDebug
	}
}
