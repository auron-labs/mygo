package chat

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/plugins/glass"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// FloatingConversationState retains composer measurements. Keep one alongside
// each ConversationState and share it with the floating GlassComposer. Its
// zero value is ready: the signals are made when it is first used.
type FloatingConversationState struct {
	height       *ui.Signal[float32]
	cardHeight   *ui.Signal[float32]
	footerHeight *ui.Signal[float32]
}

func (l *FloatingConversationState) init() {
	if l.height == nil {
		// The composer sets footerHeight as it is built, and the others
		// follow what is laid out: none is written by a handler.
		l.height = ui.NewSignal(float32(0)).OwnedWrite()
		l.cardHeight = ui.NewSignal(float32(0)).OwnedWrite()
		l.footerHeight = ui.NewSignal(float32(0)).OwnedWrite()
	}
}

// The composer card's height with one line of draft and no attachments,
// until a GlassComposer measures it, and how far ScrollEdge's progressive
// blur fades out beyond its extent.
const (
	restingCardHeight = 96
	edgeBlurFade      = 24
)

// FloatingConversation lets the transcript scroll behind the composer, but
// reserves enough trailing content space to leave the latest turn unobscured.
// The transcript blurs progressively from the bottom edge up to the middle of
// the composer card at rest, without following the card as it grows. Give the
// parent a bounded height and supply a localized jumpLabel; composer typically
// builds a GlassComposer. Applications own both states and all content;
// builders run synchronously.
func FloatingConversation(layout *FloatingConversationState, state *ConversationState, jumpLabel string, content, composer View) ui.Element {
	return FloatingConversationWith(layout, state, FloatingConversationOptions{JumpLabel: jumpLabel, Content: content, Composer: composer})
}

// FloatingConversationOptions supplies FloatingConversation's views. The
// conversation does not manage a window title bar or floating header: hosts
// that overlay one position it themselves and set TopInset to clear it.
type FloatingConversationOptions struct {
	JumpLabel         string
	Content, Composer View
	// TopInset reserves space above the transcript and its scroll bar, such
	// as for a title bar the conversation scrolls under; the content, and so
	// the first turn, starts below it. Negative values are treated as zero.
	TopInset float32
}

// FloatingConversationWith is FloatingConversation with its views as options.
func FloatingConversationWith(layout *FloatingConversationState, state *ConversationState, options FloatingConversationOptions) ui.Element {
	layout.init()
	state.init()
	jumpLabel, content, composer := options.JumpLabel, options.Content, options.Composer
	inset := max(0, options.TopInset)
	// The composer's height, or what it takes before it is measured.
	height := func() float32 {
		if h := layout.height.Get(); h > 0 {
			return h
		}
		return 140
	}
	return ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Overflow(style.Clip)).Children(func() {
		// Leave a small gap above the floating composer without shortening
		// the transcript viewport that scrolls behind it.
		viewport := components.ScrollView(components.ScrollViewOptions{}).Key("transcript").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).TrackScroll(state.Scroll)
		ui.Watch(height, func(h, _ float32) { viewport.ScrollbarInsets(style.Pad(inset, 0, h+8, 0)) })
		viewport.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Align(style.Center), style.Padding(22+inset, 20, 0, 20)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0), style.Gap(48)).Children(func() {
					inConversation(state, content)
				})
				ui.Box().Key("composer-clearance").Style(style.Height(func() float32 { return height() + 22 }), style.NoShrink(true))
			})
		})
		stickToEnd(state.Scroll, state.follow)
		// Messages blur behind the footer and the card's lower half, across
		// the whole width so no unblurred strip shows at the right edge.
		ui.Dynamic(func() {
			card := layout.cardHeight.Get()
			if card <= 0 {
				card = restingCardHeight
			}
			edge := 8 + layout.footerHeight.Get() + card/2 - edgeBlurFade
			// Bare blur: the default background tint would wash out the transcript.
			components.ScrollEdge(components.ScrollEdgeOptions{Style: components.ScrollEdgeBlur, Bottom: true, Extent: edge, Uncolored: true}).Key("bottom-edge")
		})
		ui.Show(func() bool { return !state.follow.Get() }, func() { jumpButton(jumpLabel, height, state.JumpToLatest) })
		row := ui.Row().Key("floating-composer").Style(style.Position(style.Absolute), style.Attach(style.AnchorBottom, style.AnchorBottom), style.Width(style.Fill), style.Justify(style.Center), style.Padding(0, 20, 8, 20))
		measured := row.Size()
		ui.Watch(measured.Get, func(size ui.Size, _ ui.Size) { layout.height.Set(size.Height) })
		row.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0)).Children(func() {
				if composer != nil {
					composer()
				}
			})
		})
	})
}

