package components

import (
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/auron-labs/mygo/onevra/internal/l10n"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// AvatarGroupMember is one person in an AvatarGroup.
type AvatarGroupMember struct {
	// Name is the accessible name, hover hint and source of the initials.
	// Members keep their identity by name, and by order among equal names.
	Name   string
	Image  ui.Reader[ui.ImageSource]
	Status AvatarStatus
}

// AvatarGroupOptions customize an AvatarGroup.
type AvatarGroupOptions struct {
	// Max is how many avatars show before the rest collapse into one "+N"
	// chip: 4 when zero; a negative Max collapses everyone.
	Max int
	// Size is the avatar and chip diameter in DIPs; zero uses Avatar's
	// standard size.
	Size float32
	// Overlap is how far each avatar covers the one before it, in DIPs: a
	// sixth of the diameter when zero; a negative value leaves that much
	// space between avatars instead.
	Overlap float32
	// Reverse puts the first member in front, so each avatar tucks behind
	// the one before it instead of covering it.
	Reverse bool
	// Label names the group for assistive technology; empty uses the
	// localized "Team members".
	Label string
}

const avatarGroupDuration = 200 * time.Millisecond

// avatarGroupKey keys a member's slot by name and occurrence of that name.
type avatarGroupKey struct {
	name string
	n    int
}

// avatarGroupOverflowKey keys the overflow chip's slot.
type avatarGroupOverflowKey struct{}

// avatarGroupEntry is one slot to build, in paint order.
type avatarGroupEntry struct {
	key    any
	member AvatarGroupMember
}

// avatarGroupMembers is what an AvatarGroup takes as its members: a slice, or
// a function, signal or memo giving one, which the group follows.
type avatarGroupMembers interface {
	[]AvatarGroupMember | func() []AvatarGroupMember | *ui.Signal[[]AvatarGroupMember] | *ui.Memo[[]AvatarGroupMember]
}

func avatarGroupMembersOf[V avatarGroupMembers](members V) func() []AvatarGroupMember {
	switch x := any(members).(type) {
	case func() []AvatarGroupMember:
		return x
	case *ui.Signal[[]AvatarGroupMember]:
		return x.Get
	case *ui.Memo[[]AvatarGroupMember]:
		return x.Get
	}
	list := any(members).([]AvatarGroupMember)
	return func() []AvatarGroupMember { return list }
}

// AvatarGroup creates an overlapping stack of members in order. Members past
// Max collapse into an overflow chip, so long lists build only what shows.
// Pointing at the stack loosens it and lifts the member under the pointer,
// which names itself in a tooltip; members joining or leaving open or close
// their slots and the overflow count rolls the way it moved. Reduced Motion
// keeps the stack still. Overlap and Reverse adjust how the avatars cover one
// another. Give it a signal or a function as its members to change them.
// Applications own members, photos and localized labels.
func AvatarGroup[V avatarGroupMembers](members V, options AvatarGroupOptions) ui.Element {
	c := ui.Current()
	list := avatarGroupMembersOf(members)
	limit := func() int {
		limit := options.Max
		if limit == 0 {
			limit = 4
		}
		return min(max(0, limit), len(list()))
	}
	overflow := func() int { return len(list()) - limit() }
	label := options.Label
	if label == "" {
		label = l10n.In(c.Locale()).Text("avatarGroup")
	}
	// entries are the slots to build, in paint order. The stack paints them in
	// order, so the last built covers the ones before it: reversing puts the
	// first member in front.
	entries := func() []avatarGroupEntry {
		all := list()
		seen := map[string]int{}
		out := make([]avatarGroupEntry, 0, limit()+1)
		for _, m := range all[:limit()] {
			out = append(out, avatarGroupEntry{key: avatarGroupKey{m.Name, seen[m.Name]}, member: m})
			seen[m.Name]++
		}
		if overflow() > 0 {
			out = append(out, avatarGroupEntry{key: avatarGroupOverflowKey{}})
		}
		if options.Reverse {
			slices.Reverse(out)
		}
		return out
	}
	fanned := ui.NewSignal(false)
	hovered := ui.NewSignal[any](nil)
	group := ui.Row().Style(s.NoShrink(true), s.AlignSelf(s.Start), s.Reverse(options.Reverse),
		themed(func(t *ui.Theme) s.Attr {
			d := avatarDiameter(t, options.Size)
			overlap := avatarGroupOverlap(options.Overlap, d)
			switch {
			case overlap > 0:
				return s.Of(s.Height(d), s.PaddingStart(overlap))
			case overlap < 0:
				return s.Of(s.Height(d), s.Gap(-overlap))
			}
			return s.Height(d)
		})).
		Role(ui.RoleGroup).Label(label).
		OnHover(func(in bool) { fanned.Set(in) })
	group.Children(func() {
		ui.For(entries, func(e avatarGroupEntry) any { return e.key }, func(entry avatarGroupEntry) {
			slot := ui.Row().Style(s.NoShrink(true),
				themed(func(t *ui.Theme) s.Attr {
					d := avatarDiameter(t, options.Size)
					overlap := avatarGroupOverlap(options.Overlap, d)
					if overlap > 0 {
						return s.Of(s.Height(d), s.MarginStart(-overlap))
					}
					return s.Height(d)
				}),
				s.Dynamic(func() s.Attr { return avatarGroupFan(c, entry.key, entries(), options, fanned.Get(), hovered.Get()) }),
				s.Enter(s.Collapse(true), s.Scale(.9)), s.Exit(s.Collapse(true), s.Scale(.9)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: avatarGroupDuration, Ease: ui.EaseInOut}})).
				OnHover(func(in bool) {
					switch {
					case in:
						hovered.Set(entry.key)
					case hovered.Peek() == entry.key:
						hovered.Set(nil)
					}
				})
			slot.Children(func() {
				if entry.key == (avatarGroupOverflowKey{}) {
					avatarGroupChip(options.Size, overflow)
					return
				}
				a := avatar(entry.member.Name, AvatarOptions{
					Image: entry.member.Image, Status: entry.member.Status, Size: options.Size,
				}, 2)
				// Hovering turns the separator in front of the member into the
				// accent rather than adding another outline over it.
				a.Style(s.Hover(s.BorderColor(s.Palette.Accent)))
				// The tooltip repeats the accessible name, so it adds no description.
				Tooltip(a, entry.member.Name)
				a.Description("")
			})
		})
	})
	return group
}

