package logging

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDevelopmentLoggerWritesSafeFieldsAndRedactsSensitiveValues(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	logger, closer, err := newLogger(DefaultOptions(true, ""), &output)
	if err != nil {
		t.Fatalf("create development logger: %v", err)
	}
	t.Cleanup(func() {
		if err := closer.Close(); err != nil {
			t.Errorf("close development logger: %v", err)
		}
	})

	logger.Info("note created",
		slog.String("operation", "notes.create"),
		slog.Int64("note_id", 42),
		slog.String("token", "do-not-log"),
		slog.Group("settings", slog.String("path", "private")),
	)
	got := output.String()
	for _, want := range []string{"operation=notes.create", "note_id=42", "token=[REDACTED]", "path=[REDACTED]"} {
		if !strings.Contains(got, want) {
			t.Errorf("log output %q does not contain %q", got, want)
		}
	}
	for _, forbidden := range []string{"do-not-log", "private"} {
		if strings.Contains(got, forbidden) {
			t.Errorf("log output contains sensitive value %q: %q", forbidden, got)
		}
	}
}

func TestPackagedLoggerWritesStderrAndRotatingFile(t *testing.T) {
	t.Parallel()

	directory := filepath.Join(t.TempDir(), "logs")
	var stderr bytes.Buffer
	logger, closer, err := newLogger(DefaultOptions(false, directory), &stderr)
	if err != nil {
		t.Fatalf("create packaged logger: %v", err)
	}
	logger.Info("runtime ready", slog.String("component", "runtime"))
	if err := closer.Close(); err != nil {
		t.Fatalf("close packaged logger: %v", err)
	}

	//nolint:gosec // The test reads only its own temporary directory.
	fileOutput, err := os.ReadFile(filepath.Join(directory, logFilename))
	if err != nil {
		t.Fatalf("read packaged log: %v", err)
	}
	for destination, output := range map[string]string{
		"stderr": stderr.String(),
		"file":   string(fileOutput),
	} {
		if !strings.Contains(output, "msg=\"runtime ready\"") || !strings.Contains(output, "component=runtime") {
			t.Errorf("%s output = %q, want runtime fields", destination, output)
		}
	}
}

func TestPackagedLoggerUsesConfiguredFilename(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	options := DefaultOptions(false, directory)
	options.Filename = "daemon.log"
	logger, closer, err := newLogger(options, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("create packaged logger: %v", err)
	}
	logger.Info("daemon ready")
	if err := closer.Close(); err != nil {
		t.Fatalf("close packaged logger: %v", err)
	}

	//nolint:gosec // The test reads only its own temporary directory.
	output, err := os.ReadFile(filepath.Join(directory, "daemon.log"))
	if err != nil {
		t.Fatalf("read custom log file: %v", err)
	}
	if !strings.Contains(string(output), "daemon ready") {
		t.Fatalf("custom log file = %q, want the log record", output)
	}
	if _, err := os.Stat(filepath.Join(directory, logFilename)); !os.IsNotExist(err) {
		t.Fatalf("default log file exists or could not be checked: %v", err)
	}
}

func TestEmptyLogFilenameFallsBackToDefault(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	options := DefaultOptions(false, directory)
	options.Filename = ""
	logger, closer, err := newLogger(options, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("create packaged logger: %v", err)
	}
	logger.Info("fallback ready")
	if err := closer.Close(); err != nil {
		t.Fatalf("close packaged logger: %v", err)
	}

	//nolint:gosec // The test reads only its own temporary directory.
	output, err := os.ReadFile(filepath.Join(directory, logFilename))
	if err != nil {
		t.Fatalf("read fallback log file: %v", err)
	}
	if !strings.Contains(string(output), "fallback ready") {
		t.Fatalf("fallback log file = %q, want the log record", output)
	}
}

func TestReportUnexpectedLogsOnceAndIgnoresCancellation(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	logger, closer, err := newLogger(DefaultOptions(true, ""), &output)
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	t.Cleanup(func() {
		if err := closer.Close(); err != nil {
			t.Errorf("close logger: %v", err)
		}
	})

	ReportUnexpected(t.Context(), logger, "notes.create", "desktop", nil)
	ReportUnexpected(t.Context(), logger, "notes.create", "desktop", context.Canceled)
	ReportUnexpected(
		t.Context(),
		logger,
		"notes.create",
		"desktop",
		errors.New("database unavailable"),
		slog.Duration("duration", 12*time.Millisecond),
		slog.Int64("note_id", 42),
	)

	got := output.String()
	if count := strings.Count(got, "msg=\"operation failed\""); count != 1 {
		t.Fatalf("unexpected-failure records = %d, want 1: %q", count, got)
	}
	for _, want := range []string{
		"operation=notes.create",
		"component=desktop",
		"duration=12ms",
		"note_id=42",
		"error=\"database unavailable\"",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("log output %q does not contain %q", got, want)
		}
	}
}

func TestPackagedLoggerRejectsInvalidOptions(t *testing.T) {
	t.Parallel()

	absolute := filepath.Join(string(filepath.Separator), "tmp", "app.log")
	tests := []struct {
		name  string
		alter func(*Options)
	}{
		{"missing directory", func(options *Options) { options.Directory = "" }},
		{"invalid max size", func(options *Options) { options.MaxSizeMB = -1 }},
		{"absolute filename", func(options *Options) { options.Filename = absolute }},
		{"current directory filename", func(options *Options) { options.Filename = "." }},
		{"parent directory filename", func(options *Options) { options.Filename = ".." }},
		{"slash in filename", func(options *Options) { options.Filename = "nested/app.log" }},
		{"backslash in filename", func(options *Options) { options.Filename = `nested\app.log` }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			options := DefaultOptions(false, t.TempDir())
			test.alter(&options)
			if _, _, err := newLogger(options, &bytes.Buffer{}); err == nil {
				t.Fatal("create packaged logger error = nil, want validation error")
			}
		})
	}
}

func TestLevelsAreFilteredAndSuccessIsNamed(t *testing.T) {
	t.Parallel()

	write := func(development bool) string {
		var output bytes.Buffer
		directory := ""
		if !development {
			directory = t.TempDir()
		}
		logger, closer, err := newLogger(DefaultOptions(development, directory), &output)
		if err != nil {
			t.Fatalf("create logger: %v", err)
		}
		logger.Debug("debug line")
		logger.Info("info line")
		Success(t.Context(), logger, "success line", slog.String("operation", "import"))
		logger.Warn("warn line")
		logger.Error("error line")
		if err := closer.Close(); err != nil {
			t.Fatalf("close logger: %v", err)
		}
		return output.String()
	}

	development := write(true)
	for _, want := range []string{"level=DEBUG", "level=INFO", "level=SUCCESS", "level=WARN", "level=ERROR", "operation=import"} {
		if !strings.Contains(development, want) {
			t.Errorf("development output %q does not contain %q", development, want)
		}
	}
	packaged := write(false)
	if strings.Contains(packaged, "debug line") {
		t.Errorf("packaged output %q contains a debug record", packaged)
	}
	for _, want := range []string{"info line", "level=SUCCESS", "warn line", "error line"} {
		if !strings.Contains(packaged, want) {
			t.Errorf("packaged output %q does not contain %q", packaged, want)
		}
	}
}
