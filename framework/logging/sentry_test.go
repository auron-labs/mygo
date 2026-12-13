package logging

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/auron-labs/mygo/framework/errorreport"

	"github.com/getsentry/sentry-go"
)

type envelopes struct {
	mu     sync.Mutex
	bodies []string
}

func (e *envelopes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	e.mu.Lock()
	e.bodies = append(e.bodies, string(body))
	e.mu.Unlock()
	_, _ = w.Write([]byte("{}"))
}

func (e *envelopes) sent() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.bodies...)
}

// reporting starts error reporting to a local server, and a development
// logger, for the length of the test.
func reporting(t *testing.T) (*slog.Logger, *envelopes) {
	t.Helper()
	events := &envelopes{}
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Setenv("SENTRY_DSN", fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))
	if err := errorreport.Init("1.2.3"); err != nil {
		t.Fatal(err)
	}
	errorreport.SetEnabled(true)
	sentry.PushScope()
	t.Cleanup(func() {
		sentry.PopScope()
		errorreport.SetEnabled(false)
		sentry.CurrentHub().BindClient(nil)
	})
	logger, _, err := newLogger(DefaultOptions(true, ""), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	return logger, events
}

func TestLogRecordsBecomeRedactedBreadcrumbs(t *testing.T) {
	logger, events := reporting(t)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	private := filepath.Join(home, "data", "app.db")

	logger.Debug("debug detail")
	logger.With(slog.String("component", "db")).WithGroup("open").Info("database opened",
		slog.String("path", private), slog.String("token", "do-not-send"))
	logger.Warn("slow query", slog.Duration("took", 0))
	errorreport.Capture(errors.New("later failure"), "op", "component")
	errorreport.Flush()

	sent := strings.Join(events.sent(), "\n")
	if strings.Contains(sent, filepath.Join(home, "data")) || strings.Contains(sent, "do-not-send") {
		t.Errorf("delivered events contain a private value:\n%s", sent)
	}
	if strings.Contains(sent, "debug detail") {
		t.Errorf("a debug record became a breadcrumb:\n%s", sent)
	}
	for _, want := range []string{
		`"message":"logging started"`, `"message":"database opened"`, `"component":"db"`, `"open.path":"~`,
		`"open.token":"[REDACTED]"`, `"message":"slow query"`, `"level":"warning"`, "later failure",
	} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered events do not contain %q:\n%s", want, sent)
		}
	}
}

func TestErrorRecordsAreReportedOnce(t *testing.T) {
	logger, events := reporting(t)

	logger.Error("import failed", slog.String("operation", "import.run"), slog.Any("error", errors.New("disk full")))
	ReportUnexpected(t.Context(), logger, "sync.run", "worker", errors.New("network down"))
	errorreport.Flush()

	sent := events.sent()
	if len(sent) != 2 {
		t.Fatalf("%d events sent, want one for each error:\n%s", len(sent), strings.Join(sent, "\n"))
	}
	all := strings.Join(sent, "\n")
	for _, want := range []string{"disk full", `"operation":"import.run"`, `"message":"import failed"`, "network down", `"operation":"sync.run"`} {
		if !strings.Contains(all, want) {
			t.Errorf("delivered events do not contain %q:\n%s", want, all)
		}
	}
	if strings.Count(all, `"type":"*errors.errorString","value":"network down"`) != 1 {
		t.Errorf("ReportUnexpected's error was not sent exactly once:\n%s", all)
	}
}

func TestDisabledReportingSendsNoLogs(t *testing.T) {
	logger, events := reporting(t)

	errorreport.SetEnabled(false)
	logger.Info("while off")
	logger.Error("failed while off", slog.Any("error", errors.New("while off")))
	errorreport.SetEnabled(true)
	errorreport.Capture(errors.New("while on"), "op", "component")
	errorreport.Flush()

	all := strings.Join(events.sent(), "\n")
	if strings.Contains(all, "while off") || !strings.Contains(all, "while on") {
		t.Errorf("sent %q", all)
	}
}
