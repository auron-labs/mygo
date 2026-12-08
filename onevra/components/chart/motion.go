package chart

import (
	"math"
	"slices"
	"time"

	"github.com/auron-labs/mygo/ui"
	base "github.com/auron-labs/mygo/ui/chart"
)

// motion moves a set of numbers from where they were to new targets on one
// shared progress, so stacked edges and pie boundaries stay joined while they
// move. MyGo owns the clock, easing and frame scheduling; Reduced Motion and
// disabled animations make the progress arrive at once. Make it while the
// chart is made.
type motion struct {
	progress     *ui.Animated
	changed      *ui.Signal[int]
	keys         []string
	from, target []float64
}

func newMotion() *motion {
	return &motion{progress: ui.NewAnimated(1, ui.Animation{}), changed: ui.NewSignal(0)}
}

// dataAnimation is the transition of data values for opts.
func dataAnimation(opts Options) (ui.Animation, bool) {
	switch {
	case opts.AnimationDuration < 0:
		return ui.Animation{}, false
	case opts.AnimationDuration == 0:
		return ui.Animation{Duration: 300 * time.Millisecond}, true
	}
	return ui.Animation{Duration: opts.AnimationDuration}, true
}

// retarget heads for values. They continue the previous ones, and move
// gradually, only when keys are the same and the same values are missing;
// otherwise, and when animate is false, they appear at once. A transition
// under way continues from where it is, as caller-owned slices may have
// changed in place: no application data is retained.
func (m *motion) retarget(keys []string, values []float64, a ui.Animation, animate bool) {
	compatible := slices.Equal(m.keys, keys) && len(m.target) == len(values)
	if compatible {
		for i, v := range values {
			if finite(v) != finite(m.target[i]) {
				compatible = false
				break
			}
		}
	}
	if !compatible || !animate {
		m.keys = slices.Clone(keys)
		m.from, m.target = slices.Clone(values), slices.Clone(values)
		m.progress.Jump(1)
		m.changed.Set(m.changed.Peek() + 1)
		return
	}
	if slices.EqualFunc(values, m.target, func(a, b float64) bool { return a == b || (math.IsNaN(a) && math.IsNaN(b)) }) {
		return
	}
	m.from, m.target = m.sample(), slices.Clone(values)
	m.progress.Jump(0)
	m.progress.Animate(1, a)
	m.changed.Set(m.changed.Peek() + 1)
}

// sample returns the values as of the last frame, without following them.
func (m *motion) sample() []float64 {
	return interpolateValues(m.from, m.target, m.progress.Peek())
}

// values returns the values as of this frame; what reads it follows them as
// they move.
func (m *motion) values() []float64 {
	m.changed.Get()
	return interpolateValues(m.from, m.target, m.progress.Get())
}

func interpolateValues(from, to []float64, progress float32) []float64 {
	values := make([]float64, len(to))
	for i, value := range to {
		switch {
		case progress >= 1 || !finite(value):
			values[i] = value
		case progress <= 0:
			values[i] = from[i]
		default:
			// A convex combination avoids overflowing (to - from) for large data.
			values[i] = from[i]*(1-float64(progress)) + value*float64(progress)
		}
	}
	return values
}

// vector flattens what p shows into the numbers a motion moves, named by the
// labels and series they belong to.
func (p prepared) vector(data Data) (keys []string, values []float64) {
	if !p.valid {
		return nil, nil
	}
	keys = slices.Clone(data.Labels)
	values = make([]float64, 0, 2+len(data.Labels)*len(p.series))
	values = append(values, p.y.Lo, p.y.Hi)
	for k, j := range p.series {
		keys = append(keys, data.Series[j].ID)
		values = append(values, p.values[k]...)
	}
	return keys, values
}

// with returns p showing the numbers vector flattened, as a motion moved them.
func (p prepared) with(kind kind, columns int, values []float64) prepared {
	if !p.valid {
		return p
	}
	p.y.Lo, p.y.Hi = values[0], values[1]
	shown := make([][]float64, len(p.values))
	for k := range shown {
		shown[k] = values[2+k*columns : 2+(k+1)*columns]
	}
	p.values = shown
	if kind == stacks {
		p.restack()
	}
	return p
}

// animateSlices returns arcs with the boundaries a motion has moved to.
func animateSlices(arcs []base.Slice, boundaries []float64) []base.Slice {
	shown := slices.Clone(arcs)
	start := 0.0
	for i := range shown {
		shown[i].Start, shown[i].End = start, boundaries[i]
		start = boundaries[i]
	}
	return shown
}

// boundaryKeys names the boundaries of slices a motion moves.
func boundaryKeys(data []Slice, indices []int, arcs []base.Slice) (keys []string, boundaries []float64) {
	keys, boundaries = make([]string, len(indices)), make([]float64, len(arcs))
	for j, i := range indices {
		keys[j], boundaries[j] = data[i].ID, arcs[j].End
	}
	return keys, boundaries
}

// retargetKeyed heads for values, one for each of keys. A number whose key was
// there moves on from where it is, even in the middle of a transition; a new
// one starts at enter(i), or at once at its target without enter. With jump,
// all appear at once.
func (m *motion) retargetKeyed(keys []string, values []float64, a ui.Animation, jump bool, enter func(i int) float64) {
	if !jump && slices.Equal(m.keys, keys) && slices.Equal(m.target, values) {
		return
	}
	from := slices.Clone(values)
	if !jump {
		now := m.sample()
		at := make(map[string]int, len(m.keys))
		for j, k := range m.keys {
			at[k] = j
		}
		for i, k := range keys {
			if j, ok := at[k]; ok {
				from[i] = now[j]
			} else if enter != nil {
				from[i] = enter(i)
			}
		}
	}
	m.keys, m.from, m.target = slices.Clone(keys), from, slices.Clone(values)
	if jump {
		m.progress.Jump(1)
	} else {
		m.progress.Jump(0)
		m.progress.Animate(1, a)
	}
	m.changed.Set(m.changed.Peek() + 1)
}

// follow subscribes what reads it to the motion, without making its values.
func (m *motion) follow() {
	m.changed.Get()
	m.progress.Get()
}
