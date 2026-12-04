package desktop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/auron-labs/mygo/framework/errorreport"

	"github.com/auron-labs/mygo"
)

func TestReportCallPanicsPassesResultsThrough(t *testing.T) {
	t.Parallel()

	failure := errors.New("call failed")
	result, err := ReportCallPanics(t.Context(), mygo.CallInfo{Method: "Notes.Get"}, func(context.Context) (any, error) {
		return "note", failure
	})
	if result != "note" || !errors.Is(err, failure) {
		t.Fatalf("result = %v, error = %v", result, err)
	}
}

func TestReportCallPanicsReportsAndRepanics(t *testing.T) {
	var mu sync.Mutex
	var received strings.Builder
	sentry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		received.Write(body)
		mu.Unlock()
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(sentry.Close)
	t.Setenv("SENTRY_DSN", fmt.Sprintf("http://public@%s/42", sentry.Listener.Addr()))
	if err := errorreport.Init("1.2.3"); err != nil {
		t.Fatal(err)
	}
	// The client outlives the server; stop it reporting for the other tests.
	t.Cleanup(func() { errorreport.SetEnabled(false) })
	errorreport.SetEnabled(true)

	value := "bound method broke"
	recovered := func() (recovered any) {
		defer func() { recovered = recover() }()
		_, _ = ReportCallPanics(t.Context(), mygo.CallInfo{Method: "Notes.Get"}, func(context.Context) (any, error) {
			panic(value)
		})
		return nil
	}()
	if recovered != value {
		t.Fatalf("recovered = %v, want the panic value", recovered)
	}

	mu.Lock()
	defer mu.Unlock()
	for _, want := range []string{"bound method broke", `"operation":"Notes.Get"`, `"component":"ipc"`} {
		if !strings.Contains(received.String(), want) {
			t.Errorf("report does not contain %q:\n%s", want, received.String())
		}
	}
}
