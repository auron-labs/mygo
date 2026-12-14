package errorreport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

// reset returns the process to its state before Init.
func reset(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		dsn.Store(nil)
		disabled.Store(false)
		tracing.Store(false)
		buildDSN = ""
		sentry.CurrentHub().BindClient(nil)
	})
}

type collector struct {
	mu     sync.Mutex
	bodies []string
}

func (c *collector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	c.mu.Lock()
	c.bodies = append(c.bodies, r.URL.Path+"\n"+string(body))
	c.mu.Unlock()
	_, _ = w.Write([]byte("{}"))
}

func (c *collector) all() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.bodies, "\n")
}

type blockingCollector struct {
	mu           sync.Mutex
	bodies       []string
	received     chan struct{}
	release      chan struct{}
	receivedOnce sync.Once
	releaseOnce  sync.Once
}

func newBlockingCollector() *blockingCollector {
	return &blockingCollector{
		received: make(chan struct{}),
		release:  make(chan struct{}),
	}
}

func (c *blockingCollector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	c.mu.Lock()
	c.bodies = append(c.bodies, r.URL.Path+"\n"+string(body))
	c.mu.Unlock()
	c.receivedOnce.Do(func() { close(c.received) })
	<-c.release
	_, _ = w.Write([]byte("{}"))
}

func (c *blockingCollector) all() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.bodies, "\n")
}

func (c *blockingCollector) releaseAll() {
	c.releaseOnce.Do(func() { close(c.release) })
}

func exerciseRecoverAndRepanicWithTags(value any, operation, component string) (panicked any) {
	defer func() { panicked = recover() }()
	defer RecoverAndRepanicWithTags(operation, component)
	panic(value)
}

func TestDeliversErrorsAndPanicsToTheConfiguredDSN(t *testing.T) {
	reset(t)
	events := &collector{}
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Setenv(dsnEnvironment, fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))

	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}
	if DSN() == "" {
		t.Fatal("DSN is empty after Init")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	Capture(fmt.Errorf("disk exploded: open %s: denied", filepath.Join(home, "data", "app.db")), "import.run", "jobs")
	CapturePanic("index out of range", "import.run", "jobs")
	Flush()

	sent := events.all()
	// Stack frames name the build machine's files; only the error text holds the user's.
	if strings.Contains(sent, filepath.Join(home, "data")) {
		t.Errorf("delivered events contain a path in the home directory")
	}
	for _, want := range []string{"/api/42/envelope/", "disk exploded: open ~", "index out of range", `"release":"1.2.3"`, "import.run"} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered events do not contain %q:\n%s", want, sent)
		}
	}
}

func TestRecoverAndRepanicFlushesBeforeRepanicking(t *testing.T) {
	reset(t)
	events := newBlockingCollector()
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Cleanup(events.releaseAll)
	t.Setenv(dsnEnvironment, fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))
	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}

	finished := make(chan any, 1)
	go func() {
		finished <- exerciseRecoverAndRepanicWithTags("worker exploded", "sync.run", "worker")
	}()

	select {
	case <-events.received:
	case <-time.After(2 * time.Second):
		t.Fatal("panic event was not sent to Sentry")
	}
	select {
	case panicked := <-finished:
		t.Fatalf("re-panicked with %v before the Sentry flush completed", panicked)
	default:
	}

	events.releaseAll()
	var panicked any
	select {
	case panicked = <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("panic recovery did not finish after the flush completed")
	}
	if panicked != "worker exploded" {
		t.Fatalf("re-panicked value = %v, want worker exploded", panicked)
	}

	sent := events.all()
	for _, want := range []string{"worker exploded", `"operation":"sync.run"`, `"component":"worker"`} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered panic event does not contain %q:\n%s", want, sent)
		}
	}
}

func TestRecoverAndRepanicRepanicksWithoutDSN(t *testing.T) {
	reset(t)
	t.Setenv(dsnEnvironment, "")
	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}

	if panicked := exerciseRecoverAndRepanicWithTags("worker exploded", "sync.run", "worker"); panicked != "worker exploded" {
		t.Fatalf("re-panicked value = %v, want worker exploded", panicked)
	}
}

func TestSendsNothingWithoutDSN(t *testing.T) {
	reset(t)
	t.Setenv(dsnEnvironment, "")

	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}
	Capture(errors.New("ignored"), "op", "component")
	CapturePanic("ignored", "op", "component")
	Flush()

	// The SDK's default client has no DSN and so no transport.
	if client := sentry.CurrentHub().Client(); DSN() != "" || (client != nil && client.Options().Dsn != "") {
		t.Fatal("error reporting started without a DSN")
	}
}

