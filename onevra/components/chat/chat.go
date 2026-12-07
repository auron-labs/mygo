// Package chat composes native conversation views from Onevra controls and
// MyGo primitives. Applications own messages, stable IDs, localized labels,
// parsed documents and asynchronous work. Builders run on the UI thread and
// must not start work. Retain state per conversation and turn, not per frame.
// Sidebar assembles these views into an assistant panel and names its own
// controls from Onevra's catalog.
package chat

import (
	"math"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/transfer"
	"github.com/auron-labs/mygo/ui"
)

// Status describes a turn or activity's application-reported lifecycle. A
// tool finishing does not finish its turn. Only Completed permits folding.
type Status uint8

const (
	Running Status = iota
	Waiting
	Completed
	Failed
	Cancelled
)

// View builds arbitrary content, including retained Markdown documents,
// attachments, confirmation controls or bounded tool-output previews.
type View func()

// Activity is one execution step inside an activity group, such as reading
// a file, running a command or thinking. ID is stable within its turn; update
// a tool's existing activity by its call ID, even if results arrive out of
// order. Action is a short verb ("Read") and Detail its target.
type Activity struct {
	ID, Action, Detail string
	Icon               func() *ui.SVG
	Status             Status
	// Content is the expanded detail. Nil keeps the activity a single row.
	Content View
	// Mono presents Content as monospace output rather than prose.
	Mono bool
	// State retains expansion and must be non-nil when Content is set.
	State *ActivityState
	// MaxHeight bounds the expanded detail in DIPs; zero uses 400.
	MaxHeight float32
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// ActivityState belongs to one stable activity ID.
type ActivityState struct {
	Expanded bool
	Scroll   ui.ScrollState
}

// GroupState retains an activity group's explicit expansion. Its zero value
// opens the group while it is live and closes it afterwards.
type GroupState struct{ choice uint8 }

func (g *GroupState) expanded(live bool) bool {
	if g == nil || g.choice == 0 {
		return live
	}
	return g.choice == 1
}

// SetExpanded records an explicit choice that survives the group settling.
func (g *GroupState) SetExpanded(open bool) { g.set(open) }

func (g *GroupState) set(open bool) {
	if g != nil {
		g.choice = 2
		if open {
			g.choice = 1
		}
	}
}

// Step is either intermediate prose (Message) or a group of activities with
// an application-summarized Title such as "Ran 2 commands".
type Step struct {
	ID         string
	Message    View
	Title      string
	Activities []Activity
	Group      *GroupState
}

// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// TurnState retains only presentation state. Do not share it between turns or
// copy it after first use. Its zero value follows the automatic fold policy.
type TurnState struct {
	choice uint8
	body   ui.Handle
	folded bool
}

// SetExpanded records an explicit preference that survives stream updates.
func (s *TurnState) SetExpanded(open bool) {
	s.choice = 2
	if open {
		s.choice = 1
	}
}

// ResetExpansion restores automatic folding, for example for a new attempt.
func (s *TurnState) ResetExpansion() { s.choice, s.folded = 0, false }

// Expanded resolves presentation without modifying application data. Completed
// turns fold only when a final response exists. HoldOpen temporarily protects
// reading/selection; explicit user choices always take precedence.
func (s *TurnState) Expanded(status Status, hasFinal, holdOpen bool) bool {
	if s.choice != 0 {
		return s.choice == 1
	}
	if status != Completed || !hasFinal {
		s.folded = false
		return true
	}
	if !holdOpen {
		s.folded = true
	}
	return !s.folded
}

// TurnOptions describes one request and its response. Supply a stable,
// nonempty ID. Summary labels the completed turn's fold row ("Worked for 2m")
// and Working the live indicator ("Working for 12s"). Final is explicit: the
// last step is never inferred to be the answer.
type TurnOptions struct {
	ID               string
	Status           Status
	Summary, Working string
	Prompt, Final    View
	Steps            []Step
	// Footer holds results or errors and Actions response actions such as
	// copy. Neither folds with the steps.
	Footer, Actions View
	// HoldOpen delays automatic folding while the user reads older content.
	// ConversationState.AtLatest is useful for this policy. Focus inside the
	// steps also protects them automatically, including selectable text.
	HoldOpen bool
}

// Turn displays the prompt, its steps and the final response. A completed
// turn folds its steps behind a centered summary row, building nothing hidden.
func Turn(state *TurnState, options TurnOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Key(options.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Gap(t.Space(4))).Children(func() {
		if options.Prompt != nil {
			Message(true, func() { Bubble(options.Prompt) })
		}
		scope := *conversationSlot()
		open := state.Expanded(options.Status, options.Final != nil, options.HoldOpen || scope.reading || state.body.FocusWithin())
		foldable := options.Status == Completed && options.Final != nil && len(options.Steps) > 0
		if foldable {
			if foldRow(options.Summary, open) {
				state.SetExpanded(!open)
				open = !open
				pauseConversation()
			}
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if open && len(options.Steps) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
			ui.Column().Key("steps").Bind(&state.body).Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(4))).Children(func() {
				for i, step := range options.Steps {
					live := options.Status == Running && i == len(options.Steps)-1
					ui.Column().Key(step.ID).Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
						if step.Message != nil {
							step.Message()
						}
						if len(step.Activities) > 0 {
							activityGroup(step, live)
						}
					})
				}
			})
		}
		if options.Status == Running {
			workingRow(options.Working)
		}
		if options.Final != nil {
			ui.Column().Key("final").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() { Message(false, options.Final) })
		}
		if options.Footer != nil {
			ui.Column().Key("footer").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() { options.Footer() })
		}
		if options.Actions != nil {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key("actions").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(1))).Children(func() { options.Actions() })
		}
	})
}

