package ui

import (
	"bytes"
	"slices"
	"testing"

	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/internal/scene"
	"github.com/auron-labs/mygo/internal/surface"
	"github.com/auron-labs/mygo/style"
)

// occludedGPU is a GPU renderer that hears whether its window shows, as
// Metal's does.
type occludedGPU struct{ told []bool }

func (g *occludedGPU) Render(*scene.Scene) error { return nil }
func (g *occludedGPU) Release()                  {}
func (g *occludedGPU) SetOccluded(on bool)       { g.told = append(g.told, on) }

// occludableSurface is a surface that tells whether any of it shows.
type occludableSurface struct {
	platform.Surface
	occluded bool
}

func (s *occludableSurface) Occluded() bool { return s.occluded }
func (s *occludableSurface) RequestFrame()  {}
func (s *occludableSurface) Native() platform.SurfaceNative {
	return platform.SurfaceNative{HWND: 1}
}

// TestGPUToldOccluded checks that the GPU renderer hears when nothing of
// the window shows any more and when some of it shows again, and one made
// while none shows hears it as it is made, so that Metal's gives back its
// drawables, each as large as the window, for windows out of sight
// (#2040).
func TestGPUToldOccluded(t *testing.T) {
	t.Setenv("MYGO_GPU", "")
	var made []*occludedGPU
	newGPU = func(platform.SurfaceNative) (gpuRenderer, error) {
		g := &occludedGPU{}
		made = append(made, g)
		return g, nil
	}
	t.Cleanup(func() { newGPU = newGPURenderer })
	s := &occludableSurface{}
	// Shown, after its first frame.
	h := &windowHost{conn: &surface.Conn{Surface: s}, shown: true, last: &scene.Scene{}}
	h.e = newEngine(h)
	h.makeGPU()
	if len(made) != 1 || !slices.Equal(made[0].told, []bool{false}) {
		t.Fatalf("made: %d renderers, the first told %v", len(made), made[0].told)
	}
	g := made[0]
	s.occluded = true
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceHidden})
	s.occluded = false
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceShown})
	if want := []bool{false, true, false}; !slices.Equal(g.told, want) {
		t.Errorf("hidden then shown: told %v, want %v", g.told, want)
	}

	// The renderer made again while the window is out of sight, as after
	// the GPU went away, hears it at once.
	s.occluded = true
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceHidden})
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceRenew})
	h.makeGPU()
	if len(made) != 2 || !slices.Equal(made[1].told, []bool{true}) {
		t.Errorf("made out of sight: %d renderers, the last told %v", len(made), made[len(made)-1].told)
	}
}

// deferringGPU is a GPU renderer whose frames draw nothing while defer
// is set, as Vulkan's does while GTK holds every DMA-BUF.
type deferringGPU struct {
	defer_   bool
	rendered []*scene.Scene
}

func (g *deferringGPU) Render(s *scene.Scene) error {
	g.rendered = append(g.rendered, s)
	return nil
}
func (g *deferringGPU) Release()       {}
func (g *deferringGPU) Deferred() bool { return g.defer_ }

// sizedSurface is a surface of a size, that counts the frames asked for.
type sizedSurface struct {
	platform.Surface
	asked int
}

func (s *sizedSurface) Size() (float64, float64, float64) { return 40, 30, 1 }
func (s *sizedSurface) RequestFrame()                     { s.asked++ }
func (s *sizedSurface) Native() platform.SurfaceNative {
	return platform.SurfaceNative{HWND: 1}
}

// TestDeferredFrameDrawsAgain checks that a frame the GPU renderer
// deferred, drawing nothing, renders again in the next frame the surface
// sends, though nothing changed since, and only then.
func TestDeferredFrameDrawsAgain(t *testing.T) {
	t.Setenv("MYGO_GPU", "")
	g := &deferringGPU{defer_: true}
	newGPU = func(platform.SurfaceNative) (gpuRenderer, error) { return g, nil }
	t.Cleanup(func() { newGPU = newGPURenderer })
	s := &sizedSurface{}
	h := &windowHost{conn: &surface.Conn{Surface: s}, shown: true, gpuAsked: true}
	h.e = newEngine(h)
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	if len(g.rendered) != 1 || !h.deferred {
		t.Fatalf("rendered %d, deferred %v", len(g.rendered), h.deferred)
	}
	sc := g.rendered[0]
	// A buffer let go: the renderer asks for a frame, and the scene draws.
	g.defer_ = false
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	if len(g.rendered) != 2 || g.rendered[1] != sc {
		t.Fatalf("the frame after the deferred one rendered %d scenes", len(g.rendered)-1)
	}
	if h.deferred {
		t.Error("deferred after the scene drew")
	}
	// Nothing changed and nothing deferred: no frame renders.
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	if len(g.rendered) != 2 {
		t.Errorf("%d scenes rendered with nothing deferred", len(g.rendered))
	}
}

// Capturing a window whose last frame drew masks for the first time shows
// them, though another window's frame drew its own masks over them in the
// atlas both share.
func TestCaptureAfterAnotherWindowsMasks(t *testing.T) {
	shape := func(points ...float32) func() {
		return func() {
			Box().Style(style.Width(200), style.Height(100), style.Background(style.RGB(255, 255, 255))).Draw(func(p *Painter, r Rect) {
				var path Path
				path.MoveTo(r.X+points[0], r.Y+points[1])
				for i := 2; i < len(points); i += 2 {
					path.LineTo(r.X+points[i], r.Y+points[i+1])
				}
				p.FillPath(path.Close(), style.RGB(0, 0, 0))
			})
		}
	}
	a := newHeldHost(t, false, func(*heldHost) { shape(17, 5, 61, 33, 11, 47)() })
	b := newHeldHost(t, false, func(*heldHost) { shape(4, 4, 83, 6, 79, 91, 7, 71)() })
	a.frame()
	_, _, want := a.capture()
	want = bytes.Clone(want)
	b.frame()
	if _, _, got := a.capture(); !bytes.Equal(got, want) {
		t.Error("the capture shows the other window's shape where the window drew its own")
	}
}
