package errorreport

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

// serve starts reporting to a local collector, with opts.
func serve(t *testing.T, opts ...Option) *collector {
	t.Helper()
	reset(t)
	events := &collector{}
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Setenv(dsnEnvironment, fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))
	if err := Init("1.2.3", opts...); err != nil {
		t.Fatal(err)
	}
	// Breadcrumbs stay on the hub's scope.
	sentry.PushScope()
	t.Cleanup(sentry.PopScope)
	return events
}

func privatePath(t *testing.T) (home, private string) {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	return home, filepath.Join(home, "data", "app.db")
}

func TestBreadcrumbsAreRedactedAndPrecedeTheNextReport(t *testing.T) {
	events := serve(t)
	home, private := privatePath(t)

	Breadcrumb("log", "opened "+private, slog.LevelWarn, map[string]any{"file": private})
	CaptureLog(errors.New("import failed"), "import failed", "import.run", "jobs", map[string]any{"path": private, "rows": 3})
	Flush()

	sent := events.all()
	if strings.Contains(sent, filepath.Join(home, "data")) {
		t.Errorf("delivered events contain a path in the home directory:\n%s", sent)
	}
	for _, want := range []string{
		`"breadcrumbs":[`, `"category":"log"`, `"message":"opened ~`, `"level":"warning"`, `"file":"~`,
		"import failed", `"operation":"import.run"`, `"component":"jobs"`, `"log":{`, `"path":"~`, `"rows":3`,
	} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered events do not contain %q:\n%s", want, sent)
		}
	}
}

func TestCaptureLogWithoutAnErrorSendsTheMessage(t *testing.T) {
	events := serve(t)

	CaptureLog(nil, "sync stalled", "", "", nil)
	Flush()

	sent := events.all()
	if !strings.Contains(sent, `"message":"sync stalled"`) || !strings.Contains(sent, `"level":"error"`) {
		t.Errorf("delivered event is not an error message:\n%s", sent)
	}
}

func TestDisabledReportingRecordsNoBreadcrumbs(t *testing.T) {
	events := serve(t)

	SetEnabled(false)
	Breadcrumb("log", "while off", slog.LevelInfo, nil)
	CaptureLog(errors.New("while off"), "while off", "", "", nil)
	SetEnabled(true)
	Capture(errors.New("while on"), "op", "component")
	Flush()

	if sent := events.all(); strings.Contains(sent, "while off") || !strings.Contains(sent, "while on") {
		t.Errorf("sent %q", sent)
	}
}

func TestTransactionKeepsItsTimesAndSpans(t *testing.T) {
	events := serve(t, Tracing(0))
	home, private := privatePath(t)

	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	Transaction("ui.action.click", "button "+private, start, start.Add(300*time.Millisecond), []Span{
		{Op: "ui.frame.layout", Description: "layout", Start: start, End: start.Add(100 * time.Millisecond)},
	}, map[string]any{"waited": 1, "file": private})
	Flush()

	sent := events.all()
	if strings.Contains(sent, filepath.Join(home, "data")) {
		t.Errorf("delivered transaction contains a path in the home directory:\n%s", sent)
	}
	for _, want := range []string{
		`"type":"transaction"`, `"op":"ui.action.click"`, `"transaction":"button ~`, `"op":"ui.frame.layout"`,
		`"start_timestamp":"2026-01-02T03:04:05Z"`, `"timestamp":"2026-01-02T03:04:05.3Z"`,
		`"timestamp":"2026-01-02T03:04:05.1Z"`, `"waited":1`, `"file":"~`,
	} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered transaction does not contain %q:\n%s", want, sent)
		}
	}
}

func TestTransactionNeedsTracing(t *testing.T) {
	events := serve(t)

	Transaction("app.start", "startup", time.Now(), time.Now(), nil, nil)
	_, finish := StartSpan(context.Background(), "db", "open")
	finish(nil)
	Flush()

	if sent := events.all(); sent != "" {
		t.Errorf("sent %q without tracing", sent)
	}
}

func TestStartSpanNestsUnderATransaction(t *testing.T) {
	events := serve(t, Tracing(1))

	ctx, finishOuter := StartSpan(context.Background(), "app.task", "import")
	_, finishInner := StartSpan(ctx, "db.query", "read rows")
	finishInner(errors.New("failed"))
	finishOuter(nil)
	Flush()

	sent := events.all()
	for _, want := range []string{`"type":"transaction"`, `"transaction":"import"`, `"op":"db.query"`, `"description":"read rows"`, `"status":"internal_error"`} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered transaction does not contain %q:\n%s", want, sent)
		}
	}
	if strings.Count(sent, "/api/42/envelope/") != 1 {
		t.Errorf("want one transaction:\n%s", sent)
	}
}
