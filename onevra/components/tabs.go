package components

import (
	"time"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

const tabsIndicatorDuration = 180 * time.Millisecond

// TabsVariant selects the look of a tab list.
type TabsVariant int

const (
	// TabsUnderline marks the chosen tab with a shared accent underline that
	// animates to it. This is the default.
	TabsUnderline TabsVariant = iota
	// TabsSegmented draws the tabs as the segments of a rounded track, with
	// the chosen one raised on a lighter thumb, as macOS draws a segmented
	// control. TabsOptions.Flat drops the thumb's shadow, and Height and
	// Inset size the track compactly.
	TabsSegmented
	// TabsHighlight sets the chosen tab on a softly filled, rounded block that
	// slides behind the labels, without a track.
	TabsHighlight
)

// Tabs creates a row of tabs showing labels, of which selected is the index
// of the one chosen. A click chooses a tab, as do the arrows, Home and End
// while one has the keyboard focus, which follows the choice. Reduced Motion
// skips transitions. List's OnChange reports a new choice by the user.
//
// TabsUnderline animates a shared accent underline to the chosen tab and
// keeps every label's weight, so selection never moves the labels.
// TabsSegmented raises the chosen tab on a lighter thumb over a capsule
// track and shows its label in a heavier weight, like a macOS segmented
// control. TabsWith can drop its shadow and set its height and inset.
// TabsHighlight slides a rounded block behind the chosen tab's label.
func Tabs(selected *ui.Signal[int], variant TabsVariant, labels ...string) *ui.TabsParts {
	return TabsWithLeading(selected, variant, nil, labels...)
}

// TabsWithLeading is Tabs with an application-built leading slot before each
// tab's label, for example an icon. The builder receives the tab's index and
// the theme-scaled icon size as a suggestion, and inherits the tab's text
// color; a nil builder leaves no leading space. Keep it non-interactive and
// free of I/O or background work.
func TabsWithLeading(selected *ui.Signal[int], variant TabsVariant, leading func(i int, size float32), labels ...string) *ui.TabsParts {
	return TabsWith(selected, TabsOptions{Variant: variant, Leading: leading}, labels...)
}

// TabsOptions configures TabsWith.
type TabsOptions struct {
	Variant TabsVariant
	// Leading, when set, builds the slot before each tab's label, as
	// TabsWithLeading describes.
	Leading func(i int, size float32)
	// Trailing, when set, builds the slot after each tab's label, for
	// example a count, receiving and inheriting what Leading does.
	Trailing func(i int, size float32)
	// Menu, when set, returns the builder of tab i's context menu, or nil for
	// a tab without one. The menu opens where the tab is right-clicked,
	// without choosing it, and, while it has the focus, from the menu key or
	// Shift+F10.
	Menu func(i int) func(m *ui.Menu)
	// Fill stretches the tab list across its row and gives every tab an equal
	// share of the width, centering its label and ellipsizing one that does
	// not fit. The chosen tab's thumb or underline follows the stretched tabs.
	Fill bool
	// Radius, when above 0, gives the segmented track this corner radius in
	// DIPs, and its thumb and tabs the same less the track's inset (Inset, or
	// 2 by default), in place of the theme's capsule. Other variants ignore it.
	Radius float32
	// Flat drops the shadow under the segmented variant's chosen thumb,
	// keeping its fill. Other variants ignore it.
	Flat bool
	// Height, when above 0, fixes the segmented track's visible height in
	// DIPs instead of sizing it to the tabs and the coarse pointer's minimum
	// touch target. The tabs take no vertical padding, and where the track is
	// shorter than TouchMin, the tabs take the difference as vertical hit
	// slop, keeping the touch target without growing the track. Other
	// variants ignore it.
	Height float32
	// Inset, when above 0, is the gap in DIPs between the segmented track and
	// its thumb, which also shrinks the tabs' corners by the same amount. Zero
	// or less keeps the default of 2 DIPs. Other variants ignore it.
	Inset float32
}

// tabsInset is the default padding between a segmented track and its thumb.
const tabsInset = 2

// tabLook is what sets a variant's tabs apart: the tab's padding and the
// corners of its face and focus ring.
type tabLook struct {
	padding s.Attr
	radius  func(t *ui.Theme) float32
	// tab is the corner radius of a tab's face, which is radius unless a
	// segmented track is inset around it.
	tab func(t *ui.Theme) float32
}

// TabsWith is Tabs configured by options.
func TabsWith(selected *ui.Signal[int], options TabsOptions, labels ...string) *ui.TabsParts {
	tabs := ui.TabsBase(selected)
	list := tabs.List
	inset := options.Inset
	if inset <= 0 {
		inset = tabsInset
	}
	look := tabLook{padding: s.Padding(8, 12), radius: func(t *ui.Theme) float32 { return t.Radius }}
	look.tab = look.radius
	switch options.Variant {
	case TabsSegmented:
		// FitRadii clamps any radius above half the height, so this makes the
		// track a capsule whatever its height and the theme's spacing.
		padding := s.Padding(6, 12)
		if options.Height > 0 {
			padding = s.Padding(0, 12)
		}
		look = tabLook{padding: padding, radius: func(t *ui.Theme) float32 { return t.Space(20) }}
		// The track is recessed from the page and the thumb raised from it, with
		// a cast shadow unless Flat: the same raised face a toolbar button uses.
		look.tab = look.radius
		if options.Radius > 0 {
			look.radius = func(*ui.Theme) float32 { return options.Radius }
			look.tab = func(*ui.Theme) float32 { return max(0, options.Radius-inset) }
		}
		list.Style(s.Padding(inset), s.Gap(2), s.AlignSelf(s.Start), themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(look.radius(t)), s.Background(toolbarTrack(t)))
		}))
	case TabsHighlight:
		look.padding = s.Padding(6, 12)
		list.Style(s.Gap(2), s.AlignSelf(s.Start))
	default:
		list.Style(s.Gap(4))
	}
	if options.Fill {
		list.Style(s.AlignSelf(s.Stretch), s.Columns(s.Repeat(max(len(labels), 1), s.Fr(1))))
	}
	var items []ui.Element
	list.Children(func() {
		for i, label := range labels {
			tab := tabs.Tab().Style(s.NoShrink(true), look.padding, s.TextColor(s.Palette.Text.Alpha(0.6)), s.Checked(s.TextColor(s.Palette.Text)),
				themed(func(t *ui.Theme) s.Attr { return s.Radius(look.tab(t)) }))
			if options.Fill {
				tab.Style(s.NoShrink(false), s.MinWidth(0), s.Justify(s.Center))
			}
			tab.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Cursor(s.CursorDefault))
			if options.Variant == TabsSegmented {
				// The chosen label is heavier, like a macOS segmented control.
				tab.Style(s.Checked(s.FontWeight(s.Semibold)))
				if options.Height > 0 {
					// A set height stays put even on a coarse pointer; hit slop
					// makes up the touch target around the tabs instead.
					visibleH := max(0, options.Height-2*inset)
					tab.Style(s.MinHeight(visibleH), themed(func(*ui.Theme) s.Attr {
						if touch := TouchMin(); touch > visibleH {
							return s.HitSlopY((touch - visibleH) / 2)
						}
						return s.Of()
					}))
				} else {
					// A coarse pointer takes the touch minimum for the whole track.
					tab.Style(themed(func(*ui.Theme) s.Attr {
						return s.MinHeight(max(0, TouchMin()-2*inset))
					}))
				}
			}
			items = append(items, dimmed(tab))
			tabContent(tab, i, label, options)
		}
	})
	if len(items) == 0 {
		return tabs
	}
	active := func() ui.Element { return items[min(max(selected.Peek(), 0), len(items)-1)] }
	ui.Effect(func() {
		selected.Get()
		list.Repaint()
	})
	var slide slider
	switch options.Variant {
	case TabsSegmented:
		// The thumb belongs behind the labels, so draw it with the track
		// rather than over the tabs.
		list.Draw(func(p *ui.Painter, r ui.Rect) {
			thumb, _, _, shadow := toolbarFace(p.Theme())
			box := slide.behind(p, active(), r)
			radius := box.H / 2
			if options.Radius > 0 {
				radius = min(max(0, options.Radius-inset), radius)
			}
			if !options.Flat {
				p.Shadow(box, radius, 0, 1, 2, 0, shadow)
			}
			p.Fill(box, thumb, radius)
		})
	case TabsHighlight:
		list.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(slide.behind(p, active(), r), s.Palette.Text.Alpha(0.08), p.Theme().Radius)
		})
	default:
		list.DrawOver(func(p *ui.Painter, r ui.Rect) {
			// Read current layout during painting, and animate list-relative
			// geometry so moving the entire control does not move its underline.
			bounds := active().LayoutBounds()
			in, h := p.Theme().Space(1.5), p.Theme().Space(0.5)
			at := slide.at(p, [2]float32{bounds.X - r.X + in, max(0, bounds.W-2*in)})
			p.Fill(ui.Rect{X: r.X + at[0], Y: bounds.Y + bounds.H - h, W: at[1], H: h}, s.Palette.Accent, h/2)
		})
	}
	return tabs
}

