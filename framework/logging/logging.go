// Package logging configures the application's structured logs.
package logging

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"

	"github.com/auron-labs/mygo/framework/errorreport"

	"gopkg.in/natefinch/lumberjack.v2"
)

const logFilename = "app.log"

// LevelSuccess marks an operation that finished as intended. It ranks between
// slog.LevelInfo and slog.LevelWarn, so it is written whenever info is.
const LevelSuccess = slog.LevelInfo + 2

// Options controls the application's log destinations, level and file retention.
type Options struct {
	Development bool
	// Level is the lowest level written: debug, info, success, warn or error.
	Level     slog.Level
	Directory string
	// Filename is the rotating file's base name. An empty filename uses app.log.
	Filename   string
	MaxSizeMB  int
	MaxBackups int
	MaxAgeDays int
	Compress   bool
	// Version is the application's version, which the log's first record
	// names.
	Version string
}

// DefaultOptions returns the initial level and file-retention policy: debug
// and above in development, info and above otherwise.
func DefaultOptions(development bool, directory string) Options {
	level := slog.LevelInfo
	if development {
		level = slog.LevelDebug
	}
	return Options{
		Development: development,
		Level:       level,
		Directory:   directory,
		Filename:    logFilename,
		MaxSizeMB:   10,
		MaxBackups:  3,
		MaxAgeDays:  28,
		Compress:    true,
	}
}

// Log is an open application log.
type Log struct {
	Logger *slog.Logger
	// Path is the file written, "" in development, which writes to stderr
	// alone.
	Path string
	// Fallback is why the log is not in Options.Directory but in the
	// temporary directory; nil otherwise.
	Fallback error
	closer   io.Closer
}

// Close closes the log file.
func (l *Log) Close() error { return l.closer.Close() }

// tempDir is where a log goes when its directory cannot be written; tests
// replace it.
var tempDir = os.TempDir

// Open writes development logs to stderr. Packaged logs go to a rotating
// file in the application's log directory, and to stderr while it
// accepts them. When that directory cannot be written, the file goes to
// the temporary directory instead, which Fallback reports, a warning in
// the log tells and errorreport reports. Either way the first record is
// one naming the version, the system and the log's path. While error
// reporting is on, records at info and above are breadcrumbs of later
// reports, and records at error are reported.
func Open(options Options) (*Log, error) {
	return open(options, os.Stderr)
}

// New is Open for callers that need only the logger and its closer.
func New(options Options) (*slog.Logger, io.Closer, error) {
	log, err := Open(options)
	if err != nil {
		return nil, nil, err
	}
	return log.Logger, log, nil
}

func open(options Options, stderr io.Writer) (*Log, error) {
	handlerOptions := &slog.HandlerOptions{Level: options.Level, ReplaceAttr: replaceAttr}
	reports := &sentryHandler{level: max(options.Level, slog.LevelInfo)}
	if options.Development {
		log := &Log{
			Logger: slog.New(slog.NewMultiHandler(slog.NewTextHandler(stderr, handlerOptions), reports)),
			closer: nopCloser{},
		}
		log.started(options)
		return log, nil
	}
	if options.Directory == "" {
		return nil, errors.New("configure rotating logs: directory is required")
	}
	if options.MaxSizeMB <= 0 || options.MaxBackups < 0 || options.MaxAgeDays < 0 {
		return nil, errors.New("configure rotating logs: invalid retention values")
	}
	filename := options.Filename
	if filename == "" {
		filename = logFilename
	}
	if filepath.IsAbs(filename) || filename == "." || filename == ".." || strings.ContainsAny(filename, `/\\`) {
		return nil, fmt.Errorf("configure rotating logs: filename %q is not a base name", filename)
	}

	file, fallback := openFile(options, options.Directory, filename)
	if fallback != nil {
		var err error
		file, err = openFile(options, fallbackDirectory(options.Directory), filename)
		if err != nil {
			return nil, fmt.Errorf("%w; in the temporary directory: %w", fallback, err)
		}
	}
	writer := &fileFirst{file: file, stderr: stderr}
	log := &Log{
		Logger:   slog.New(slog.NewMultiHandler(slog.NewTextHandler(writer, handlerOptions), reports)),
		Path:     file.Filename,
		Fallback: fallback,
		closer:   file,
	}
	if fallback != nil {
		log.Logger.Warn("log directory unavailable; logging to temporary directory",
			slog.String("directory", options.Directory), slog.String("log", log.Path), slog.Any("error", fallback))
		errorreport.Capture(fallback, "logging.open", "logging")
	}
	log.started(options)
	return log, nil
}