// foldRow is the divider-centered summary of a completed turn.
func foldRow(label string, open bool) bool {
	c := ui.Current()
	t := c.Theme()
	var clicked bool
	ui.Row().Key("fold").Style(style.Width(style.Fill), style.Height(24), style.Align(style.Center), style.Gap(10)).Children(func() {
		divider()
		// TODO(mygo 1.0): .TextColor(tertiary(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.ButtonBase().Label(label).Expanded(open).Style(style.Height(24), style.Padding(0, 2), style.Align(style.Center), style.Gap(5), style.Background(style.Transparent), style.TextColor(tertiary(t)), style.Radius(t.Radius))
		b.Children(func() {
			components.Text(label).FontSize(13.5).FontWeight(500).TextColor(tertiary(t))
			icon := lucide.ChevronRight
			if open {
				icon = lucide.ChevronDown
			}
			components.Icon(icon).Size(11.5, 11.5).TextColor(tertiary(t))
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		clicked = b.Clicked()
		divider()
	})
	return clicked
}

// workingRow shows pulsing dots and the live elapsed label.
func workingRow(label string) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Key("working").Style(style.Height(22), style.Align(style.Center), style.Gap(8)).Children(func() {
		waveDots(tertiary(t))
		if label != "" {
			components.Text(label).FontSize(13.5).FontWeight(500).TextColor(tertiary(t))
		}
	})
}

func waveDots(color style.Color) {
	c := ui.Current()
	reduced := c.Preferences().ReduceMotion
	ui.Box().Style(style.Width(18), style.Height(6), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		phase := 0.0
		if !reduced {
			p.RepaintAfter(50 * time.Millisecond)
			phase = float64(p.Now().UnixMilli()%1200) / 1200
		}
		for i := range 3 {
			alpha := float32(.35)
			if !reduced {
				wave := math.Sin((phase - float64(i)*.15) * 2 * math.Pi)
				alpha = float32(.35 + .65*math.Max(0, wave))
			}
			x := r.X + float32(i)*6
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-4)/2, W: 4, H: 4}, color.Alpha(alpha), 2)
		}
	})
}