// jumpButton floats above the composer to bring the transcript's end back
// into view.
func jumpButton(label string, composerHeight func() float32, jump func()) {
	b := components.Button("", components.ButtonGhost).Label(label).OnClick(jump)
	b.Style(style.Position(style.Absolute), style.Attach(style.AnchorBottom, style.AnchorBottom), style.MarginBottom(func() float32 { return composerHeight() + 12 }),
		style.Padding(0), style.BorderWidth(0), style.TextColor(style.Palette.Text),
		themed(func(t *ui.Theme) style.Attr {
			hit := max(float32(32), components.TouchMin())
			// A soft lift separates the floating control from the transcript it
			// covers without reading as a hard edge.
			shadow := style.RGBA(0, 0, 0, 0.08)
			if t.Dark {
				shadow = style.RGBA(0, 0, 0, 0.22)
			}
			return style.Of(style.Width(hit), style.Height(hit), style.Radius(hit/2), style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: shadow}))
		}))
	tint := func(alpha float32) glass.Glass {
		return glass.Glass{Style: glass.Regular, Tint: style.Palette.Background.Alpha(alpha), Interactive: true}
	}
	b.Material(tint(.75))
	b.OnHover(func(in bool) {
		if in {
			b.Material(tint(.85))
		} else {
			b.Material(tint(.75))
		}
	})
	b.Children(func() { glyphOf(lucide.ArrowDown, 16, nil) })
	components.Tooltip(b, label)
}

// GlassPanel is a compact card with GlassComposer's surface, for floating
// status the host overlays on a conversation, such as command output or
// errors above the composer. Its height follows content, and its tighter
// radius suits a panel docked near the window edge.
func GlassPanel(content View) ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 12), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).
		Material(glass.Glass{Style: glass.Regular, Tint: style.Palette.Surface.Alpha(.6)}).Children(func() {
		if content != nil {
			content()
		}
	})
}

// GlassComposer keeps Onevra's editor and actions, replacing only its surface.
// The footer stays outside the glass so the card remains visually lightweight.
// layout may be nil outside a floating conversation; with it, the
// conversation's blur reaches the middle of the card at rest.
func GlassComposer(layout *FloatingConversationState, draft *ui.Signal[string], options ComposerOptions) ComposerResult {
	result := Composer(draft, options)
	ui.Watch(result.Dragging.Get, func(over, _ bool) {
		tint := style.Palette.Surface.Alpha(.6)
		if over {
			theme := ui.Current().Theme()
			tint = theme.Surface.Mix(theme.Text, .09).Alpha(.6)
		}
		result.Card.Material(glass.Glass{Style: glass.Regular, Tint: tint})
	})
	if layout != nil {
		layout.init()
		footer := float32(0)
		if options.Footer != nil {
			footer = 28
		}
		layout.footerHeight.Set(footer)
		// Only a single empty line with no attachments shows the card at rest.
		if options.Attachments == nil {
			size := result.Card.Size()
			ui.Watch(func() float32 {
				if draft.Get() == "" {
					return size.Get().Height
				}
				return 0
			}, func(h, _ float32) {
				if h > 0 {
					layout.cardHeight.Set(h)
				}
			})
		}
	}
	return result
}
