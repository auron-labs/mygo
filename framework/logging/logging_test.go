package logging

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// newLogger opens a log writing to stderr in place of os.Stderr.
func newLogger(options Options, stderr io.Writer) (*slog.Logger, io.Closer, error) {
	log, err := open(options, stderr)
	if err != nil {
		return nil, nil, err
	}
	return log.Logger, log, nil
}

// brokenStderr fails every write, as a Windows GUI application's stderr
// does.
type brokenStderr struct{ writes int }

func (b *brokenStderr) Write([]byte) (int, error) {
	b.writes++
	return 0, errors.New("the handle is invalid")
}

func readLog(t *testing.T, path string) string {
	t.Helper()
	//nolint:gosec // The test reads only its own temporary directory.
	output, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log: %v", err)
	}
	return string(output)
}

func TestPackagedLoggerWritesTheFileWhenStderrFails(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	stderr := &brokenStderr{}
	logger, closer, err := newLogger(DefaultOptions(false, directory), stderr)
	if err != nil {
		t.Fatalf("create packaged logger: %v", err)
	}
	logger.Info("first record")
	logger.Warn("second record")
	if err := closer.Close(); err != nil {
		t.Fatalf("close packaged logger: %v", err)
	}

	output := readLog(t, filepath.Join(directory, logFilename))
	for _, want := range []string{"logging started", "first record", "second record"} {
		if !strings.Contains(output, want) {
			t.Errorf("log file = %q, want %q", output, want)
		}
	}
	if stderr.writes != 1 {
		t.Errorf("stderr was written %d times, want once before it was given up", stderr.writes)
	}
}

func TestOpenFallsBackToTheTemporaryDirectory(t *testing.T) {
	temp := t.TempDir()
	defer func(previous func() string) { tempDir = previous }(tempDir)
	tempDir = func() string { return temp }

	// A directory cannot be made under a regular file.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	options := DefaultOptions(false, filepath.Join(blocker, "logs"))
	options.Version = "1.2.3"
	log, err := open(options, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("open with an unusable directory: %v", err)
	}
	log.Logger.Info("after fallback")
	if err := log.Close(); err != nil {
		t.Fatalf("close log: %v", err)
	}

	if log.Fallback == nil {
		t.Error("Fallback = nil, want why the directory was unusable")
	}
	if filepath.Dir(filepath.Dir(log.Path)) != temp {
		t.Errorf("Path = %q, want a file under %q", log.Path, temp)
	}
	again, err := open(options, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if err := again.Close(); err != nil {
		t.Fatal(err)
	}
	if again.Path != log.Path {
		t.Errorf("a second launch logs to %q, want the same file %q", again.Path, log.Path)
	}

	output := readLog(t, log.Path)
	for _, want := range []string{
		"log directory unavailable; logging to temporary directory",
		"msg=\"logging started\" version=1.2.3",
		"fallback=",
		"after fallback",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("fallback log = %q, want %q", output, want)
		}
	}
}

func TestOpenFailsWhenTheFallbackFailsToo(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	defer func(previous func() string) { tempDir = previous }(tempDir)
	tempDir = func() string { return blocker }

	if _, err := open(DefaultOptions(false, filepath.Join(blocker, "logs")), &bytes.Buffer{}); err == nil {
		t.Fatal("open error = nil, want one when no directory can be written")
	}
}

func TestStartupRecordNamesVersionSystemAndLog(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	options := DefaultOptions(false, directory)
	options.Version = "2.0.0"
	log, err := open(options, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if err := log.Close(); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(directory, logFilename); log.Path != want || log.Fallback != nil {
		t.Errorf("Path = %q, Fallback = %v, want %q and no fallback", log.Path, log.Fallback, want)
	}
	output := readLog(t, log.Path)
	for _, want := range []string{
		"msg=\"logging started\"",
		"version=2.0.0",
		"os=" + runtime.GOOS,
		"arch=" + runtime.GOARCH,
		"log=" + log.Path,
	} {
		if !strings.Contains(output, want) {
			t.Errorf("startup record %q does not contain %q", output, want)
		}
	}

	var stderr bytes.Buffer
	if _, err := open(DefaultOptions(true, ""), &stderr); err != nil {
		t.Fatal(err)
	}
	if got := stderr.String(); !strings.Contains(got, "logging started") || !strings.Contains(got, "log=stderr") {
		t.Errorf("development startup record = %q", got)
	}
}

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