// activityGroup is a disclosure header with a guide-lined list of rows.
func activityGroup(step Step, live bool) {
	c := ui.Current()
	t := c.Theme()
	open := step.Group.expanded(live)
	ui.Column().Key("activities").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
		// TODO(mygo 1.0): .TextColor(secondary(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.ButtonBase().Label(step.Title).Expanded(open).Style(style.Width(style.Fill), style.MinWidth(0), style.Height(max(float32(26), components.TouchMin())), style.Justify(style.Start), style.Align(style.Center), style.Gap(6), style.Background(style.Transparent), style.TextColor(secondary(t)))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		hover := b.Hovered() || b.Focused()
		b.Children(func() {
			color := secondary(t)
			if hover {
				color = style.Palette.Text
			}
			components.Text(step.Title).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12.5).FontWeight(500).TextColor(color)
			icon := lucide.ChevronRight
			if open {
				icon = lucide.ChevronDown
			}
			components.Icon(icon).Size(10, 10).Shrink(0).TextColor(tertiary(t))
		})
		// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			step.Group.set(!open)
			open = !open
			pauseConversation()
		})
		if !open {
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Margin(0, 0, 0, 6), style.Padding(0, 0, 2, 12), style.BorderColor(style.Palette.Border), style.Gap(8), style.BorderWidth(0, 0, 0, 1)).Children(func() {
			for _, a := range step.Activities {
				ActivityRow(a)
			}
		})
	})
}

// ActivityRow renders one activity as a compact card that can expand to its
// bounded detail. Content costs and truncation are application-owned.
func ActivityRow(a Activity) ui.Element {
	c := ui.Current()
	t := c.Theme()
	surface := t.Background.Mix(t.Text, .035)
	detail := a.Content != nil && a.State != nil
	open := detail && a.State.Expanded
	// TODO(mygo 1.0): .Border(strongBorder(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderWidth(func() … {…}), s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Key(a.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.Radius(9), style.BorderWidth(1), style.BorderColor(strongBorder(t)), style.Background(surface), style.Overflow(style.Clip)).Children(func() {
		header := func(e ui.Element) {
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .FillWidth is an attribute now: put s.Width(s.Fill) in the element's Style, given a signal or a function of the state
			e.FillWidth().MinWidth(0).Height(28).Padding(0, 8).AlignItems(style.Center).Gap(8)
			e.Children(func() {
				icon := a.Icon
				if icon == nil {
					icon = lucide.Wrench
				}
				components.Icon(icon).Size(12, 12).Shrink(0).TextColor(tertiary(t))
				components.Text(a.Action).Shrink(0).FontSize(12.5).FontWeight(600).TextColor(secondary(t))
				if a.Detail != "" {
					components.Text(a.Detail).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").FontSize(12.5).TextColor(secondary(t))
				} else {
					ui.Box().Style(style.Grow(1))
				}
				switch {
				case a.Status == Failed:
					components.Icon(lucide.X).Size(10, 10).Shrink(0).TextColor(style.Palette.Danger)
				case a.Status == Running && !detail:
					pulseDot(style.Palette.Accent)
				}
				if detail {
					icon := lucide.ChevronRight
					if open {
						icon = lucide.ChevronDown
					}
					components.Icon(icon).Size(10, 10).Shrink(0).TextColor(tertiary(t))
				}
			})
		}
		if detail {
			b := ui.ButtonBase().Label(a.Action+" "+a.Detail).Expanded(open).Style(style.Justify(style.Start), style.Background(style.Transparent), style.TextColor(style.Palette.Text))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if b.Hovered() || b.Focused() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				b.Background(style.Palette.Text.Alpha(.03))
			}
			header(b)
			// TODO(mygo 1.0): this handler changes a.State.Expanded, open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				a.State.Expanded = !a.State.Expanded
				open = a.State.Expanded
				pauseConversation()
			})
		} else {
			header(ui.Row())
		}
		if !open {
			return
		}
		height := a.MaxHeight
		if height <= 0 {
			height = 400
		}
		if a.Status == Running && a.State.Scroll.Y >= a.State.Scroll.MaxY-2 {
			a.State.Scroll.Y = math.MaxFloat32
		}
		components.ScrollView(components.ScrollViewOptions{}).FillWidth().MaxHeight(height).BorderWidth(1, 0, 0, 0).BorderColor(strongBorder(t)).
			TrackScroll(&a.State.Scroll).Children(func() {
			// TODO(mygo 1.0): .TextColor(secondary(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			body := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 12), style.Gap(8), style.TextColor(secondary(t)))
			if a.Mono {
				// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Font is an attribute now: put s.Font(…) in the element's Style, given a signal or a function of the state
				body.Font("monospace").FontSize(12)
			}
			body.Children(func() { a.Content() })
		})
	})
}