// avatarGroupChip makes the "+N" chip. The count rolls: more people rise in
// from below, fewer drop in from above.
func avatarGroupChip(size float32, count func() int) {
	c := ui.Current()
	direction := ui.NewSignal(1)
	ui.Watch(count, func(n, prev int) {
		if n > prev {
			direction.Set(1)
		} else if n < prev {
			direction.Set(-1)
		}
	})
	shift := func() float32 { return avatarDiameter(c.Theme(), size) * .2 * float32(direction.Get()) }
	chip := ui.Box().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
		s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.TextMuted), s.BorderWidth(2), s.BorderColor(s.Palette.Surface),
		s.Hover(s.BorderColor(s.Palette.Accent)),
		themed(func(t *ui.Theme) s.Attr {
			d := avatarDiameter(t, size)
			return s.Of(s.Width(d), s.Height(d), s.Radius(d/2))
		})).
		Role(ui.RoleImage).
		ChildExit(s.Dynamic(func() s.Attr { return s.Of(s.Opacity(0), s.Y(-shift())) }))
	chip.Label(func() string { return l10n.In(c.Locale()).Count("avatarGroupMore", count()) })
	chip.Children(func() {
		ui.DynamicOn(count, func(n int) {
			ui.Text("+"+strconv.Itoa(n)).Style(s.SingleLine(true), s.FontWeight(500),
				themed(func(t *ui.Theme) s.Attr { return s.FontSize(avatarFontSize(avatarDiameter(t, size))) }),
				s.Enter(s.Opacity(0), s.Y(ui.Untrack(shift))),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: avatarGroupDuration}})).Unselectable()
		})
	})
}

// avatarGroupFan is the pose of the slot with key among entries: hovering the
// group loosens the overlap from the center; the hovered member rises and its
// neighbors ease aside. Reverse builds the slots in the other order, so its
// offsets turn the other way.
func avatarGroupFan(c *ui.Context, key any, entries []avatarGroupEntry, options AvatarGroupOptions, fanned bool, hovered any) s.Attr {
	if c.Preferences().ReduceMotion {
		return s.Of(s.X(0), s.Y(0))
	}
	spread := avatarGroupOverlap(options.Overlap, avatarDiameter(c.Theme(), options.Size))
	if spread < 0 {
		spread = -spread
	}
	direction := float32(1)
	if options.Reverse {
		direction = -1
	}
	index := slices.IndexFunc(entries, func(e avatarGroupEntry) bool { return e.key == key })
	hoveredIndex := slices.IndexFunc(entries, func(e avatarGroupEntry) bool { return hovered != nil && e.key == hovered })
	var x, y float32
	if fanned {
		x = (float32(index) - float32(len(entries)-1)/2) * spread * 2 / 3 * direction
	}
	switch {
	case hoveredIndex < 0:
	case index == hoveredIndex:
		y = -2
	case index > hoveredIndex:
		x += spread / 2 * direction
	default:
		x -= spread / 2 * direction
	}
	return s.Of(s.X(x), s.Y(y))
}

// avatarGroupOverlap resolves AvatarGroupOptions.Overlap for avatars of
// diameter d: zero or a non-finite value uses a sixth of the diameter, and
// no avatar covers more than the whole one before it.
func avatarGroupOverlap(v, d float32) float32 {
	if v == 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return d / 6
	}
	return min(v, d)
}