func TestInvalidDSNLeavesReportingOff(t *testing.T) {
	reset(t)
	t.Setenv(dsnEnvironment, "not a dsn")

	if err := Init("1.2.3"); err == nil {
		t.Fatal("invalid DSN was accepted")
	}
	if DSN() != "" {
		t.Fatal("DSN is set after a failed Init")
	}
}

func TestBuildDSNIsUsedWhenTheEnvironmentHasNone(t *testing.T) {
	reset(t)
	t.Setenv(dsnEnvironment, "")
	buildDSN = "http://public@127.0.0.1:1/7"

	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}
	if DSN() != buildDSN {
		t.Fatalf("DSN = %q, want the build-time DSN", DSN())
	}
}

func TestBuildDSNWinsOverTheEnvironment(t *testing.T) {
	reset(t)
	t.Setenv(dsnEnvironment, "http://public@127.0.0.1:1/8")
	buildDSN = "http://public@127.0.0.1:1/7"

	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}
	if DSN() != buildDSN {
		t.Fatalf("DSN = %q, want the build-time DSN to win over the environment", DSN())
	}
}

func TestDeliveredErrorsAndPanicsCarryStackTraces(t *testing.T) {
	reset(t)
	events := &collector{}
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Setenv(dsnEnvironment, fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))
	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}

	Capture(fmt.Errorf("wrapped: %w", errors.New("plain failure")), "op", "component")
	CapturePanic("string panic", "op", "component")
	Flush()

	sent := events.all()
	for _, message := range []string{"plain failure", "string panic"} {
		var event string
		for body := range strings.SplitSeq(sent, "\n") {
			if strings.Contains(body, message) {
				event = body
			}
		}
		if event == "" {
			t.Fatalf("no event delivered for %q:\n%s", message, sent)
		}
		if !strings.Contains(event, `"stacktrace"`) || !strings.Contains(event, "TestDeliveredErrorsAndPanicsCarryStackTraces") {
			t.Errorf("event for %q has no stack trace through the test function:\n%s", message, event)
		}
	}
}

func TestDisabledReportingSendsNothing(t *testing.T) {
	reset(t)
	events := &collector{}
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Setenv(dsnEnvironment, fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))
	if err := Init("1.2.3"); err != nil {
		t.Fatal(err)
	}

	SetEnabled(false)
	Capture(errors.New("while off"), "op", "component")
	CapturePanic("while off", "op", "component")
	Flush()
	if DSN() != "" || !Configured() {
		t.Fatalf("DSN = %q, Configured = %v, want no DSN but still configured", DSN(), Configured())
	}
	if sent := events.all(); sent != "" {
		t.Fatalf("a disabled client sent %q", sent)
	}

	SetEnabled(true)
	Capture(errors.New("while on"), "op", "component")
	Flush()
	if sent := events.all(); !strings.Contains(sent, "while on") || strings.Contains(sent, "while off") {
		t.Fatalf("after re-enabling, sent = %q", sent)
	}
}

func TestTracingDeliversRedactedTransactions(t *testing.T) {
	reset(t)
	events := &collector{}
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Setenv(dsnEnvironment, fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))
	if err := Init("1.2.3", Tracing(1)); err != nil {
		t.Fatal(err)
	}
	// The transaction stays on the hub's scope after it finishes.
	sentry.PushScope()
	t.Cleanup(sentry.PopScope)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	private := filepath.Join(home, "data", "app.db")

	transaction := sentry.StartTransaction(context.Background(), "open "+private)
	transaction.Description = "describe " + private
	transaction.SetData("file", []string{private})
	span := transaction.StartChild("db.query", sentry.WithDescription("read "+private))
	span.SetData("failure", map[string]string{"path": private})
	Capture(errors.New("failed mid-transaction"), "op", "component")
	span.Finish()
	transaction.Finish()
	Flush()

	sent := events.all()
	// Stack frames name the build machine's files; only the data directory is the user's.
	if strings.Contains(sent, filepath.Join(home, "data")) {
		t.Errorf("delivered events contain a path in the home directory:\n%s", sent)
	}
	for _, want := range []string{`"type":"transaction"`, `"transaction":"open ~`, "describe ~", "read ~", `"file":["~`, `"path":"~`, "failed mid-transaction"} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered events do not contain %q:\n%s", want, sent)
		}
	}

	SetEnabled(false)
	sentry.StartTransaction(context.Background(), "while disabled").Finish()
	sentry.Flush(flushTimeout)
	if strings.Contains(events.all(), "while disabled") {
		t.Error("a transaction was sent while reporting is off")
	}
}