func pulseDot(color style.Color) {
	c := ui.Current()
	reduced := c.Preferences().ReduceMotion
	ui.Box().Style(style.Width(5), style.Height(5), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		alpha := float32(1)
		if !reduced {
			p.RepaintAfter(50 * time.Millisecond)
			alpha = float32(.45 + .55*(1+math.Sin(float64(p.Now().UnixMilli()%1000)/1000*2*math.Pi))/2)
		}
		p.Fill(r, color.Alpha(alpha), r.W/2)
	})
}

func divider() {
	ui.Box().Style(style.Grow(1), style.Height(1), style.Background(style.Palette.Border))
}

// Waku-derived tones layered on the frame theme.
func secondary(t *ui.Theme) style.Color    { return t.Text.Mix(t.TextMuted, .45) }
func tertiary(t *ui.Theme) style.Color     { return t.TextMuted }
func strongBorder(t *ui.Theme) style.Color { return t.Border.Mix(t.Text, .08) }
func overlay(t *ui.Theme) style.Color      { return t.Text.Alpha(.05) }
func overlayStrong(t *ui.Theme) style.Color {
	return t.Text.Alpha(.09)
}

func pauseConversation() {
	scope := *conversationSlot()
	if scope.state != nil {
		scope.state.Scroll.Y = scope.previousY
		scope.state.paused, scope.state.pauseY = true, scope.previousY
	}
}

// Message lays out a message independently of its surface. Outgoing messages
// align to the trailing edge; incoming content uses the available width.
func Message(outgoing bool, content View) ui.Element {
	e := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true))
	if outgoing {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.Align(…) in the element's Style, given a signal or a function of the state
		e.AlignItems(style.End)
	}
	return e.Children(func() {
		if content != nil {
			content()
		}
	})
}

