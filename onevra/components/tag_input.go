package components

import (
	"slices"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// TagInputControl exposes layout on Element and editing on the draft field.
// Keep this handle to call OnChange after applying Element layout methods.
type TagInputControl struct {
	ui.Element
	input    *ui.TextInputElement
	tags     *ui.Signal[[]string]
	onChange func()
}

// OnChange runs fn after the user adds or removes a tag, not when the
// application sets the tags.
func (n *TagInputControl) OnChange(fn func()) *TagInputControl {
	n.onChange = fn
	return n
}

// Label names the draft field. Remove buttons are named after their tags.
func (n *TagInputControl) Label(label string) *TagInputControl {
	n.input.Label(label)
	return n
}

// Placeholder shows text in the field while it holds no tags.
func (n *TagInputControl) Placeholder(text string) *TagInputControl {
	n.input.Placeholder(func() string {
		if len(n.tags.Get()) == 0 {
			return text
		}
		return ""
	})
	return n
}

// AutoFocus focuses the draft field.
func (n *TagInputControl) AutoFocus() *TagInputControl {
	n.input.AutoFocus()
	return n
}

// Motion follows the reference design's tokens: tags morph, the field height
// glides without overshooting and the pick ring settles quickly.
var (
	tagMorph  = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: .16}}
	tagSmooth = ui.Animation{Spring: ui.SpringOptions{Duration: 400 * time.Millisecond}}
	tagSnappy = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: .12}}
	tagInOut  = ui.CubicBezier(.65, 0, .35, 1)
	tagPulse  = []ui.Keyframe{
		{Value: 1},
		{At: 180 * time.Millisecond, Value: 1.06, Ease: tagInOut},
		{At: 360 * time.Millisecond, Value: 1, Ease: tagInOut},
	}
)

// tagRingKey is the identity the pick ring shares as it glides between tags.
type tagRingKey struct{}

// tagDup says which tag a duplicate draft pulsed, and counts the pulses.
type tagDup struct {
	tag string
	n   int
}

// tagHeight is a pill's height. Pills fill a TextBox's line, so one row
// matches its height; under a coarse pointer the line takes TouchMin's
// square, for the finger.
func tagHeight(t *ui.Theme) float32 {
	return max(ui.ShapeText("Ag", s.Of(), 0).Height+t.Space(1.5), TouchMin())
}

// TagInput edits application-owned tags, distinct plain strings shown as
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
// in OnChange. Each tag animates individually, which suits dozens of tags,
// not hundreds. Make the signal with ui.NewSignalFunc(tags, slices.Equal).
func TagInput(tags *ui.Signal[[]string]) *TagInputControl {
	if tags == nil {
		panic("components.TagInput: tags required")
	}
	c := ui.Current()
	words := localized().messages
	n := &TagInputControl{tags: tags}
	box := ui.Box()
	n.Element = box
	draft, picked, dup := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(tagDup{})

	set := func(next []string) {
		tags.Set(next)
		if n.onChange != nil {
			n.onChange()
		}
	}
	remove := func(tag string) {
		list := tags.Peek()
		if i := slices.Index(list, tag); i >= 0 {
			set(slices.Concat(list[:i], list[i+1:]))
			c.Announce(words.Label("tagRemoved", tag))
		}
	}
	// add reports whether text was taken: added, or empty.
	add := func(text string) bool {
		tag := strings.TrimSpace(text)
		if tag == "" {
			return true
		}
		list := tags.Peek()
		if i := slices.IndexFunc(list, func(s string) bool { return strings.EqualFold(s, tag) }); i >= 0 {
			dup.Set(tagDup{list[i], dup.Peek().n + 1})
			c.Announce(words.Label("tagExists", list[i]))
			return false
		}
		set(append(slices.Clip(list), tag))
		picked.Set("")
		c.Announce(words.Label("tagAdded", tag))
		return true
	}
	// A tag the application took away cannot stay picked.
	ui.WatchFunc(tags.Get, func(list, _ []string) {
		if !slices.Contains(list, picked.Peek()) {
			picked.Set("")
		}
	}, slices.Equal)
	ui.Watch(picked.Get, func(tag, _ string) {
		if tag != "" {
			c.Announce(words.Label("tagSelected", tag))
		}
	})

	// key handles a key the draft field sees before editing it, reporting
	// whether it took the key.
	key := func(k ui.TextKey) bool {
		if k.Mods != 0 {
			return false
		}
		back, forward := ui.KeyLeft, ui.KeyRight
		if c.Direction() == ui.RightToLeft {
			back, forward = forward, back
		}
		list, pick := tags.Peek(), picked.Peek()
		index := len(list)
		if pick != "" {
			index = slices.Index(list, pick)
		}
		a, b := n.input.TextSelection()
		start := k.Text() == "" || a == 0 && b == 0
		switch {
		case k.Key == ui.KeyEnter:
			if strings.TrimSpace(k.Text()) == "" {
				return false
			}
			if add(k.Text()) {
				k.SetText("")
			}
		case (k.Key == ui.KeyBackspace || k.Key == ui.KeyDelete) && pick != "":
			picked.Set("")
			remove(pick)
		case k.Key == ui.KeyBackspace && start && len(list) > 0:
			picked.Set(list[len(list)-1])
		case k.Key == back && (start || pick != "") && index > 0:
			picked.Set(list[index-1])
		case k.Key == forward && pick != "":
			next := ""
			if index+1 < len(list) {
				next = list[index+1]
			}
			picked.Set(next)
		case k.Key == ui.KeyEscape && pick != "":
			picked.Set("")
		default:
			return false
		}
		return true
	}
	// Typing clears the pick, and a comma ends a tag, typed or pasted.
	changed := func() {
		picked.Set("")
		text := draft.Peek()
		if !strings.Contains(text, ",") {
			return
		}
		parts := strings.Split(text, ",")
		for _, part := range parts[:len(parts)-1] {
			add(part)
		}
		draft.Set(parts[len(parts)-1])
	}
	focusDraft := func() { n.input.Focus() }

	box.Style(
		s.MinWidth(0), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface.Alpha(0.5)),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(t.Radius), s.Hover(s.BorderColor(t.Border.Mix(t.Text, 0.25))))
		}),
		s.When(func() bool { return box.FocusWithin() }, s.BorderColor(s.Palette.Accent), s.Hover(s.BorderColor(s.Palette.Accent))),
		ui.Animate(&ui.Transition{Animation: tagSmooth, Size: true, Colors: true}))
	box.Children(func() {
		row := ui.Row().Style(
			s.Width(s.Fill), s.NoShrink(true), s.Wrap(true), s.Align(s.Center), s.AlignContent(s.Start), s.Cursor(s.CursorText),
			themed(func(t *ui.Theme) s.Attr { return s.Of(s.Gap(t.Space(1.5)), s.Padding(t.Space(.75))) }))
		row.OnClick(focusDraft)
		row.Children(func() {
			ui.For(tags, func(tag string) string { return tag }, func(tag string) {
				tagPill(tag, picked, dup, func() {
					if picked.Peek() == tag {
						picked.Set("")
					} else {
						picked.Set(tag)
					}
					focusDraft()
				}, func() {
					remove(tag)
					picked.Set("")
					focusDraft()
				}, words.Label("removeTag", tag))
			})
			n.input = ui.TextInputBase(draft).OnTextKey(key).OnChange(changed)
			n.input.OnFocus(func(in bool) {
				if !in {
					if add(draft.Peek()) {
						draft.Set("")
					}
					picked.Set("")
				}
			}).Style(
				s.Grow(1), ui.Animate(&ui.Transition{Animation: tagMorph, Position: true}),
				themed(func(t *ui.Theme) s.Attr {
					return s.Of(s.Basis(t.Space(25)), s.MinWidth(t.Space(20)), s.Height(tagHeight(t)), s.Padding(0, t.Space(1.25)))
				})).FocusRing(false)
		})
	})
	dimmed(box)
	return n
}

