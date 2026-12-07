package components

import (
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// HoldToConfirmTone selects the color a hold fills with.
type HoldToConfirmTone int

const (
	// HoldAccent fills with the theme accent.
	HoldAccent HoldToConfirmTone = iota
	// HoldDanger tints the face and fills with the danger color, for an
	// irreversible action.
	HoldDanger
	// HoldNeutral fills with the text color.
	HoldNeutral
)

// HoldToConfirmOptions customizes a hold; the zero value is a 1.2-second
// accent hold with a trash icon and the catalog's done label.
type HoldToConfirmOptions struct {
	// ConfirmedLabel replaces the label once the hold completes, such as
	// "Deleted"; empty uses the catalog's "Done".
	ConfirmedLabel string
	// Duration is how long the hold takes; zero is 1.2 seconds.
	Duration time.Duration
	// Icon leads the label until the hold completes; nil uses lucide.Trash.
	Icon *ui.SVG
	Tone HoldToConfirmTone
}

// HoldToConfirmControl exposes the button element. Keep this handle to follow
// completion with OnChange and Holding after applying Element methods, which
// return ui.Element.
type HoldToConfirmControl struct {
	ui.Element
	holding *ui.Signal[bool]
}

// OnChange runs fn when a hold completes and sets the confirmed signal.
func (h *HoldToConfirmControl) OnChange(fn func()) *HoldToConfirmControl {
	h.Element.OnChange(fn)
	return h
}

// Holding reports a hold in progress, for nearby hints such as "Keep holding".
func (h *HoldToConfirmControl) Holding() ui.Reader[bool] { return h.holding }

// Motion follows the reference component's tokens: a linear fill, a smooth
// rewind, a snappy press and a slightly bouncy width morph.
var (
	holdSmooth   = ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond}}
	holdSnappy   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.12}}
	holdMorph    = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.16}}
	holdEnter    = ui.CubicBezier(0.16, 1, 0.3, 1)
	holdText     = ui.Animation{Duration: 240 * time.Millisecond, Ease: holdEnter}
	holdSlack    = float32(24)
	holdDuration = 1200 * time.Millisecond
)

// holdResize springs the label frame to the width of new text, and its
// ancestors with it, which would otherwise take the new width at once.
func holdResize() s.Attr { return ui.Animate(&ui.Transition{Animation: holdMorph, Size: true}) }

type holdSource uint8

const (
	holdIdle holdSource = iota
	holdPointer
	holdKey
)

