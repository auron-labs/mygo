// Package shaders provides ambient GPU backgrounds for welcome and empty
// pages: quiet animated fields that follow the pointer and ripple where it
// clicks, behind application content.
//
// Each background is an element that fills its parent; build the page inside
// it with Children. The backgrounds draw only on a GPU renderer
// (ui.Painter.Accelerated), where a full-window shader costs little; on the
// CPU renderer, including ui.Tester, they leave the theme background as it
// is. Reduce Motion freezes their drift and skips ripples; the pointer glow
// remains, without its lag.
package shaders

import (
	"math"
	"time"

	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	"github.com/auron-labs/mygo/ui/shader"
)

// Options configure a background. Zero values take the defaults.
type Options struct {
	// Color is the resting color of the pattern; zero takes the theme's
	// muted text.
	Color style.Color
	// Accent colors what the pointer and ripples touch; zero takes the
	// theme accent.
	Accent style.Color
	// Intensity scales the contrast of the pattern; zero means 1. Values
	// up to 2 stay usable behind text.
	Intensity float32
	// Scale scales the pattern, such as SignalField's dot spacing; zero
	// means 1.
	Scale float32
	// Still freezes the ambient drift while pointer feedback continues.
	Still bool
	// Inert ignores the pointer: no glow and no ripples.
	Inert bool
}

// MaxRipples is how many click ripples a background shows at once; a new
// click replaces the oldest.
const MaxRipples = 6

// rippleLife is how long a ripple stays visible.
const rippleLife = 1400 * time.Millisecond

// timeWrap keeps the time uniform small enough for float32 precision; the
// drift is slow, so the jump once in this period goes unnoticed.
const timeWrap = 3600.0

// driftFrame is how often the ambient drift moves on. It is slow, and each
// of its frames paints the whole window again, so following every refresh
// of the display would cost much for nothing to see. Ripples spread fast,
// and move with the display.
const driftFrame = 50 * time.Millisecond

type ripple struct {
	x, y float32
	at   time.Time
}

// states are the live backgrounds' states, by element, for Ripple.
var states = map[ui.Element]*state{}

// state is what a background keeps between frames.
type state struct {
	start         time.Time
	ripples       [MaxRipples]ripple
	next          int
	lastX, lastY  float32
	seenPointer   bool
	rippling      func() bool
	values        *shader.Values
	rippleUniform [MaxRipples * 4]float32
}

// press records a ripple at x, y.
func (s *state) press(x, y float32, at time.Time) {
	s.ripples[s.next] = ripple{x: x, y: y, at: at}
	s.next = (s.next + 1) % MaxRipples
}

// liveRipples fills the ripple uniform for now: x, y, age in seconds and
// strength, 0 for slots without a live ripple. It reports how many live.
func (s *state) liveRipples(now time.Time) int {
	live := 0
	for i, r := range s.ripples {
		age := now.Sub(r.at)
		strength := float32(0)
		if !r.at.IsZero() && age >= 0 && age < rippleLife {
			strength = 1
			live++
		}
		s.rippleUniform[i*4+0] = r.x
		s.rippleUniform[i*4+1] = r.y
		s.rippleUniform[i*4+2] = float32(age.Seconds())
		s.rippleUniform[i*4+3] = strength
	}
	return live
}

// effect is one background's compiled shader and its uniforms.
type effect struct {
	key                                                 string
	shader                                              *shader.Shader
	time, pointer, ripples, color, accent, level, scale shader.Uniform
	defaultColor                                        func(ui.Theme) style.Color
}

// Ripple ripples background, an element a background function returned, where
// the pointer last was over it, as a click there does. Content that takes the
// pointer's input itself, such as components.Honeycomb with its OnPress,
// hides its presses from the background, and calls Ripple for them. It does
// nothing where the background skips ripples.
//
// TODO(mygo 1.0): needs the pointer's position over content that follows the
// pointer itself (OnPointerMove reaches only the innermost element): until
// the pointer has passed over the background outside such content, Ripple has
// no position and does nothing.
func Ripple(background ui.Element) {
	s := states[background]
	if s == nil || s.rippling == nil || !s.rippling() || !s.seenPointer {
		return
	}
	s.press(s.lastX, s.lastY, ui.Current().Now())
}