// tabContent builds tab i's leading and trailing slots, when given, around
// its label, and gives the tab its context menu.
func tabContent(tab ui.Element, i int, label string, options TabsOptions) {
	if options.Menu != nil {
		if menu := options.Menu(i); menu != nil {
			tab.ContextMenu(menu)
		}
	}
	size := ui.Untrack(func() float32 { return ui.Current().Theme().Space(3.5) })
	tab.Style(s.Gap(6)).Children(func() {
		if options.Leading != nil {
			options.Leading(i, size)
		}
		Text(label).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
		if options.Trailing != nil {
			options.Trailing(i, size)
		}
	})
}

// slider eases a position and a width from where they show to where they go,
// painted by a Draw function that asks for the frames it moves in.
type slider struct {
	from, to, shown [2]float32
	start           time.Time
	started, turned bool
}

// at returns the position and width in the frame p paints, going to to. The
// first frame shows to at once, and Reduced Motion skips the slide.
func (k *slider) at(p *ui.Painter, to [2]float32) [2]float32 {
	switch {
	case !k.started:
		k.from, k.to, k.shown, k.started = to, to, to, true
	case to != k.to:
		k.from, k.to, k.turned = k.shown, to, true
	}
	if k.turned {
		// It starts moving in the first frame painted after it was set.
		k.turned, k.start = false, p.Now()
	}
	elapsed := p.Now().Sub(k.start)
	if k.from == k.to || elapsed >= tabsIndicatorDuration || p.ReduceMotion() {
		k.from, k.shown = k.to, k.to
		return k.to
	}
	f := float32(elapsed) / float32(tabsIndicatorDuration)
	f = 1 - (1-f)*(1-f)*(1-f)
	p.AnimationFrame()
	for i := range k.shown {
		k.shown[i] = k.from[i] + (k.to[i]-k.from[i])*f
	}
	return k.shown
}

// behind returns the rectangle of a block that slides to the chosen tab
// inside list's rectangle r. It animates list-relative geometry, so moving the
// entire control does not move the block.
func (k *slider) behind(p *ui.Painter, active ui.Element, r ui.Rect) ui.Rect {
	bounds := active.LayoutBounds()
	at := k.at(p, [2]float32{bounds.X - r.X, bounds.W})
	return ui.Rect{X: r.X + at[0], Y: bounds.Y, W: at[1], H: bounds.H}
}