// HoldToConfirm creates a button that sets confirmed only after it is held,
// for destructive or hard-to-undo actions a stray click must not trigger. A
// fill tracks the hold linearly from the leading edge; letting go early, or
// sliding well off the button, rewinds it, and completing morphs the label
// and icon into a done state. Holding Space or Enter works too; moving the
// focus away cancels. Set confirmed back to false to reset the button.
//
//	h := HoldToConfirm(deleted, "Hold to delete", HoldToConfirmOptions{ConfirmedLabel: "Deleted", Tone: HoldDanger})
//	h.OnChange(func() { /* delete */ })
//
// Prefer AlertDialog when people need to read the consequences first. The
// label is the accessible name; a localized description explains the hold,
// and completion is announced. Applications own both labels.
func HoldToConfirm(confirmed *ui.Signal[bool], label string, options ...HoldToConfirmOptions) *HoldToConfirmControl {
	c := ui.Current()
	if len(options) > 1 {
		panic("components.HoldToConfirm: at most one options value")
	}
	var o HoldToConfirmOptions
	if len(options) > 0 {
		o = options[0]
	}
	words := localized()
	if o.ConfirmedLabel == "" {
		o.ConfirmedLabel = words.HoldDone
	}
	if o.Duration <= 0 {
		o.Duration = holdDuration
	}
	if o.Icon == nil {
		o.Icon = lucide.Trash()
	}
	b := ui.ButtonBase()
	h := &HoldToConfirmControl{Element: b, holding: ui.NewSignal(false)}

	// fill is how far the hold has come: it follows the clock while held, so
	// a quick re-press resumes rather than starting over, and rewinds, or
	// stays full once confirmed, otherwise.
	fill := ui.NewAnimated(boolToFloat(confirmed.Peek()), holdSmooth)
	source := holdIdle
	rest := func() {
		// Jumping in place zeroes the velocity the linear fill left.
		fill.Jump(fill.Peek())
		fill.Animate(boolToFloat(confirmed.Peek()), holdSmooth)
	}
	begin := func(by holdSource) {
		if source != holdIdle || confirmed.Peek() {
			return
		}
		source = by
		h.holding.Set(true)
		// The fill is the hold's own timing, so it runs while motion is reduced.
		fill.Animate(1, ui.Animation{Duration: time.Duration(float64(o.Duration) * float64(1-fill.Peek())), Ease: ui.Linear, NonMotion: true})
	}
	release := func(by holdSource) {
		if source != by {
			return
		}
		source = holdIdle
		h.holding.Set(false)
		rest()
	}
	ui.Watch(func() bool { return fill.Get() >= 1-1e-4 }, func(full, _ bool) {
		if !full || source == holdIdle {
			return
		}
		source = holdIdle
		h.holding.Set(false)
		confirmed.Set(true)
		b.SetChanged()
		c.Announce(o.ConfirmedLabel)
	})
	ui.Watch(confirmed.Get, func(bool, bool) {
		if source == holdIdle {
			rest()
		}
	})

	b.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			begin(holdPointer)
		case ui.PointerMove:
			r := b.LayoutBounds()
			if source == holdPointer && (ev.X < -holdSlack || ev.Y < -holdSlack || ev.X > r.W+holdSlack || ev.Y > r.H+holdSlack) {
				release(holdPointer)
			}
		case ui.PointerRelease, ui.PointerCancel:
			release(holdPointer)
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter {
			return false
		}
		if !ev.Repeat {
			begin(holdKey)
		}
		return true
	})
	b.OnKeyUp(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter {
			return false
		}
		release(holdKey)
		return true
	})
	b.OnFocus(func(focused bool) {
		if !focused {
			release(holdKey)
		}
	})

	text := func() string {
		if confirmed.Get() {
			return o.ConfirmedLabel
		}
		return label
	}
	b.Label(text)
	b.Description(func() string {
		if confirmed.Get() {
			return ""
		}
		return words.holdHint(o.Duration)
	})

	// The face lightens toward the fill color under the pointer.
	hovered := ui.NewSignal(false)
	b.OnHover(func(in bool) { hovered.Set(in) })
	face := ui.AnimateColorTo(func() s.Color {
		t := ui.Current().Theme()
		if hovered.Get() && !confirmed.Get() {
			return t.Resolve(t.Surface).Mix(t.Resolve(holdColors(t, o.Tone).fill), 0.06)
		}
		return t.Resolve(s.Palette.Surface)
	}, ui.Animation{Duration: 160 * time.Millisecond})
	// Wide buttons press less deeply, so their edges move as far.
	press := ui.AnimateTo(func() float32 {
		if h.holding.Get() && !ui.Current().Preferences().ReduceMotion {
			if b.LayoutBounds().W > 220 {
				return 0.985
			}
			return 0.97
		}
		return 1
	}, holdSnappy)
	b.Style(
		ui.LivePose(ui.AnimatedPose{Scale: press}), holdResize(),
		s.Background(face.Get), s.BorderWidth(1),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(t.Radius), s.Padding(t.Space(1.5), t.Space(3.5)), s.BorderColor(holdColors(t, o.Tone).border))
		}))
	b.Children(func() {
		holdFace(o.Icon, text, confirmed, func(*ui.Theme) s.Color { return holdColors(ui.Current().Theme(), o.Tone).ink }).Style(holdResize())
		// A second, inverted face shows through the fill, so the text changes
		// color exactly at its edge. Positioned children paint above the
		// first face; the outer box spans the border so the fill covers it.
		ui.Show(func() bool { return fill.Get() > 0.001 }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Top(-1), s.Bottom(-1), s.InsetStart(-1), s.InsetEnd(-1)).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0), s.Overflow(s.Clip),
					s.Width(func() s.Length { return s.Percent(min(fill.Get(), 1) * 100) })).Children(func() {
					ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0), s.Justify(s.Center), s.Align(s.Center),
						s.Width(func() s.Length { return s.Percent(100 / max(min(fill.Get(), 1), 0.001)) }),
						themed(func(t *ui.Theme) s.Attr {
							return s.Of(s.Radius(t.Radius), s.Background(holdColors(t, o.Tone).fill))
						})).
						Children(func() {
							holdFace(o.Icon, text, confirmed, func(*ui.Theme) s.Color { return holdColors(ui.Current().Theme(), o.Tone).onFill })
						})
				})
			})
		})
	})
	dimmed(b)
	return h
}