// openFile opens the rotating file in directory.
func openFile(options Options, directory, filename string) (*lumberjack.Logger, error) {
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}
	file := &lumberjack.Logger{
		Filename:   filepath.Join(directory, filename),
		MaxSize:    options.MaxSizeMB,
		MaxBackups: options.MaxBackups,
		MaxAge:     options.MaxAgeDays,
		Compress:   options.Compress,
	}
	// lumberjack opens its file on the first write, whose error slog drops:
	// an empty write opens it now.
	if _, err := file.Write(nil); err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	return file, nil
}

// fallbackDirectory is the temporary directory's folder for the logs of
// directory: the same on every launch, without the user's name.
func fallbackDirectory(directory string) string {
	sum := sha256.Sum256([]byte(directory))
	return filepath.Join(tempDir(), "mygo-logs-"+hex.EncodeToString(sum[:4]))
}

// started logs the record every log begins with, so that a log of a
// quiet run still tells what ran and where it logs.
func (l *Log) started(options Options) {
	attrs := make([]slog.Attr, 0, 6)
	if options.Version != "" {
		attrs = append(attrs, slog.String("version", options.Version))
	}
	path := l.Path
	if path == "" {
		path = "stderr"
	}
	attrs = append(attrs,
		slog.String("os", runtime.GOOS),
		slog.String("arch", runtime.GOARCH),
		slog.String("go", runtime.Version()),
		slog.String("log", path),
	)
	if l.Fallback != nil {
		attrs = append(attrs, slog.Any("fallback", l.Fallback))
	}
	l.Logger.LogAttrs(context.Background(), slog.LevelInfo, "logging started", attrs...)
}

// fileFirst writes each record to the file, then to stderr while stderr
// takes them. A Windows GUI application has no usable stderr: an
// io.MultiWriter would stop at its error and never reach the file.
type fileFirst struct {
	file       io.Writer
	stderr     io.Writer
	stderrDead atomic.Bool
}

func (w *fileFirst) Write(p []byte) (int, error) {
	n, err := w.file.Write(p)
	if !w.stderrDead.Load() {
		if _, stderrErr := w.stderr.Write(p); stderrErr != nil {
			w.stderrDead.Store(true)
		}
	}
	return n, err
}

// Success logs that an operation finished as intended.
func Success(ctx context.Context, logger *slog.Logger, message string, attrs ...slog.Attr) {
	logger.LogAttrs(ctx, LevelSuccess, message, attrs...)
}

// replaceAttr names the success level and redacts sensitive values.
func replaceAttr(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 && attr.Key == slog.LevelKey {
		if level, ok := attr.Value.Any().(slog.Level); ok && level == LevelSuccess {
			return slog.String(slog.LevelKey, "SUCCESS")
		}
	}
	return redactSensitive(groups, attr)
}

func redactSensitive(groups []string, attr slog.Attr) slog.Attr {
	if sensitiveKey(attr.Key) {
		return slog.String(attr.Key, "[REDACTED]")
	}
	for _, group := range groups {
		if sensitiveKey(group) {
			return slog.String(attr.Key, "[REDACTED]")
		}
	}

	return attr
}

func sensitiveKey(key string) bool {
	key = strings.NewReplacer("_", "", "-", "", ".", "").Replace(strings.ToLower(key))
	switch key {
	case "authorization", "cookie", "password", "payload", "requestbody", "responsebody", "secret", "settings", "token":
		return true
	default:
		return false
	}
}

type nopCloser struct{}

func (nopCloser) Close() error { return nil }
