package components

import (
	"slices"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TagInputControl exposes layout on Element and editing on the draft field.
// Keep this handle to query Changed after applying Element layout methods.
type TagInputControl struct {
	ui.Element
	input   ui.Element
	empty   bool
	changed bool
}

// Changed reports a tag added or removed by the user in this frame.
func (n *TagInputControl) Changed() bool { return n.changed }

// Label names the draft field. Remove buttons are named after their tags.
func (n *TagInputControl) Label(label string) *TagInputControl {
	n.input.Label(label)
	return n
}

// Placeholder shows text in the field while it holds no tags.
func (n *TagInputControl) Placeholder(text string) *TagInputControl {
	if n.empty {
		n.input.Placeholder(text)
	}
	return n
}

// AutoFocus focuses the draft field.
func (n *TagInputControl) AutoFocus() *TagInputControl {
	n.input.AutoFocus()
	return n
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
// Motion follows the reference design's tokens: tags morph, the field height
// glides without overshooting and the pick ring settles quickly.
var (
	tagMorph    = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: .16}}
	tagSmooth   = ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond}}
	tagSnappy   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: .12}}
	tagEnter    = ui.CubicBezier(.16, 1, .3, 1)
	tagStandard = ui.CubicBezier(.22, 1, .36, 1)
	tagInOut    = ui.CubicBezier(.65, 0, .35, 1)
	// New tags scale in where the text was typed; the rest glide aside.
	tagTransition = ui.ElementTransition{
		Animation: &tagMorph, Position: true,
		Enter: &ui.Motion{Scale: .9}, Exit: &ui.Motion{Scale: .9},
	}
	tagBlurIn = []ui.Keyframe{{Value: 4}, {At: 240 * time.Millisecond, Value: 0, Ease: tagEnter}}
	tagPulse  = []ui.Keyframe{
		{Value: 1},
		{At: 180 * time.Millisecond, Value: 1.06, Ease: tagInOut},
		{At: 360 * time.Millisecond, Value: 1, Ease: tagInOut},
	}
)

// Distinct key types keep a tag named like an internal part from sharing its identity.
type (
	tagKey      struct{ tag string }
	tagRingKey  struct{}
	tagDraftKey struct{}
)

type tagInputState struct {
	draft string
	// picked is the tag the next Backspace or Delete removes; "" for none.
	picked, announced string
	// Key handling runs between frames: it reads the tags as last built,
	// moves the pick at once and leaves removals and commits to the build.
	tags     []string
	removals []string
	commit   bool
	atStart  bool
	rtl      bool
	focused  bool
	// built holds the tags shown in the previous frame, so only new ones
	// blur in after the first; blurring and pulses hold their running animations.
	ready     bool
	built     map[string]bool
	blurring  map[string]bool
	pulses    map[string]uint64
	ring      ui.Rect
	ringShown bool
}

// key handles a key the draft field sees before editing it, reporting
// whether it took the key.
func (s *tagInputState) key(k ui.TextKey) bool {
	if k.Mods != 0 {
		return false
	}
	back, forward := ui.KeyLeft, ui.KeyRight
	if s.rtl {
		back, forward = forward, back
	}
	index := len(s.tags)
	if s.picked != "" {
		index = slices.Index(s.tags, s.picked)
	}
	start := k.Text() == "" || s.atStart
	switch {
	case k.Key == ui.KeyEnter:
		if strings.TrimSpace(k.Text()) == "" {
			return false
		}
		s.commit = true
	case (k.Key == ui.KeyBackspace || k.Key == ui.KeyDelete) && s.picked != "":
		s.removals = append(s.removals, s.picked)
		s.tags = slices.Delete(slices.Clone(s.tags), index, index+1)
		s.picked = ""
	case k.Key == ui.KeyBackspace && start && len(s.tags) > 0:
		s.picked = s.tags[len(s.tags)-1]
	case k.Key == back && (start || s.picked != "") && index > 0:
		s.picked = s.tags[index-1]
	case k.Key == forward && s.picked != "":
		s.picked = ""
		if index+1 < len(s.tags) {
			s.picked = s.tags[index+1]
		}
	case k.Key == ui.KeyEscape && s.picked != "":
		s.picked = ""
	default:
		return false
	}
	return true
}