// holdPalette is the colors of a hold's tone in a theme.
type holdPalette struct{ ink, fill, onFill, border s.Color }

func holdColors(t *ui.Theme, tone HoldToConfirmTone) holdPalette {
	r := t.Resolve
	switch tone {
	case HoldDanger:
		return holdPalette{r(s.Palette.Danger), r(s.Palette.Danger), r(s.Palette.Background), r(t.Border).Mix(r(t.Danger), 0.32)}
	case HoldNeutral:
		return holdPalette{r(s.Palette.Text), r(s.Palette.Text), r(s.Palette.Background), r(s.Palette.Border)}
	}
	return holdPalette{r(s.Palette.Text), r(s.Palette.Accent), r(s.Palette.AccentText), r(s.Palette.Border)}
}

// holdFace builds the icon and label. The label frame springs to the width of
// new text while the old text rises out and the new rises in.
func holdFace(icon *ui.SVG, text func() string, done *ui.Signal[bool], color func(*ui.Theme) s.Color) ui.Element {
	// The label's travel is read once: a theme change mid-swap would not show.
	lift := ui.Untrack(func() float32 { return 0.3 * ui.Current().Theme().FontSize })
	swap := s.Of(s.Enter(s.Opacity(0), s.Scale(0.6)), s.Exit(s.Opacity(0), s.Scale(0.6)),
		ui.Animate(&ui.Transition{Animation: holdSnappy, Opacity: true, Pose: true}))
	return ui.Row().Style(s.Align(s.Center), themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(2)), s.TextColor(color(t))) })).Children(func() {
		ui.Box().Style(s.NoShrink(true), s.Justify(s.Center), s.Align(s.Center),
			themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1)), s.Height(t.Rem(1))) })).Children(func() {
			ui.DynamicOn(done.Get, func(done bool) {
				size := themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1)), s.Height(t.Rem(1))) })
				if !done {
					ui.Icon(icon).Style(size, swap)
					return
				}
				check := ui.Box().Style(size, swap)
				// The tick draws itself from its short stroke, as a hand writes it.
				drawn := ui.Keyframes([]ui.Keyframe{
					{Value: 0},
					{At: 80 * time.Millisecond, Value: 0},
					{At: 400 * time.Millisecond, Value: 1, Ease: holdEnter},
				})
				check.Draw(func(p *ui.Painter, r ui.Rect) {
					u := r.W / 24
					var path ui.Path
					path.MoveTo(r.X+4*u, r.Y+12.5*u).LineTo(r.X+9*u, r.Y+17.5*u).LineTo(r.X+20*u, r.Y+6.5*u).Trim(0, drawn.Peek())
					p.StrokePath(&path, 2*u, color(p.Theme()))
				})
				ui.Effect(func() { drawn.Get(); check.Repaint() })
			})
		})
		// The exiting copy takes no room, so the frame sizes to the new text.
		ui.Box().Style(s.Overflow(s.ClipX), holdResize()).Children(func() {
			ui.DynamicOn(text, func(text string) {
				ui.Text(text).Style(s.SingleLine(true), s.NoShrink(true),
					s.Enter(s.Opacity(0), s.Y(lift)), s.Exit(s.Opacity(0), s.Y(-lift)),
					ui.Animate(&ui.Transition{Animation: holdText, Opacity: true, Pose: true, Position: true}))
			})
		})
	})
}