// Bubble is the raised surface of an outgoing message.
func Bubble(content View) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(t.Background.Mix(t.Text, .06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(style.MinWidth(0), style.MaxWidth(540), style.Padding(9, 14, 8, 14), style.Gap(7), style.Radius(12), style.Background(t.Background.Mix(t.Text, .06))).Children(func() {
		if content != nil {
			content()
		}
	})
}

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// ConversationState retains MyGo's scroll state. Use one per transcript;
// replacing a transcript should also replace this state. This first version
// uses ordinary scrolling to preserve selection; it does not virtualize history
// or anchor prepended rows. Applications must bound retained history themselves.
type ConversationState struct {
	Scroll ui.ScrollState
	paused bool
	pauseY float32
}

type (
	conversationKey   struct{}
	conversationScope struct {
		state     *ConversationState
		previousY float32
		reading   bool
	}
)

func conversationSlot() *conversationScope {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	return ui.Local(c.Root(), conversationKey{}, func() conversationScope { return conversationScope{} })
}

// AtLatest reports whether the previously laid-out viewport is at the bottom.
func (s *ConversationState) AtLatest() bool { return s.Scroll.Y >= s.Scroll.MaxY-2 }

// JumpToLatest resumes bottom following on the next build.
func (s *ConversationState) JumpToLatest() {
	s.paused = false
	s.Scroll.Y = math.MaxFloat32
}

// ContentWidth is the reading width of transcripts and the composer.
const ContentWidth = 720

// Conversation owns a bounded scroll viewport and a jump button. Give its
// parent a bounded height. Supply a localized jumpLabel. Following uses MyGo's
// scroll state and yields when the user scrolls up. The button is overlaid so
// its appearance cannot change viewport height.
func Conversation(state *ConversationState, jumpLabel string, content View) ui.Element {
	return transcript(state, jumpLabel, 22, 20, 48, content)
}

// transcript is Conversation with its content padding and the gap between
// turns, which narrow hosts such as Sidebar tighten.
func transcript(state *ConversationState, jumpLabel string, padY, padX, gap float32, content View) ui.Element {
	c := ui.Current()
	if state.paused && state.Scroll.Y != state.pauseY && state.AtLatest() {
		state.paused = false
	}
	follow := state.AtLatest() && !state.paused
	previousY := state.Scroll.Y
	if follow {
		state.JumpToLatest()
	}
	return ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.MinWidth(0)).Children(func() {
		viewport := components.ScrollView(components.ScrollViewOptions{}).Key("viewport").FillWidth().Grow(1).MinHeight(0).TrackScroll(&state.Scroll)
		viewport.Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Align(style.Center), style.Padding(padY, padX)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0), style.Gap(gap)).Children(func() {
					slot := conversationSlot()
					saved := *slot
					*slot = conversationScope{state: state, previousY: previousY, reading: !follow}
					defer func() { *slot = saved }()
					if content != nil {
						content()
					}
				})
			})
		})
		// A disclosure can cancel this frame's follow without moving its header.
		viewport.TrackScroll(&state.Scroll)
		if !follow {
			b := components.Button("", components.ButtonSecondary).Label(jumpLabel).Absolute().Attach(style.AnchorBottom, style.AnchorBottom).
				Margin(c.Theme().Space(2)).Size(28, 28).Padding(0).Radius(14)
			b.Children(func() { components.Icon(lucide.ArrowDown).Size(14, 14) })
			components.Tooltip(b, jumpLabel)
			if b.Clicked() {
				state.JumpToLatest()
				// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
				c.Invalidate()
			}
		}
	})
}

// ComposerOptions supplies localized labels and optional application controls.
// Enter sends outside input-method composition and Shift+Enter inserts a
// newline. While Running, Stop is shown, and a nonempty draft also offers
// Send so the application can interrupt the run with the new message.
type ComposerOptions struct {
	Label, Placeholder, SendLabel, StopLabel string
	Running                                  bool
	// Accessory holds controls in the card's bottom row, such as model chips.
	Accessory View
	// Trailing holds compact controls immediately before Send or Stop, with
	// an 8-point gap. Unlike Accessory, this slot does not shrink.
	Trailing View
	// Attachments appears above the editor; Footer below the card.
	Attachments, Footer View
	// AcceptFiles makes the card a drop target for files from other apps.
	AcceptFiles bool
	// DropOptions additionally accepts native data such as images. The host
	// prepares the returned Drop; the composer never reads files or stores data.
	DropOptions transfer.DropOptions
	// OnPaste runs for keyboard and menu paste, including non-text clipboard
	// contents. Return true to consume it; false preserves normal text editing.
	// Hosts may read the clipboard here, but must prepare attachments off-thread.
	OnPaste func(text string) bool
	// SendDisabled prevents sending while the host prepares attachments or is
	// otherwise not ready. Editing and Stop remain available.
	SendDisabled bool
	// StopDisabled keeps Stop shown but inactive while the host's run cannot
	// be interrupted yet. Editing and Send remain available.
	StopDisabled bool
	// Keyboard, Capitalize and Autofill describe the editor to the on-screen
	// keyboards of phones and tablets, as TextBox's same-named options do.
	// ReturnKey names what the keyboard's return key says and defaults to
	// Send, as plain Enter sends; Autocorrect turns the keyboard's
	// corrections and suggestions on or off, nil leaving them to the
	// keyboard.
	Keyboard    ui.KeyboardKind
	ReturnKey   ui.ReturnKeyKind
	Capitalize  ui.CapitalizeKind
	Autofill    ui.AutofillKind
	Autocorrect *bool
}