// tagPill is a tag's removable pill. Pressing it toggles the pick; the
// ring around the picked pill glides to the next pick.
func tagPill(tag string, picked *ui.Signal[string], dup *ui.Signal[tagDup], toggle, remove func(), removeLabel string) {
	pulse := ui.NewAnimated(1, tagSnappy)
	first := true
	ui.Watch(dup.Get, func(d, _ tagDup) {
		if !first && d.tag == tag {
			pulse.Play(tagPulse)
		}
		first = false
	})
	isPicked := func() bool { return picked.Get() == tag }
	chip := ui.Row().KeepFocus().Style(
		s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.NoShrink(true), s.Align(s.Center), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Cursor(s.CursorDefault),
		themed(func(t *ui.Theme) s.Attr {
			height := tagHeight(t)
			return s.Of(
				s.Height(height), s.Gap(t.Space(.5)), s.PaddingStart(t.Space(2.25)), s.PaddingEnd(t.Space(.75)),
				s.Radius(height/2), s.Background(t.Background.Mix(t.Text, .05)))
		}),
		// New tags scale in where the text was typed; the rest glide aside.
		s.Enter(s.Opacity(0), s.Scale(.9), s.Blur(4)), s.Exit(s.Opacity(0), s.Scale(.9)),
		ui.Animate(&ui.Transition{Animation: tagMorph, Position: true, Pose: true, Opacity: true}),
		ui.LivePose(ui.AnimatedPose{Scale: pulse}))
	chip.OnClick(toggle)
	chip.Children(func() {
		Text(tag).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).Unselectable()
		ui.ButtonBase().Label(removeLabel).KeepFocus().OnClick(remove).Style(
			s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.TextColor(s.Palette.TextMuted), s.When(isPicked, s.TextColor(s.Palette.Text)),
			s.Hover(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text)),
			s.FocusVisible(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text)),
			s.Pressed(s.Scale(.96)),
			themed(func(t *ui.Theme) s.Attr {
				size := max(t.Space(4), TouchMin())
				return s.Of(s.Width(size), s.Height(size), s.Radius(size/2))
			}),
			ui.Animate(&ui.Transition{Animation: tagSnappy, Pose: true, Colors: true})).
			Children(func() {
				Icon(lucide.X).Style(themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Space(3)), s.Height(t.Space(3))) }))
			})
		// The ring rides above the pill it picks, and arrives from the one
		// picked before.
		ui.Show(isPicked, func() {
			ui.Box().PassThrough(true).Style(
				s.Position(s.Absolute), s.Top(-1), s.Left(-1), s.Right(-1), s.Bottom(-1), s.BorderWidth(1),
				s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(.12)),
				themed(func(t *ui.Theme) s.Attr { return s.Radius(tagHeight(t) / 2) }),
				s.Enter(s.Opacity(0), s.Scale(.9)), s.Exit(s.Opacity(0), s.Scale(.9)),
				ui.Animate(&ui.Transition{Animation: tagMorph, Pose: true, Opacity: true, Position: true, Size: true, Match: tagRingKey{}}))
		})
	})
}
