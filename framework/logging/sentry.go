package logging

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/auron-labs/mygo/framework/errorreport"
)

// reportedKey marks the context of a record whose error was already
// reported (ReportUnexpected), which sentryHandler then leaves out.
type reportedKey struct{}

// sentryHandler gives errorreport the log while reporting is on: records
// at info and above become breadcrumbs of later reports, and records at
// error are reported, their error as an exception when they hold one.
// Their attributes are redacted as the log's are.
type sentryHandler struct {
	level  slog.Level
	groups []string
	fields []field
}

// field is an attribute flattened to a key ("group.key") and a value
// errorreport can encode; err is the value when it is an error.
type field struct {
	key   string
	value any
	err   error
}

func (h *sentryHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level && errorreport.DSN() != ""
}

func (h *sentryHandler) Handle(ctx context.Context, record slog.Record) error {
	if ctx != nil && ctx.Value(reportedKey{}) != nil {
		return nil
	}
	fields := slices.Clone(h.fields)
	record.Attrs(func(attr slog.Attr) bool {
		fields = flatten(fields, h.groups, attr)
		return true
	})
	data := make(map[string]any, len(fields))
	var err error
	var operation, component string
	for _, f := range fields {
		data[f.key] = f.value
		switch {
		case f.err != nil && (err == nil || f.key == "error"):
			err = f.err
		case f.key == "operation":
			operation, _ = f.value.(string)
		case f.key == "component":
			component, _ = f.value.(string)
		}
	}
	if record.Level >= slog.LevelError {
		errorreport.CaptureLog(err, record.Message, operation, component, data)
		return nil
	}
	errorreport.Breadcrumb("log", record.Message, record.Level, data)
	return nil
}

func (h *sentryHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := *h
	next.fields = slices.Clone(h.fields)
	for _, attr := range attrs {
		next.fields = flatten(next.fields, h.groups, attr)
	}
	return &next
}

func (h *sentryHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	next := *h
	next.groups = append(slices.Clip(h.groups), name)
	return &next
}

// flatten appends attr to fields, a group's attributes each under its
// name, redacted as the text handler redacts them.
func flatten(fields []field, groups []string, attr slog.Attr) []field {
	attr.Value = attr.Value.Resolve()
	if attr.Value.Kind() == slog.KindGroup {
		inner := groups
		if attr.Key != "" {
			inner = append(slices.Clip(groups), attr.Key)
		}
		for _, a := range attr.Value.Group() {
			fields = flatten(fields, inner, a)
		}
		return fields
	}
	if attr.Key == "" {
		return fields
	}
	attr = redactSensitive(groups, attr)
	key := attr.Key
	for i := len(groups) - 1; i >= 0; i-- {
		key = groups[i] + "." + key
	}
	f := field{key: key}
	switch v := attr.Value; v.Kind() {
	case slog.KindString:
		f.value = v.String()
	case slog.KindInt64:
		f.value = v.Int64()
	case slog.KindUint64:
		f.value = v.Uint64()
	case slog.KindFloat64:
		f.value = v.Float64()
	case slog.KindBool:
		f.value = v.Bool()
	case slog.KindDuration:
		f.value = v.Duration().String()
	case slog.KindTime:
		f.value = v.Time().Format(time.RFC3339Nano)
	default:
		if err, ok := v.Any().(error); ok {
			f.value, f.err = err.Error(), err
		} else {
			f.value = fmt.Sprint(v.Any())
		}
	}
	return append(fields, f)
}
