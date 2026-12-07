package timechart

import (
	"math"

	"github.com/auron-labs/mygo/ui"
)

// Range is the visible x-interval of one or more charts, kept inside the
// bounds of the data. Charts that share a Range zoom, pan and show the
// hover crosshair together. A Range belongs to the UI thread; what it holds is
// in signals, so what reads Visible and Crosshair follows it.
type Range struct {
	// MinSpan is the narrowest interval zooming reaches; NewRange sets a
	// millionth of the bounds.
	MinSpan float64

	min, max float64
	view     *ui.Signal[[2]float64]

	cross *ui.Signal[crosshair]
	// crossOwner is the chart the pointer is over, which alone removes it.
	crossOwner *Chart
}

type crosshair struct {
	x  float64
	ok bool
}

// NewRange returns a Range that shows all of from to to.
func NewRange(from, to float64) *Range {
	if to < from {
		from, to = to, from
	}
	return &Range{
		MinSpan: (to - from) * 1e-6, min: from, max: to,
		view: ui.NewSignal([2]float64{from, to}), cross: ui.NewSignal(crosshair{}),
	}
}

// Bounds returns the extent of the data, which the visible interval never leaves.
func (r *Range) Bounds() (from, to float64) { return r.min, r.max }

// Visible returns the interval shown.
func (r *Range) Visible() (lo, hi float64) {
	v := r.view.Get()
	return v[0], v[1]
}

// now is Visible for handlers, which do not track.
func (r *Range) now() (lo, hi float64) {
	v := r.view.Peek()
	return v[0], v[1]
}

// Set shows lo to hi, narrowed or widened to the allowed span and moved
// inside the bounds.
func (r *Range) Set(lo, hi float64) {
	if math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return
	}
	span := max(hi-lo, r.MinSpan)
	span = min(span, r.max-r.min)
	lo = max(r.min, min(lo, r.max-span))
	r.view.Set([2]float64{lo, lo + span})
}

// ZoomAt scales the visible span by factor, below 1 to zoom in, keeping the
// value at anchor at the same place on screen.
func (r *Range) ZoomAt(anchor, factor float64) {
	lo, hi := r.now()
	span := hi - lo
	if span <= 0 || factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return
	}
	next := max(r.MinSpan, min(span*factor, r.max-r.min))
	at := (anchor - lo) / span
	r.Set(anchor-at*next, anchor-at*next+next)
}

// Pan moves the visible interval by delta, stopping at the bounds.
func (r *Range) Pan(delta float64) {
	lo, hi := r.now()
	r.Set(lo+delta, hi+delta)
}

// Reset shows all of the data.
func (r *Range) Reset() { r.view.Set([2]float64{r.min, r.max}) }

// Crosshair returns the x the pointer hovers in any linked chart.
func (r *Range) Crosshair() (x float64, ok bool) {
	c := r.cross.Get()
	return c.x, c.ok
}

// SetCrosshair shows the crosshair at x in every linked chart; ClearCrosshair removes it.
func (r *Range) SetCrosshair(x float64) {
	r.cross.Set(crosshair{x, true})
	r.crossOwner = nil
}

// ClearCrosshair removes the crosshair.
func (r *Range) ClearCrosshair() {
	r.cross.Set(crosshair{})
	r.crossOwner = nil
}
