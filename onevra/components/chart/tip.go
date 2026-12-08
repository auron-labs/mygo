package chart

import (
	"slices"

	"github.com/auron-labs/mygo/plugins/glass"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// selection chooses one index of a plot with the pointer and the keyboard,
// and remembers which of them chose it last, for the tooltip.
type selection struct {
	index *ui.Signal[int]
	// order is the indices that can be chosen, in the order the arrow keys
	// go through them.
	order *ui.Memo[[]int]
	// hit returns the index at a point of the area, or -1.
	hit      func(x, y float32) int
	describe func(i int) string

	// arrows makes Up and Down go as Left and Right do.
	arrows bool

	x, y                   *ui.Signal[float32]
	over, pointer, focused *ui.Signal[bool]
}

func newSelection(index *ui.Signal[int], order func() []int, hit func(x, y float32) int, describe func(int) string) *selection {
	return &selection{
		index: index, order: ui.NewMemoFunc(order, slices.Equal), hit: hit, describe: describe,
		x: ui.NewSignal(float32(0)), y: ui.NewSignal(float32(0)),
		over: ui.NewSignal(false), pointer: ui.NewSignal(false), focused: ui.NewSignal(false),
	}
}

// attach lets area take the focus and choose with the pointer and the
// keys: Left, Right, Home and End move the choice, Escape clears it.
func (sel *selection) attach(area ui.Element) {
	c := ui.Current()
	area.Focusable().OnFocus(sel.focused.Set)
	area.OnKey(func(k ui.KeyEvent) bool {
		order := sel.order.Peek()
		if k.Mods != 0 || len(order) == 0 {
			return false
		}
		pos := slices.Index(order, sel.index.Peek())
		key := k.Key
		if sel.arrows {
			switch key {
			case ui.KeyDown:
				key = ui.KeyRight
			case ui.KeyUp:
				key = ui.KeyLeft
			}
		}
		var i int
		switch key {
		case ui.KeyRight:
			i = order[min(pos+1, len(order)-1)]
		case ui.KeyLeft:
			if pos < 0 {
				pos = len(order)
			}
			i = order[max(0, pos-1)]
		case ui.KeyHome:
			i = order[0]
		case ui.KeyEnd:
			i = order[len(order)-1]
		case ui.KeyEscape:
			if pos < 0 {
				return false
			}
			i = -1
		default:
			return false
		}
		sel.pointer.Set(false)
		sel.index.Set(i)
		if i >= 0 {
			c.Announce(sel.describe(i))
		}
		return true
	})
	area.OnPointerMove(func(x, y float32) {
		sel.pointer.Set(true)
		sel.over.Set(true)
		sel.x.Set(x)
		sel.y.Set(y)
		sel.index.Set(sel.hit(x, y))
	})
	area.OnHover(func(in bool) {
		sel.over.Set(in)
		if !in && sel.pointer.Peek() {
			sel.index.Set(-1)
		}
	})
	area.Value(func() string {
		if i := sel.index.Get(); i >= 0 {
			return sel.describe(i)
		}
		return ""
	})
}

// rehit chooses again under a pointer that rests over a picture that changed.
func (sel *selection) rehit() {
	if sel.over.Peek() && sel.pointer.Peek() {
		sel.index.Set(sel.hit(sel.x.Peek(), sel.y.Peek()))
	}
}

// tip shows detail in a tooltip beside the pointer while the pointer chose
// the selection over area, or beside the box mark places in area while the
// keyboard chose it and area has the focus. Call it among area's children.
func tip(area ui.Element, opts Options, sel *selection, detail func() Selection, mark func() ui.Rect) {
	visible := ui.NewMemo(func() bool {
		switch {
		case sel.index.Get() < 0:
			return false
		case sel.pointer.Get():
			return sel.over.Get()
		}
		return sel.focused.Get()
	})
	at := func() ui.Rect {
		switch {
		case sel.index.Get() < 0:
			return ui.Rect{}
		case sel.pointer.Get():
			return ui.Rect{X: sel.x.Get(), Y: sel.y.Get()}
		}
		return mark()
	}
	anchor := ui.Box().Style(s.Position(s.Absolute),
		s.Left(func() float32 { return at().X }), s.Top(func() float32 { return at().Y }),
		s.Width(func() float32 { return at().W }), s.Height(func() float32 { return at().H })).PassThrough(true)
	offset := ui.Untrack(func() float32 { return ui.Current().Theme().Space(3) })
	ui.Show(visible, func() {
		ui.AttachTo(anchor, ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: offset}, func(panel ui.Element) {
			panel.Style(s.Direction(s.Vertical), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
				themed(func(t *ui.Theme) s.Attr {
					return s.Of(s.MinWidth(t.Space(30)), s.MaxWidth(t.Space(80)), s.Padding(t.Space(2), t.Space(2.5)), s.Gap(t.Space(1)),
						s.Radius(t.Radius), s.FontSize(t.FontSize-1),
						s.Shadow(s.BoxShadow{Y: t.Space(1), Blur: t.Space(4), Color: s.RGBA(0, 0, 0, .14)}))
				}),
			).PassThrough(true).Role(ui.RoleTooltip).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)})
			ui.Dynamic(func() {
				selection := detail()
				if opts.Detail != nil {
					opts.Detail(selection)
					return
				}
				ui.Text(selection.Label).Style(s.FontWeight(s.Bold))
				for _, v := range selection.Values {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(space(1.5))).Children(func() {
						swatch(v.Color)
						ui.Text(v.Label).Style(s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.Shrink(1), s.NoWrap(true), s.Ellipsis("…"))
						ui.Box().Style(s.Grow(1))
						ui.Text(format(opts, v.Value)).Style(s.FontWeight(s.Bold), s.NoWrap(true))
					})
				}
			})
		})
	})
}