// TagInput edits application-owned *tags, distinct plain strings shown as
// removable pills before a draft field. Enter or a comma adds the trimmed draft, as
// does leaving the field; pasted comma-separated text adds each part. A
// duplicate, compared without case, pulses the existing tag instead; Enter
// keeps such a draft for correction. Backspace at the start of the draft
// picks the last tag and removes it when pressed again; Delete removes a
// picked tag, the arrow keys move the pick and Escape clears it. Clicking a
// tag picks it. Announcements report additions, removals and picks.
//
// Tags wrap onto new rows while the field's height follows on a spring. New
// tags blur and scale in, removed tags leave and the rest glide into place;
// Reduced Motion skips the movement. Applications validate or normalize tags
// after Changed. Each tag animates individually, which suits dozens of tags,
// not hundreds. Key a parent for stable identity; construction resolves
// interaction state.
func TagInput(tags *[]string) *TagInputControl {
	c := ui.Current()
	if tags == nil {
		panic("components.TagInput: tags required")
	}
	t := c.Theme()
	words := localized().messages
	reduce := c.Preferences().ReduceMotion
	n := &TagInputControl{Element: ui.Box().Style(style.MinWidth(0), style.Radius(t.Radius), style.Overflow(style.Clip))}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	state := *ui.Local(n.Element, "tag-input", func() *tagInputState {
		return &tagInputState{built: map[string]bool{}, blurring: map[string]bool{}, pulses: map[string]uint64{}}
	})
	state.rtl = c.Direction() == ui.RightToLeft

	set := func(next []string) {
		*tags = next
		n.changed = true
	}
	remove := func(tag string) {
		if i := slices.Index(*tags, tag); i >= 0 {
			set(slices.Concat((*tags)[:i], (*tags)[i+1:]))
			c.Announce(words.Label("tagRemoved", tag))
		}
	}
	// add reports whether text was taken: added, or empty.
	add := func(text string) bool {
		tag := strings.TrimSpace(text)
		if tag == "" {
			return true
		}
		if i := slices.IndexFunc(*tags, func(s string) bool { return strings.EqualFold(s, tag) }); i >= 0 {
			state.pulses[(*tags)[i]]++
			c.Announce(words.Label("tagExists", (*tags)[i]))
			return false
		}
		set(append(slices.Clip(*tags), tag))
		state.picked = ""
		c.Announce(words.Label("tagAdded", tag))
		return true
	}

	for _, tag := range state.removals {
		remove(tag)
	}
	state.removals = nil
	if state.commit && add(state.draft) {
		state.draft = ""
	}
	state.commit = false
	if !slices.Contains(*tags, state.picked) {
		state.picked = ""
	}
	if state.picked != state.announced && state.picked != "" {
		c.Announce(words.Label("tagSelected", state.picked))
	}
	state.announced = state.picked

	border := style.Palette.Border
	if !n.IsDisabled() {
		switch {
		case n.FocusWithin():
			border = style.Palette.Accent
		case n.Hovered():
			border = t.Border.Mix(t.Text, 0.25)
		}
	}
	n.Background(style.Palette.Surface.Alpha(0.5)).Border(1, n.AnimateColor("border", border, ui.Animation{Duration: 160 * time.Millisecond, Ease: tagStandard}))
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	n.Transition(ui.ElementTransition{Animation: &tagSmooth, Size: true})

	// Pills fill a TextBox's line, so one row matches its height. Under a
	// coarse pointer the line takes TouchMin's square, for the finger.
	// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
	_, line := c.MeasureText(0, ui.Span{Text: "Ag"})
	height, inset := max(line+t.Space(1.5), TouchMin()), t.Space(.75)
	n.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(style.Width(style.Fill), style.NoShrink(true), style.Wrap(true), style.Align(style.Center), style.AlignContent(style.Start), style.Gap(t.Space(1.5)), style.Padding(inset), style.Cursor(style.CursorText))
		var removed string
		var picked ui.Element
		refocus, toggled := false, ""
		row.Children(func() {
			shown := make(map[string]bool, len(*tags))
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, tag := range *tags {
				shown[tag] = true
				// TODO(mygo 1.0): .Height(height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .PaddingStart(t.Space(2.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .PaddingEnd(t.Space(.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingEnd(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Radius(height / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(t.Background.Mix(t.Text, .05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				chip := ui.Row().Key(tagKey{tag}).Style(style.Height(height), style.MinWidth(0), style.MaxWidth(style.Percent(100)), style.NoShrink(true), style.Align(style.Center), style.Gap(t.Space(.5)), style.PaddingStart(t.Space(2.25)), style.PaddingEnd(t.Space(.75)), style.Radius(height/2), style.Background(t.Background.Mix(t.Text, .05)), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.Cursor(style.CursorDefault)).KeepFocus().Transition(tagTransition)
				if tag == state.picked {
					picked = chip
				}
				if state.ready && !state.built[tag] {
					state.blurring[tag] = true
				}
				if state.blurring[tag] {
					// Keyframes run on their own and end at zero under Reduced Motion.
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					blur := chip.Keyframes("blur", tagBlurIn)
					if blur > .01 {
						chip.Blur(blur)
					} else {
						delete(state.blurring, tag)
					}
				}
				if run := state.pulses[tag]; run > 0 {
					scale := chip.Keyframes("pulse", tagPulse, ui.KeyframeOptions{Run: run})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
					chip.TransformOrigin(.5, .5).Scale(scale, scale)
				}
				chip.Children(func() {
					Text(tag).SingleLine().Ellipsis("…").MinWidth(0).Unselectable()
					size := max(t.Space(4), TouchMin())
					// TODO(mygo 1.0): .Size(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Radius(size / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := ui.ButtonBase().Label(words.Label("removeTag", tag)).Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Radius(size/2), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).KeepFocus()
					color := style.Palette.TextMuted
					if tag == state.picked {
						color = style.Palette.Text
					}
					// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if !b.IsDisabled() && (b.Hovered() || b.FocusVisible()) {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						b.Background(style.Palette.Surface)
						color = style.Palette.Text
					}
					pose := style.Transform{}
					// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
					if b.Pressed() {
						pose.Scale = .96
					}
					b.AnimatePose(pose, tagSnappy)
					b.Children(func() {
						// TODO(mygo 1.0): .Size(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						Icon(lucide.X).Style(style.Width(t.Space(3)), style.Height(t.Space(3)), style.TextColor(color))
					})
					// TODO(mygo 1.0): this handler changes removed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						removed, refocus = tag, true
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if chip.Clicked() && removed != tag {
					toggled, refocus = tag, true
				}
			}
			state.built, state.ready = shown, true
			for tag := range state.blurring {
				if !shown[tag] {
					delete(state.blurring, tag)
				}
			}
			for tag := range state.pulses {
				if !shown[tag] {
					delete(state.pulses, tag)
				}
			}

			// The ring rides above the pills and glides between picks; it
			// leaves on the same curve as a removed tag.
			// TODO(mygo 1.0): .Radius(height / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ring := ui.Box().Key(tagRingKey{}).Style(style.Position(style.Absolute), style.Radius(height/2), style.BorderWidth(1), style.BorderColor(style.Palette.
				Accent), style.Background(style.Palette.
				Accent.Alpha(.12))).PassThrough(true).TransformOrigin(.5, .5)

			show := picked.Valid() && picked.LayoutBounds().W > 0
			if show {
				b, r := picked.LayoutBounds(), row.LayoutBounds()
				state.ring = ui.Rect{X: b.X - r.X, Y: b.Y - r.Y, W: b.W, H: b.H}
			}
			box := state.ring
			var opacity, scale float32
			if show {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.NewAnimated) or animate the element's style with ui.Animate(…) (see docs/ui/migration.md#animation)
				opacity = ring.AnimateWith("opacity", 1, 160*time.Millisecond, tagEnter)
			} else {
				opacity = ring.AnimateWith("opacity", 0, 120*time.Millisecond, tagStandard)
			}
			if show && !state.ringShown && opacity < .02 {
				// A ring arriving from nothing scales in where the pick is.
				// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
				box.X, box.Y = ring.Jump("x", box.X), ring.Jump("y", box.Y)
				box.W, box.H = ring.Jump("w", box.W), ring.Jump("h", box.H)
				scale = 1
				if !reduce {
					scale = ring.Jump("scale", .9)
				}
				// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
				c.AnimationFrame()
			} else {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				box.X, box.Y = ring.AnimateTo("x", box.X, tagMorph), ring.AnimateTo("y", box.Y, tagMorph)
				box.W, box.H = ring.AnimateTo("w", box.W, tagMorph), ring.AnimateTo("h", box.H, tagMorph)
				target := float32(.9)
				if show || reduce {
					target = 1
				}
				scale = ring.AnimateTo("scale", target, tagSnappy)
			}
			state.ringShown = show
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Size is an attribute now: put s.Width(…), s.Height(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
			ring.Left(box.X).Top(box.Y).Size(box.W, box.H).Style(ui.LiveOpacity(opacity)).Scale(scale, scale)

			// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep state.draft in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Basis(t.Space(25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MinWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			n.input = ui.TextInputBase(&state.draft).
				OnTextKey(state.key).Key(tagDraftKey{}).Style(style.Grow(1), style.Basis(t.Space(25)), style.MinWidth(t.Space(20)), style.Height(height), style.Padding(0, t.Space(1.25)), ui.Animate(&ui.Transition{Animation: tagMorph, Position: true})).FocusRing(false)

		})
		in := n.input
		if in.Changed() {
			state.picked = ""
		}
		if strings.Contains(state.draft, ",") {
			parts := strings.Split(state.draft, ",")
			for _, part := range parts[:len(parts)-1] {
				add(part)
			}
			state.draft = parts[len(parts)-1]
		}
		focused := in.Focused()
		if state.focused && !focused {
			if add(state.draft) {
				state.draft = ""
			}
			state.picked = ""
		}
		state.focused = focused
		if removed != "" {
			remove(removed)
			state.picked = ""
		}
		if toggled != "" {
			if state.picked == toggled {
				state.picked = ""
			} else {
				state.picked = toggled
			}
		}
		// TODO(mygo 1.0): this handler changes refocus, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		row.OnClick(func() {
			refocus = true
		})
		if refocus && !focused {
			in.Focus()
		}
		a, b := in.TextSelection()
		state.atStart = a == 0 && b == 0
		state.tags = slices.Clone(*tags)
		if n.changed || toggled != "" {
			// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
			c.Invalidate()
		}
	})
	n.empty = len(*tags) == 0
	dimmed(n.Element)
	return n
}
