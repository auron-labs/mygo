package imagecache

import (
	"image/color"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestImageShowsPlaceholderThenDecodedImage(t *testing.T) {
	picture := testPNG(t, 16, 16, color.NRGBA{R: 255, A: 255})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(30 * time.Millisecond)
		_, _ = w.Write(picture)
	}))
	t.Cleanup(server.Close)
	cache := newTestCache(t, t.TempDir(), Options{})
	rawURL := server.URL + "/view.png"

	var avatar ui.Reader[ui.ImageSource]
	tester := ui.NewTester(func() {
		// Avatar-style custom rendering uses Watch and owns the decoded source.
		avatar, _ = cache.Watch(rawURL, LoadOptions{MaxSide: 16})
		cache.Image(rawURL, ImageOptions{
			MaxSide:     16,
			Placeholder: s.RGB(0, 0, 255),
		}).Style(s.Width(20), s.Height(20))
	}, 60, 60)

	if avatar.Get() != nil {
		t.Fatalf("first frame already had an avatar source: %v", avatar.Get())
	}
	initial := tester.Image().RGBAAt(10, 10)
	if initial.B < 200 || initial.R > 80 {
		t.Fatalf("first frame center = %+v, want blue placeholder", initial)
	}

	waitFor(t, "worker decode", func() bool { return hasDecoded(cache, rawURL, 16) })
	waitFor(t, "worker update", func() bool {
		tester.Advance(20 * time.Millisecond)
		return avatar.Get() != nil
	})
	loaded := tester.Image().RGBAAt(10, 10)
	if loaded.R < 200 || loaded.B > 80 {
		t.Fatalf("loaded frame center = %+v, want red image", loaded)
	}
}

func TestImageKeepsPlaceholderAfterFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>not an image</html>"))
	}))
	t.Cleanup(server.Close)
	cache := newTestCache(t, t.TempDir(), Options{})
	rawURL := server.URL + "/broken-view.png"

	tester := ui.NewTester(func() {
		cache.Image(rawURL, ImageOptions{MaxSide: 16, Placeholder: s.RGB(0, 0, 255)}).Style(s.Width(20), s.Height(20))
	}, 60, 60)

	waitFor(t, "worker failure", func() bool { return cacheError(cache, rawURL, 16) != nil })
	tester.Advance(20 * time.Millisecond)
	if _, err := cache.Load(rawURL, LoadOptions{MaxSide: 16}); err == nil {
		t.Fatal("Load did not expose the negative-cached failure")
	}
	pixel := tester.Image().RGBAAt(10, 10)
	if pixel.B < 200 || pixel.R > 80 {
		t.Fatalf("failed frame center = %+v, want blue placeholder", pixel)
	}
}

func TestNegativeCachedViewRecoversWhenRetryExpires(t *testing.T) {
	picture := testPNG(t, 16, 16, color.NRGBA{R: 255, A: 255})
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write(picture)
	}))
	t.Cleanup(server.Close)
	cache := newTestCache(t, t.TempDir(), Options{})
	cache.retryAfter = 150 * time.Millisecond
	rawURL := server.URL + "/retry-view.png"

	var avatar ui.Reader[ui.ImageSource]
	tester := ui.NewTester(func() {
		avatar, _ = cache.Watch(rawURL, LoadOptions{MaxSide: 16})
	}, 60, 60)

	waitFor(t, "initial failure", func() bool { return cacheError(cache, rawURL, 16) != nil })

	// The failure backoff itself must wake the view, which queues the retry;
	// without it a transient failure would leave initials forever.
	waitFor(t, "retry success", func() bool {
		tester.Advance(10 * time.Millisecond)
		return avatar.Get() != nil
	})
	if got := requests.Load(); got != 2 {
		t.Fatalf("network requests = %d, want initial failure + retry", got)
	}
}