// composerEditorOptions maps the composer's keyboard options onto its
// editor's.
func composerEditorOptions(options ComposerOptions) components.TextBoxOptions {
	editorOptions := components.TextBoxOptions{
		Multiline:   true,
		Keyboard:    options.Keyboard,
		ReturnKey:   options.ReturnKey,
		Capitalize:  options.Capitalize,
		Autofill:    options.Autofill,
		Autocorrect: options.Autocorrect,
	}
	if editorOptions.ReturnKey == ui.ReturnDefault {
		editorOptions.ReturnKey = ui.ReturnSend
	}
	return editorOptions
}

type composerEnterKey struct{}

// ComposerResult contains frame-local actions. The application clears the
// draft after accepting Send and owns request cancellation for Stop. Dropped
// lists file paths dropped on the card since the last frame; reading or
// attaching them remains application work. Drop contains host-selected native
// data, while Dragging reports either kind of accepted drag over the card.
type ComposerResult struct {
	Root, Input ui.Element
	// Card is the editor surface, excluding Footer. Hosts may style its
	// background or material without changing the frame theme.
	Card       ui.Element
	Send, Stop bool
	Dropped    []string
	Drop       *transfer.Drop
	Dragging   bool
}

// Composer builds a multiline editor card with send/stop and an accessory row.
// Keep draft outside the frame; a running request never discards the next draft.
func Composer(draft *string, options ComposerOptions) ComposerResult {
	c := ui.Current()
	var result ComposerResult
	t := c.Theme()
	empty := strings.TrimSpace(*draft) == ""
	canSend := !empty && !options.SendDisabled
	result.Root = ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true)).Children(func() {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 0), style.Radius(13), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface), style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: style.RGBA(0, 0, 0, .04)})).Children(func() {
			if options.Attachments != nil {
				ui.Row().Key("attachments").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6), style.Padding(0, 10, 6, 10)).Children(func() { options.Attachments() })
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			result.Input = components.TextBox(c.Key("input"), draft, composerEditorOptions(options)).FillWidth().Lines(1, 10).MinHeight(40).
				Label(options.Label).Placeholder(options.Placeholder).Border(0, style.Color{}).Background(style.Color{}).Padding(2, 14, 0, 14).FontSize(13.5)
			// MyGo's OnPaste wraps fn without a nil check, so attach only a real hook.
			if options.OnPaste != nil {
				result.Input.OnPaste(options.OnPaste)
			}
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Margin(8, 0, 0, 0), style.Padding(0, 10), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(4)).Children(func() {
					if options.Accessory != nil {
						options.Accessory()
					}
				})
				if options.Trailing != nil {
					ui.Row().Key("trailing").Style(style.NoShrink(true), style.Align(style.Center), style.Gap(8)).Children(func() { options.Trailing() })
				}
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if options.Running && empty {
					background, foreground := style.Palette.Danger.Alpha(.14), style.Palette.Danger
					if options.StopDisabled {
						background, foreground = overlayStrong(t), tertiary(t)
					}
					ui.Box().Disabled(options.StopDisabled).Children(func() {
						// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
						result.Stop = pillAction(options.StopLabel, background, foreground).Clicked()
					})
				}
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if !options.Running || !empty {
					background, foreground := style.Palette.Accent, style.Palette.AccentText
					if !canSend {
						background, foreground = overlayStrong(t), tertiary(t)
					}
					ui.Box().Disabled(!canSend).Children(func() {
						// TODO(mygo 1.0): this handler changes result.Send, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						pillAction(options.SendLabel, background, foreground).OnClick(func() {
							result.Send = true
						})
					})
				}
			})
		})
		result.Card = card
		// The multiline editor inserts a newline for Enter before shortcuts
		// see it, so take plain Enter as it arrives. Composition keeps its own
		// Enter; Shift+Enter still reaches the editor.
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		pending := ui.Local(result.Input, composerEnterKey{}, func() bool { return false })
		composing := result.Input.Composing()
		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		result.Input.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputKeyDown || ev.Key != ui.KeyEnter || ev.Mods != 0 || composing {
				return false
			}
			*pending = true
			return true
		})
		if *pending {
			*pending = false
			result.Send = result.Send || canSend && !composing
		}
		if options.AcceptFiles {
			// TODO(mygo 1.0): DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })
			result.Dropped = card.DroppedFiles()
			// TODO(mygo 1.0): FileDragOver() is gone: use .OnFileDragOver(func(over bool) { … })
			result.Dragging = card.FileDragOver()
		}
		if len(options.DropOptions.Formats) > 0 {
			// TODO(mygo 1.0): ui.DropData is gone: use .OnDataDrop(options, func(d transfer.Drop) { … })
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if drop, ok := ui.DropData(card, options.DropOptions); ok {
				result.Drop = &drop
			}
			// TODO(mygo 1.0): ui.DataDragOver is gone: use .OnDataDragOver(func(offer transfer.Offer, over bool) { … })
			_, over := ui.DataDragOver(card, options.DropOptions)
			result.Dragging = result.Dragging || over
		}
		if result.Dragging {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			card.BorderColor(style.Palette.Accent.Alpha(.7)).Background(t.Surface.Mix(t.Text, .09))
		} else if result.Input.Focused() {
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			card.BorderColor(strongBorder(t))
		}
		if options.Footer != nil {
			// The 28-DIP strip holds a fine pointer's compact controls; a
			// coarse one's TouchMin-sized controls raise it.
			h := max(float32(28), components.TouchMin()+4)
			ui.Row().Key("composer-footer").Style(style.Width(style.Fill), style.MinWidth(0), style.Height(h), style.Padding(4, 10, 0, 10), style.Align(style.Center), style.Gap(2)).
				Children(func() { options.Footer() })
		}
	})
	return result
}

