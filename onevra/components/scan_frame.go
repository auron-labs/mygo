package components

import (
	"math"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// ScanFrameOptions configures a ScanFrame. Zero values use the defaults.
type ScanFrameOptions struct {
	// Width and Height size the window in DIPs. Width defaults to the
	// smaller of 300 and 80% of the overlay's width. Height defaults to
	// Width divided by Aspect, or to 57% of Width when Aspect is zero.
	// Neither exceeds the overlay.
	Width, Height float32
	// Aspect is the window's width divided by its height, used when Height
	// is zero; 1 makes a square window for QR codes.
	Aspect float32
	// Top is the window's top edge as a fraction of the overlay's height.
	// It defaults to 0.225, above the middle where a hand-held phone's
	// preview leaves room for a result below. The window stays inside the
	// overlay.
	Top float32
	// Radius is the window's corner radius. It defaults to 8.
	Radius float32
	// Dim is the opacity, 0 to 1, of the black outside the window. It
	// defaults to 0.55.
	Dim float32
	// Color is that of the corner brackets and the aim line. The zero
	// color uses the theme's accent.
	Color s.Color
	// Hint is a line of text above the window.
	Hint string
	// Aim draws a horizontal line across the window's middle that pulses
	// gently; Reduced Motion keeps it steady.
	Aim bool
	// OnWindow is called, after layout, with the window as fractions of the
	// overlay (X, Y, W and H from 0 to 1) when it first shows and whenever
	// it changes, for restricting a camera's barcode reading to it. The
	// camera plugin has no region of interest yet, so an application
	// filters detections itself.
	OnWindow func(ui.Rect)
}

// ScanFrame is a viewfinder overlay for a camera preview: it dims everything
// outside a rounded window, strokes four corner brackets around it, and
// optionally draws an aim line and a hint above. It fills its parent, which
// must be positioned, and lets the pointer through to the preview.
//
//	ui.Box().Style(s.Position(s.Relative)).Children(func() {
//		preview().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0))
//		ScanFrame(ScanFrameOptions{Aspect: 1, Hint: "Line up the code", Aim: true})
//	})
func ScanFrame(options ...ScanFrameOptions) ui.Element {
	if len(options) > 1 {
		panic("components.ScanFrame: at most one options value")
	}
	o := ScanFrameOptions{}
	if len(options) == 1 {
		o = options[0]
	}
	for _, v := range []float32{o.Width, o.Height, o.Aspect, o.Top, o.Radius, o.Dim} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) || v < 0 {
			panic("components.ScanFrame: sizes, aspect, top, radius and dim must be finite and not negative")
		}
	}
	if o.Top == 0 {
		o.Top = .225
	}
	if o.Radius == 0 {
		o.Radius = 8
	}
	if o.Dim == 0 {
		o.Dim = .55
	}
	o.Dim = min(o.Dim, 1)
	c := ui.Current()
	frame := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).PassThrough(true)
	var last ui.Rect
	frame.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		w := scanWindow(o, r)
		if o.OnWindow != nil {
			if f := (ui.Rect{X: (w.X - r.X) / r.W, Y: (w.Y - r.Y) / r.H, W: w.W / r.W, H: w.H / r.H}); f != last {
				last = f
				c.Post(func() { o.OnWindow(f) })
			}
		}
		accent := o.Color
		if !accent.IsSet() {
			accent = s.Palette.Accent
		}
		radius := min(o.Radius, w.W/2, w.H/2)
		// The overlay with the window cut out, in one fill.
		var shade ui.Path
		shade.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
		scanRounded(&shade, w, radius)
		p.FillPath(shade.FillRule(ui.EvenOdd), s.RGBA(0, 0, 0, o.Dim))

		arm := min(28, w.W/2, w.H/2)
		var corners ui.Path
		for _, k := range []struct{ x, y, dx, dy float32 }{
			{w.X, w.Y, 1, 1}, {w.X + w.W, w.Y, -1, 1}, {w.X, w.Y + w.H, 1, -1}, {w.X + w.W, w.Y + w.H, -1, -1},
		} {
			corners.MoveTo(k.x, k.y+k.dy*arm).LineTo(k.x, k.y+k.dy*radius).QuadTo(k.x, k.y, k.x+k.dx*radius, k.y).LineTo(k.x+k.dx*arm, k.y)
		}
		p.StrokePath(corners.Cap(ui.RoundCap), 4, accent)
		if o.Aim {
			alpha := float32(.9)
			if !p.ReduceMotion() {
				p.AnimationFrame()
				alpha = .65 + .25*float32(math.Sin(float64(p.Now().UnixMilli()%2400)/2400*2*math.Pi))
			}
			p.Fill(ui.Rect{X: w.X + 16, Y: w.Y + w.H/2 - 1, W: max(w.W-32, 0), H: 2}, accent.Alpha(alpha), 1)
		}
	})
	if o.Hint != "" {
		frame.Children(func() {
			// Its bottom edge sits above the window's top, which is a fraction of the overlay.
			ui.Text(o.Hint).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(s.Percent(100*(1-o.Top))),
				s.TextAlign(s.Center), s.TextColor(s.Hex("#ffffff")),
				themed(func(t *ui.Theme) s.Attr { return s.Of(s.Padding(0, 0, t.Space(3), 0)) }))
		})
	}
	return frame
}

// scanWindow places the window in r, the overlay.
func scanWindow(o ScanFrameOptions, r ui.Rect) ui.Rect {
	w := o.Width
	if w == 0 {
		w = min(300, r.W*.8)
	}
	w = min(w, r.W)
	h := o.Height
	if h == 0 {
		h = w * .567
		if o.Aspect > 0 {
			h = w / o.Aspect
		}
	}
	h = min(h, r.H)
	y := min(r.H*o.Top, r.H-h)
	return ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + y, W: w, H: h}
}

// scanRounded adds the rounded rectangle w to path, as one closed subpath.
func scanRounded(path *ui.Path, w ui.Rect, r float32) {
	path.MoveTo(w.X+r, w.Y).LineTo(w.X+w.W-r, w.Y).QuadTo(w.X+w.W, w.Y, w.X+w.W, w.Y+r).
		LineTo(w.X+w.W, w.Y+w.H-r).QuadTo(w.X+w.W, w.Y+w.H, w.X+w.W-r, w.Y+w.H).
		LineTo(w.X+r, w.Y+w.H).QuadTo(w.X, w.Y+w.H, w.X, w.Y+w.H-r).
		LineTo(w.X, w.Y+r).QuadTo(w.X, w.Y, w.X+r, w.Y).Close()
}
