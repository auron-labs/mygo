package uireport

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/auron-labs/mygo/framework/errorreport"
	"github.com/auron-labs/mygo/ui"

	"github.com/getsentry/sentry-go"
)

type collector struct {
	mu     sync.Mutex
	bodies []string
}

func (c *collector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	c.mu.Lock()
	c.bodies = append(c.bodies, string(body))
	c.mu.Unlock()
	_, _ = w.Write([]byte("{}"))
}

func (c *collector) all() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.bodies, "\n")
}

func TestSlowInteractionBecomesATransaction(t *testing.T) {
	events := &collector{}
	server := httptest.NewServer(events)
	t.Cleanup(server.Close)
	t.Setenv("SENTRY_DSN", fmt.Sprintf("http://public@%s/42", server.Listener.Addr()))
	if err := errorreport.Init("1.2.3", errorreport.Tracing(0)); err != nil {
		t.Fatal(err)
	}
	sentry.PushScope()
	t.Cleanup(func() {
		ui.OnSlowInteraction(0, nil)
		ui.OnSlowFrame(0, nil)
		sentry.PopScope()
		errorreport.SetEnabled(false)
		sentry.CurrentHub().BindClient(nil)
	})
	Install(Options{SlowInteraction: time.Millisecond})

	n := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Button("save").OnClick(func() { n.Set(n.Peek() + 1) })
		ui.Text(func() string { return fmt.Sprint(n.Get()) })
	}, 200, 100)
	if err := tt.Click("save"); err != nil {
		t.Fatal(err)
	}
	errorreport.Flush()

	sent := events.all()
	for _, want := range []string{`"type":"transaction"`, `"op":"ui.action.click"`, `"transaction":"click button"`, `"waited":0`, `"complete":true`} {
		if !strings.Contains(sent, want) {
			t.Errorf("delivered events do not contain %q:\n%s", want, sent)
		}
	}
}