func pillAction(label string, background, foreground style.Color) ui.Element {
	h := max(float32(26), components.TouchMin())
	b := ui.ButtonBase().Label(label).Style(style.Height(h), style.Padding(0, 12), style.NoShrink(true), style.Radius(h/2), style.Align(style.Center), style.Justify(style.Center), style.Background(background), style.TextColor(foreground))
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Pressed() {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		b.Style(ui.LiveOpacity(.8))
	} else if b.Hovered() {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		b.Style(ui.LiveOpacity(.9))
	}
	b.Children(func() { components.Text(label).SingleLine().FontSize(12.5).FontWeight(600).TextColor(foreground) })
	return b
}

// IconAction is a keyboard-operable, named icon button with a focus tooltip.
func IconAction(label string, icon func() *ui.SVG) ui.Element {
	c := ui.Current()
	t := c.Theme()
	hit := max(float32(26), components.TouchMin())
	// TODO(mygo 1.0): .TextColor(tertiary(t)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Label(label).Style(style.Width(hit), style.Height(hit), style.NoShrink(true), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Transparent), style.TextColor(tertiary(t)))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() || b.Focused() {
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(overlay(t)).TextColor(style.Palette.Text)
	}
	b.Children(func() { components.Icon(icon).Size(14, 14) })
	components.Tooltip(b, label)
	return b
}
