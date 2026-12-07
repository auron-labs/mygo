// Package imagecache loads remote images for native views without doing
// network, disk, or decode work in a view builder.
//
// A Cache owns a bounded on-disk byte cache, a bounded in-memory LRU of decoded
// images, and a small worker pool. Watch and Image are safe to call while
// building a view: they return immediately with nil or a placeholder and
// update the view when the image is ready.
package imagecache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/auron-labs/mygo/framework/httpclient"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

const (
	defaultMemoryEntries = 256
	defaultMemoryBytes   = 128 << 20
	defaultDiskBytes     = 256 << 20
	defaultFreshness     = 7 * 24 * time.Hour
	defaultMaxSide       = 2048
)

var (
	// ErrInvalidURL is returned for a URL that is not absolute HTTP or HTTPS.
	ErrInvalidURL = errors.New("imagecache: URL must be absolute HTTP or HTTPS")
	// ErrShutdown is returned when work is requested after Shutdown.
	ErrShutdown = errors.New("imagecache: cache is shut down")
)

// Options configure a Cache. Client and Dir are required; the directory must
// be dedicated to this cache because entries are created and pruned inside it.
type Options struct {
	Client *httpclient.Client
	Dir    string

	// MemoryEntries bounds the number of decoded images retained. Zero uses 256.
	MemoryEntries int
	// MemoryBytes bounds decoded bitmap memory, in bytes. Zero uses 128 MiB.
	MemoryBytes int64
	// DiskBytes bounds cache-owned files on disk, in bytes. Zero uses 256 MiB.
	DiskBytes int64
	// DefaultFreshness is how long a response is trusted when it sends no
	// Cache-Control or Expires freshness. Zero uses seven days.
	DefaultFreshness time.Duration
}

// LoadOptions customize one decoded image.
type LoadOptions struct {
	// MaxSide bounds the longest side of a decoded raster image, in pixels.
	// It does not enlarge smaller images. Zero uses 2048. Choose about two or
	// three times the DIP size at which the image is displayed, matching the
	// device pixels per DIP; a 40-DIP avatar normally needs 80-120, not 2048.
	MaxSide int
}

// ImageOptions customize an Image element.
type ImageOptions struct {
	// MaxSide bounds the longest side of a decoded raster image, in pixels.
	// Choose about two or three times the DIP display size. Zero uses 2048.
	MaxSide int
	// Fit says how the image fills its element. The zero value is ui.Contain.
	Fit ui.Fit
	// Placeholder fills the element while the image loads and after failure.
	// The zero value uses the theme's border color.
	Placeholder s.Color
}

// New creates a cache whose workers stop when parent is canceled or Shutdown
// is called. The directory is created with private permissions when needed.
func New(parent context.Context, options Options) (*Cache, error) {
	return newCache(parent, options, workerCount)
}

func newCache(parent context.Context, options Options, workers int) (*Cache, error) {
	if parent == nil {
		return nil, errors.New("imagecache: parent context is required")
	}
	if options.Client == nil {
		return nil, errors.New("imagecache: HTTP client is required")
	}
	if options.Dir == "" {
		return nil, errors.New("imagecache: cache directory is required")
	}
	if options.MemoryEntries < 0 || options.MemoryBytes < 0 || options.DiskBytes < 0 || options.DefaultFreshness < 0 {
		return nil, errors.New("imagecache: cache limits must not be negative")
	}
	if workers < 1 {
		return nil, errors.New("imagecache: worker count must be positive")
	}

	dir, err := filepath.Abs(options.Dir)
	if err != nil {
		return nil, fmt.Errorf("imagecache: resolve cache directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("imagecache: create cache directory: %w", err)
	}

	entries := options.MemoryEntries
	if entries == 0 {
		entries = defaultMemoryEntries
	}
	memoryBytes := options.MemoryBytes
	if memoryBytes == 0 {
		memoryBytes = defaultMemoryBytes
	}
	diskBytes := options.DiskBytes
	if diskBytes == 0 {
		diskBytes = defaultDiskBytes
	}
	freshness := options.DefaultFreshness
	if freshness == 0 {
		freshness = defaultFreshness
	}

	cache := newCacheState(parent, options.Client, dir, entries, memoryBytes, diskBytes, freshness)
	for range workers {
		cache.workers.Add(1)
		go cache.worker()
	}
	return cache, nil
}

// Load returns the decoded image at url, or nil while it is loading or after a
// failure. It never blocks the caller: a miss is queued for a worker, and
// nothing tells the caller when it finishes; use Watch from a view. The error
// is the most recent failure while it is negative-cached. The exact URL string
// is the cache identity.
func (c *Cache) Load(rawURL string, options LoadOptions) (ui.ImageSource, error) {
	return c.load(rawURL, effectiveMaxSide(options.MaxSide), nil)
}

// Watch returns a signal of the decoded image at url, nil until it is ready, to
// draw it in some other way, as a ui.Avatar. A failure is asked again once its
// backoff ends, as long as the view lasts. Call it while building a view. The
// error is ErrInvalidURL or ErrShutdown, as for Load.
func (c *Cache) Watch(rawURL string, options LoadOptions) (ui.Reader[ui.ImageSource], error) {
	uiContext := ui.Current()
	maxSide := effectiveMaxSide(options.MaxSide)
	var out *ui.Signal[ui.ImageSource]
	alive := true
	w := &waiter{}
	// ask runs on the UI thread, as a handler does.
	ask := func() {
		if !alive {
			return
		}
		if source, _ := c.load(rawURL, maxSide, w); source != nil {
			out.Set(source)
		}
	}
	w.fn = func() { uiContext.Post(ask) }
	source, err := c.load(rawURL, maxSide, w)
	out = ui.NewSignal(source)
	ui.OnCleanup(func() { alive = false })
	return out, err
}

// Image returns an element for the remote image at url: a theme-colored
// placeholder while loading or after failure, and the image once decoded.
// Call it while building a view.
func (c *Cache) Image(rawURL string, options ImageOptions) ui.Element {
	source, _ := c.Watch(rawURL, LoadOptions{MaxSide: options.MaxSide})
	fill := options.Placeholder
	if fill == (s.Color{}) {
		fill = s.Palette.Border
	}
	root := ui.Box().BaseStyle(s.Overflow(s.Clip)).Role(ui.RoleImage)
	root.Children(func() {
		ui.Show(func() bool { return source == nil || source.Get() == nil }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Background(fill))
		}, func() {
			ui.Image(func() ui.ImageSource { return source.Get() }).Fit(options.Fit).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
		})
	})
	return root
}

// Shutdown cancels queued and in-flight work, then waits for workers. It is
// idempotent. Disk entries already written remain for the next cache instance.
func (c *Cache) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return errors.New("imagecache: shutdown context is required")
	}
	c.shutdownOnce.Do(func() {
		c.mu.Lock()
		c.stopped = true
		if c.retryTimer != nil {
			c.retryTimer.Stop()
		}
		c.retryAt = time.Time{}
		c.mu.Unlock()
		c.cancel()
	})

	finished := make(chan struct{})
	go func() {
		c.workers.Wait()
		close(finished)
	}()
	select {
	case <-finished:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("imagecache: shutdown: %w", ctx.Err())
	}
}

func effectiveMaxSide(maxSide int) int {
	if maxSide <= 0 {
		return defaultMaxSide
	}
	return maxSide
}