func newEffect(key, source string, defaultColor func(ui.Theme) style.Color) *effect {
	sh := shader.MustCompile(source)
	return &effect{
		key: key, shader: sh, defaultColor: defaultColor,
		time: sh.Uniform("Time"), pointer: sh.Uniform("Pointer"), ripples: sh.Uniform("Ripples"),
		color: sh.Uniform("Tint"), accent: sh.Uniform("Accent"), level: sh.Uniform("Intensity"), scale: sh.Uniform("Scale"),
	}
}

func (fx *effect) build(o Options) ui.Element {
	c := ui.Current()
	root := ui.Box().Key(fx.key).Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip))
	s := &state{values: fx.shader.NewValues()}
	states[root] = s
	ui.OnCleanup(func() { delete(states, root) })
	reduced := func() bool { return ui.Untrack(func() bool { return c.Preferences().ReduceMotion }) }

	level, scale := o.Intensity, o.Scale
	if level <= 0 {
		level = 1
	}
	if scale <= 0 {
		scale = 1
	}

	var px, py, presence *ui.Animated
	if !o.Inert {
		pos := ui.NewSignal([2]float32{})
		over := ui.NewSignal(false)
		spring := ui.SpringOptions{Duration: 450 * time.Millisecond}
		px = ui.Spring(func() float32 { return pos.Get()[0] }, spring)
		py = ui.Spring(func() float32 { return pos.Get()[1] }, spring)
		presence = ui.AnimateTo(func() float32 {
			if over.Get() {
				return 1
			}
			return 0
		}, ui.Animation{Duration: 600 * time.Millisecond})
		ui.Effect(func() {
			px.Get()
			py.Get()
			presence.Get()
			root.Repaint()
		})
		root.OnHover(func(in bool) { over.Set(in) })
		root.OnPointerMove(func(x, y float32) {
			s.lastX, s.lastY = x, y
			if !s.seenPointer {
				// The glow appears where the pointer enters rather than
				// gliding in from the corner.
				s.seenPointer = true
				px.Jump(x)
				py.Jump(y)
			}
			pos.Set([2]float32{x, y})
		})
		s.rippling = func() bool { return !reduced() }
		// Clicks on content pass through: the handler only watches.
		// Content taking its own input hides its presses from it, so
		// such content reports them with Ripple.
		root.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress && ev.Button == 0 && s.rippling() {
				s.press(ev.X, ev.Y, c.Now())
			}
		})
	}

	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !p.Accelerated() {
			return
		}
		t := ui.Current().Theme()
		color, accent := o.Color, o.Accent
		if color == (style.Color{}) {
			color = fx.defaultColor(*t)
		}
		if accent == (style.Color{}) {
			accent = style.Palette.Accent
		}
		reduce := reduced()
		var pointerX, pointerY, glow float32
		if px != nil {
			pointerX, pointerY, glow = s.lastX, s.lastY, presence.Peek()
			if !reduce {
				pointerX, pointerY = px.Peek(), py.Peek()
			}
		}
		now := p.Now()
		if s.start.IsZero() {
			s.start = now
		}
		elapsed, drifting := float32(0), !o.Still && !reduce
		if drifting {
			elapsed = float32(math.Mod(now.Sub(s.start).Seconds(), timeWrap))
		}
		live := s.liveRipples(now)
		s.values.
			Float(fx.time, elapsed).
			Vec3(fx.pointer, pointerX, pointerY, glow).
			Floats(fx.ripples, s.rippleUniform[:]...).
			Color(fx.color, color).
			Color(fx.accent, accent).
			Float(fx.level, level).
			Float(fx.scale, scale)
		fx.shader.Draw(p, r, shader.Options{Values: s.values})
		switch {
		case live > 0:
			p.AnimationFrame()
		case drifting:
			p.RepaintAfter(driftFrame)
		}
	})
}
