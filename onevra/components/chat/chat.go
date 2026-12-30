// Package chat composes native conversation views from Onevra controls and
// MyGo primitives. Applications own messages, stable IDs, localized labels,
// parsed documents and asynchronous work. Builders run on the UI thread and
// must not start work. Retain state per conversation and turn, not per frame.
// Sidebar assembles these views into an assistant panel and names its own
// controls from Onevra's catalog, as Attachment names its activity indicator.
//
// Builders make their elements once. What a builder is given (a Turn's
// options, a Quota's rows) is read as it runs: to show new options, make the
// element again with ui.Dynamic over the signals that hold them, keeping the
// state values (TurnState, GroupState, ActivityState and the others) across
// builds.
//
// Options that are functions giving a value are followed instead, as the
// signals they read change: TurnOptions.StepsFunc, ConversationOptions's
// JumpHidden, EffortPickerOptions's Selected, ComposerOptions's Running,
// HasAttachments, SendDisabled and StopDisabled, and the options function of
// Sidebar. So are the ui.Readers in options. A View, such as
// TurnOptions.Progress, runs once, but what it makes may bind signals of its
// own.
package chat

import (
	"math"
	"slices"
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
	// Running is work under way: a turn shows its Progress or Working row.
	Running Status = iota
	// Waiting is work held up, as by a question to the user: a turn shows
	// its Progress, but no Working row.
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
	// Quiet shows the activity as a plain line rather than a card, for narrow
	// hosts and long lists. While it runs, its Action shimmers.
	Quiet bool
	// Trailing follows Detail, for example with the lines an edit added.
	Trailing View
	// Version tells an activity of TurnOptions.StepsFunc from what it was
	// before: it is built again when its Version changes, and not otherwise,
	// whatever its step's Version does.
	Version uint64
}

// ActivityState belongs to one stable activity ID. Its zero value is closed;
// the signals are made when the activity is first built.
type ActivityState struct {
	open   *ui.Signal[bool]
	Scroll *ui.ScrollState
	scope  *ConversationState
}

// NewActivityState returns the state of an activity, open or closed.
func NewActivityState(open bool) *ActivityState {
	return &ActivityState{open: ui.NewSignal(open), Scroll: ui.NewScrollState()}
}

func (a *ActivityState) init() {
	if a.open == nil {
		a.open = ui.NewSignal(false)
	}
	if a.Scroll == nil {
		a.Scroll = ui.NewScrollState()
	}
}

// Expanded reports whether the activity's detail is open.
func (a *ActivityState) Expanded() bool {
	a.init()
	return a.open.Get()
}

// SetExpanded opens or closes the activity's detail.
func (a *ActivityState) SetExpanded(open bool) {
	a.init()
	a.open.Set(open)
}

// GroupState retains an activity group's explicit expansion. Its zero value
// opens the group while it is live and closes it afterwards.
type GroupState struct{ choice *ui.Signal[uint8] }

// NewGroupState returns the state of a group that is open or closed whether it
// is live or not.
func NewGroupState(open bool) *GroupState {
	choice := uint8(2)
	if open {
		choice = 1
	}
	return &GroupState{choice: ui.NewSignal(choice)}
}

func (g *GroupState) init() {
	if g != nil && g.choice == nil {
		g.choice = ui.NewSignal(uint8(0))
	}
}

func (g *GroupState) expanded(live bool) bool {
	if g == nil || g.choice == nil || g.choice.Get() == 0 {
		return live
	}
	return g.choice.Get() == 1
}

// SetExpanded records an explicit choice that survives the group settling.
func (g *GroupState) SetExpanded(open bool) { g.set(open) }

func (g *GroupState) set(open bool) {
	if g == nil {
		return
	}
	g.init()
	g.choice.Set(2)
	if open {
		g.choice.Set(1)
	}
}

// Step is intermediate prose (Message), a group of activities with an
// application-summarized Title such as "Ran 2 commands", or both, the message
// above the group.
type Step struct {
	ID         string
	Message    View
	Title      string
	Activities []Activity
	Group      *GroupState
	// Heading shows in place of Title in the group's disclosure button, for
	// example an icon beside a Shimmer while the group is the live one. Title
	// still names the button.
	Heading View
	// Version tells a step of TurnOptions.StepsFunc from what it was before.
	// It covers the step's own content: Message is built again when it
	// changes, and not otherwise; Title and Heading then too, and when the
	// step starts or stops being the last one of a Running turn. Activities
	// have a Version of their own.
	Version uint64
}

// TurnState retains only presentation state. Do not share it between turns or
// copy it after first use. Its zero value follows the automatic fold policy.
type TurnState struct {
	choice  uint8
	folded  bool
	version *ui.Signal[int]
	body    ui.Element
	scope   *ConversationState
}

func (s *TurnState) init() {
	if s.version == nil {
		s.version = ui.NewSignal(0)
	}
}

// changed tells what follows the turn's folding that it was set.
func (s *TurnState) changed() {
	s.init()
	s.version.Update(func(v int) int { return v + 1 })
}

// SetExpanded records an explicit preference that survives stream updates.
func (s *TurnState) SetExpanded(open bool) {
	s.choice = 2
	if open {
		s.choice = 1
	}
	s.changed()
}

// ResetExpansion restores automatic folding, for example for a new attempt.
func (s *TurnState) ResetExpansion() {
	s.choice, s.folded = 0, false
	s.changed()
}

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
// and Working the live indicator ("Working for 12s") of a Running one. Final
// is explicit: the last step is never inferred to be the answer.
type TurnOptions struct {
	ID               string
	Status           Status
	Summary, Working string
	Prompt, Final    View
	Steps            []Step
	// StepsFunc, in place of Steps, gives the steps of a turn that grows while
	// it shows. The turn follows the signals it reads and builds only the
	// steps and activities that are new or whose Version changed; the others
	// keep their elements, and with them the focus and selection in them.
	// Every step and activity needs an ID of its own. It is asked for a
	// folded turn too, which has a fold row only when there are steps.
	StepsFunc func() []Step
	// Folded shows in place of the steps while they are folded, for what must
	// stay in view, such as a warning.
	Folded View
	// Progress shows in place of the Working row, which is shown only while
	// the turn is Running; Progress shows while it is Waiting as well. Unlike
	// Working it may follow signals, so that a clock does not build the turn
	// again.
	Progress View
	// PromptActions are the prompt's own, such as when it was sent and copy,
	// under its bubble. Whatever RevealActions is, they show only while the
	// pointer is over the prompt or the focus is in them, or always under a
	// coarse pointer, and keep their room.
	PromptActions View
	// Footer holds results or errors and Actions response actions such as
	// copy. Neither folds with the steps.
	Footer, Actions View
	// RevealActions shows Actions as PromptActions always show: only while
	// the pointer is over the turn or the focus is in them, or always under a
	// coarse pointer. They keep their room. It governs Actions alone.
	RevealActions bool
	// HoldOpen delays automatic folding while the user reads older content.
	// ConversationState.AtLatest is useful for this policy. Focus inside the
	// steps also protects them automatically, including selectable text.
	HoldOpen bool
}

// Turn displays the prompt, its steps and the final response. A completed
// turn folds its steps behind a centered summary row, building nothing hidden.
func Turn(state *TurnState, options TurnOptions) ui.Element {
	state.init()
	scope := remember(&state.scope)
	foldable := options.Status == Completed && options.Final != nil
	// withSteps builds content while the turn has steps, given growing where
	// they come from StepsFunc.
	var growing *ui.Memo[stepList]
	withSteps := func(content func()) {
		if len(options.Steps) > 0 {
			content()
		}
	}
	if options.StepsFunc != nil {
		growing = followSteps(options.StepsFunc, options.Status == Running)
		withSteps = func(content func()) {
			ui.Show(func() bool { return len(growing.Get().ids) > 0 }, func() { inConversation(scope, content) })
		}
	}
	open := ui.NewMemo(func() bool {
		state.version.Get()
		reading := scope != nil && !scope.follow.Get()
		return state.Expanded(options.Status, options.Final != nil, options.HoldOpen || reading || state.body.FocusWithin())
	})
	root := ui.Column().Key(options.ID)
	if options.RevealActions {
		root.Group()
	}
	return root.Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), themed(func(t *ui.Theme) style.Attr { return style.Gap(t.Space(4)) })).Children(func() {
		if options.Prompt != nil {
			prompt := Message(true, func() {
				Bubble(options.Prompt)
				if options.PromptActions != nil {
					actionRow(options.PromptActions, true).Key("prompt-actions").Style(style.Justify(style.End), themed(func(t *ui.Theme) style.Attr {
						// Part of the room they keep is the gap to the steps.
						return style.Margin(0, 0, -t.Space(3), 0)
					}))
				}
			})
			if options.PromptActions != nil {
				prompt.Group()
			}
		}
		if foldable {
			withSteps(func() {
				foldRow(options.Summary, open, func() {
					state.SetExpanded(!open.Peek())
					scope.Pause()
				})
			})
		}
		withSteps(func() {
			ui.Show(open, func() {
				inConversation(scope, func() {
					ui.Column().Key("steps").Ref(&state.body).Style(style.Width(style.Fill), style.MinWidth(0), themed(func(t *ui.Theme) style.Attr { return style.Gap(t.Space(4)) })).Children(func() {
						if growing != nil {
							growingSteps(growing, scope)
							return
						}
						for i, step := range options.Steps {
							stepColumn(stepRow{step, options.Status == Running && i == len(options.Steps)-1}, scope)
						}
					})
				})
			}, func() { inConversation(scope, options.Folded) })
		})
		switch {
		case options.Progress != nil && (options.Status == Running || options.Status == Waiting):
			options.Progress()
		case options.Status == Running:
			workingRow(options.Working)
		}
		if options.Final != nil {
			ui.Column().Key("final").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() { Message(false, options.Final) })
		}
		if options.Footer != nil {
			ui.Column().Key("footer").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() { options.Footer() })
		}
		if options.Actions != nil {
			actionRow(options.Actions, options.RevealActions).Key("actions")
		}
	})
}

// actionRow is a message's actions, hidden while hide is set until the
// pointer is over the group around it or the focus is in it.
func actionRow(actions View, hide bool) ui.Element {
	row := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), themed(func(t *ui.Theme) style.Attr { return style.Gap(t.Space(1)) }))
	if hide {
		row.Style(themed(func(*ui.Theme) style.Attr {
			if components.TouchMin() > 0 {
				return style.Of()
			}
			return style.Of(style.Opacity(0), style.GroupHover(style.Opacity(1)), style.FocusWithin(style.Opacity(1)))
		}))
	}
	return row.Children(func() { actions() })
}

// stepRow is a step and whether it is the one a running turn is at.
type stepRow struct {
	Step

	live bool
}

// sameMessage reports whether the message of r is still that of other.
func (r stepRow) sameMessage(other stepRow) bool { return r.Version == other.Version }

// sameHeading reports whether the group of r is still headed as that of
// other, whose heading may tell a live group from a settled one.
func (r stepRow) sameHeading(other stepRow) bool {
	return r.Version == other.Version && r.live == other.live
}

// stepList is the steps of a turn that grows, by ID and in order.
type stepList struct {
	ids  []string
	rows map[string]stepRow
}

// followSteps follows the steps of a turn that grows.
func followSteps(steps func() []Step, running bool) *ui.Memo[stepList] {
	return ui.NewMemoFunc(func() stepList {
		given := steps()
		l := stepList{make([]string, len(given)), make(map[string]stepRow, len(given))}
		for i, step := range given {
			l.ids[i] = step.ID
			l.rows[step.ID] = stepRow{step, running && i == len(given)-1}
		}
		return l
	}, nil)
}

// growingSteps builds the steps of a turn that grows. A step keeps its column
// for as long as it is among them, and each part of it follows what it shows.
func growingSteps(steps *ui.Memo[stepList], scope *ConversationState) {
	ui.For(func() []string { return steps.Get().ids }, func(id string) string { return id }, func(id string) {
		// A step on its way out keeps what it last showed.
		var last stepRow
		step := ui.NewMemoFunc(func() stepRow {
			if row, ok := steps.Get().rows[id]; ok {
				last = row
			}
			return last
		}, nil)
		ui.Column().Key(id).Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			ui.DynamicOnFunc(step.Get, func(step stepRow) { inConversation(scope, step.Message) }, stepRow.sameMessage)
			ui.Show(func() bool { return len(step.Get().Activities) > 0 }, func() { activityGroup(step.Peek(), step, scope) })
		})
	})
}

// stepColumn is one step that does not change.
func stepColumn(step stepRow, scope *ConversationState) {
	ui.Column().Key(step.ID).Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
		if step.Message != nil {
			step.Message()
		}
		if len(step.Activities) > 0 {
			activityGroup(step, nil, scope)
		}
	})
}

// foldRow is the divider-centered summary of a completed turn.
func foldRow(label string, open ui.Reader[bool], toggle func()) {
	ui.Row().Key("fold").Style(style.Width(style.Fill), style.Height(24), style.Align(style.Center), style.Gap(10)).Children(func() {
		divider()
		b := ui.ButtonBase().Label(label).Expanded(open.Get).OnClick(toggle).Style(
			style.Height(24), style.Padding(0, 2), style.Align(style.Center), style.Gap(5), style.Background(style.Transparent),
			colored(tertiary), themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius) }))
		b.Children(func() {
			components.Text(label).Style(style.FontSize(13.5), style.FontWeight(500), colored(tertiary))
			chevron(open.Get, 11.5, tertiary)
		})
		divider()
	})
}

// chevron points down while open and right otherwise.
func chevron(open func() bool, size float32, tone func(*ui.Theme) style.Color) {
	ui.Show(open, func() { glyphOf(lucide.ChevronDown, size, tone) }, func() { glyphOf(lucide.ChevronRight, size, tone) })
}

// workingRow shows pulsing dots and the live elapsed label.
func workingRow(label string) {
	ui.Row().Key("working").Style(style.Height(22), style.Align(style.Center), style.Gap(8)).Children(func() {
		WorkingDots()
		if label != "" {
			components.Text(label).Style(style.FontSize(13.5), style.FontWeight(500), colored(tertiary))
		}
	})
}

// WorkingDots is three dots a wave passes through, marking ongoing work in a
// row such as TurnOptions.Progress. Reduced Motion holds them still.
func WorkingDots() ui.Element {
	return ui.Box().Style(style.Width(18), style.Height(6), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		reduced := p.ReduceMotion()
		color := tertiary(p.Theme())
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

// activityGroup is a disclosure header with a guide-lined list of rows. It
// follows the step through follow, which is nil for a step that does not
// change.
func activityGroup(step stepRow, follow *ui.Memo[stepRow], scope *ConversationState) {
	step.Group.init()
	current := func() stepRow { return step }
	heading := current
	if follow != nil {
		current, heading = follow.Get, ui.NewMemoFunc(follow.Get, stepRow.sameHeading).Get
	}
	open := ui.NewMemo(func() bool { return step.Group.expanded(current().live) })
	ui.Column().Key("activities").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
		b := ui.ButtonBase().Label(func() string { return heading().Title }).Expanded(open.Get).Style(
			style.Width(style.Fill), style.MinWidth(0), style.Justify(style.Start), style.Align(style.Center), style.Gap(6), style.Background(style.Transparent),
			themed(func(t *ui.Theme) style.Attr {
				return style.Of(style.Height(max(float32(26), components.TouchMin())), style.TextColor(secondary(t)),
					style.Hover(style.TextColor(style.Palette.Text)), style.Focused(style.TextColor(style.Palette.Text)))
			}))
		b.OnClick(func() {
			step.Group.set(!open.Peek())
			scope.Pause()
		})
		b.Children(func() {
			ui.DynamicOnFunc(heading, func(step stepRow) {
				if step.Heading != nil {
					step.Heading()
					return
				}
				components.Text(step.Title).Style(style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontSize(12.5), style.FontWeight(500))
			}, stepRow.sameHeading)
			chevron(open.Get, 10, tertiary)
		})
		ui.Show(open, func() {
			// Stretched rather than Fill, which would add the margin to it.
			ui.Column().Style(style.MinWidth(0), style.Margin(0, 0, 0, 6), style.Padding(0, 0, 2, 12), style.BorderColor(style.Palette.Border), style.Gap(func() float32 { return activityGap(current().Activities) }), style.BorderWidth(0, 0, 0, 1)).Children(func() {
				if follow == nil {
					inConversation(scope, func() {
						for _, a := range step.Activities {
							ActivityRow(a)
						}
					})
					return
				}
				ui.For(func() []versionedActivity {
					activities := current().Activities
					rows := make([]versionedActivity, len(activities))
					for i, a := range activities {
						rows[i] = versionedActivity{a}
					}
					return rows
				}, func(a versionedActivity) string { return a.ID }, func(a versionedActivity) {
					inConversation(scope, func() { ActivityRow(a.Activity) })
				})
			})
		})
	})
}

// versionedActivity is an activity whose row is kept until its Version
// changes.
type versionedActivity struct{ Activity }

// Equal is how ui.For tells whether to keep the row.
func (a versionedActivity) Equal(b versionedActivity) bool {
	return a.ID == b.ID && a.Version == b.Version
}

// activityGap keeps the lines of a group together where all are quiet, and
// separates its rows once one is a card.
func activityGap(activities []Activity) float32 {
	if slices.ContainsFunc(activities, func(a Activity) bool { return !a.Quiet }) {
		return 8
	}
	return 0
}

// ActivityRow renders one activity as a compact card, or a plain line when
// Quiet, that can expand to its bounded detail. Content costs and truncation
// are application-owned.
func ActivityRow(a Activity) ui.Element {
	detail := a.Content != nil && a.State != nil
	var scope *ConversationState
	if detail {
		a.State.init()
		scope = remember(&a.State.scope)
	}
	open := func() bool { return detail && a.State.open.Get() }
	root := ui.Column().Key(a.ID).Style(style.Width(style.Fill), style.MinWidth(0))
	if !a.Quiet {
		root.Style(style.Radius(9), style.BorderWidth(1), style.Overflow(style.Clip),
			ruled(strongBorder), filled(func(t *ui.Theme) style.Color { return t.Background.Mix(t.Text, .035) }))
	}
	return root.Children(func() {
		header := func(e ui.Element) {
			e.Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(8))
			if a.Quiet {
				e.Style(themed(func(*ui.Theme) style.Attr { return style.Height(max(float32(26), components.TouchMin())) })).Group()
			} else {
				e.Style(style.Height(28), style.Padding(0, 8))
			}
			e.Children(func() { activityHeader(a, detail, open) })
		}
		if !detail {
			header(ui.Row())
			return
		}
		b := ui.ButtonBase().Label(strings.TrimSpace(a.Action+" "+a.Detail)).Expanded(open).Style(style.Justify(style.Start), style.Background(style.Transparent), style.TextColor(style.Palette.Text))
		if !a.Quiet {
			b.Style(style.Hover(style.Background(style.Palette.Text.Alpha(.03))), style.Focused(style.Background(style.Palette.Text.Alpha(.03))))
		}
		header(b)
		b.OnClick(func() {
			a.State.open.Update(func(v bool) bool { return !v })
			scope.Pause()
		})
		ui.Show(open, func() { inConversation(scope, func() { activityDetail(a) }) })
	})
}

// activityHeader is what an activity did, to what, and how it stands.
func activityHeader(a Activity, detail bool, open func() bool) {
	icon := a.Icon
	if icon == nil {
		icon = lucide.Wrench
	}
	glyphOf(icon, 12, tertiary)
	target := style.Of(style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontSize(12.5), colored(secondary))
	if a.Trailing == nil {
		target = style.Of(target, style.Grow(1))
	}
	switch {
	case !a.Quiet:
		components.Text(a.Action).Style(style.Shrink(0), style.FontSize(12.5), style.FontWeight(600), colored(secondary))
	case a.Status == Running:
		Shimmer(a.Action, 12.5, style.Palette.TextMuted, style.Palette.Text).Style(style.Shrink(1), style.MinWidth(0))
	default:
		components.Text(a.Action).Style(style.Shrink(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontSize(12.5), colored(secondary))
	}
	if a.Quiet {
		// The target gives way before the action does.
		target = style.Of(target, style.Shrink(100), colored(tertiary))
	}
	if a.Detail != "" {
		components.Text(a.Detail).Style(target)
	}
	if a.Trailing != nil {
		ui.Row().Key("trailing").Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() { a.Trailing() })
	}
	if a.Detail == "" || a.Trailing != nil {
		ui.Box().Style(style.Grow(1))
	}
	switch {
	case a.Status == Failed:
		ui.Icon(lucide.X()).Style(style.Width(10), style.Height(10), style.NoShrink(true), style.TextColor(style.Palette.Danger))
	case a.Status == Running && !detail && !a.Quiet:
		pulseDot()
	}
	if !detail {
		return
	}
	if !a.Quiet {
		chevron(open, 10, tertiary)
		return
	}
	// The chevron of a quiet line shows only when it is of use, in room that
	// is always its own.
	ui.Row().Key("disclosure").Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
		if open() || components.TouchMin() > 0 {
			return style.Of()
		}
		return style.Of(style.Opacity(0), style.GroupHover(style.Opacity(1)), style.GroupFocusWithin(style.Opacity(1)))
	})).Children(func() { chevron(open, 10, tertiary) })
}

// activityDetail is the bounded, scrolling content of an open activity. A
// running one follows its output while it is read at the end.
func activityDetail(a Activity) {
	height := a.MaxHeight
	if height <= 0 {
		height = 400
	}
	if a.Status == Running {
		stickToEnd(a.State.Scroll, ui.NewSignal(true))
	}
	view := components.ScrollView(components.ScrollViewOptions{}).Style(style.Width(style.Fill), style.MaxHeight(height)).TrackScroll(a.State.Scroll)
	padding := style.Padding(8, 12)
	if a.Quiet {
		// Under the action rather than its icon.
		padding = style.Padding(2, 0, 6, 20)
	} else {
		view.Style(style.BorderWidth(1, 0, 0, 0), ruled(strongBorder))
	}
	view.Children(func() {
		body := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), padding, style.Gap(8), colored(secondary))
		if a.Mono {
			body.Style(style.Font("monospace"), style.FontSize(12))
		}
		body.Children(func() { a.Content() })
	})
}

// stickToEnd scrolls sc to its end as its content grows for as long as
// follow holds, which is while the user has not scrolled away from the end.
func stickToEnd(sc *ui.ScrollState, follow *ui.Signal[bool]) {
	ui.Watch(sc.Y, func(y, _ float32) { follow.Set(y >= sc.MaxY()-2) })
	ui.Watch(sc.MaxY, func(_, _ float32) {
		if follow.Peek() {
			sc.ScrollTo(0, math.MaxFloat32)
		}
	})
}

// resumeWithin is how far from the end, in DIPs, a disclosure that closed may
// leave the transcript for it to follow again: the room of a row or two that a
// running turn added while the disclosure was open.
const resumeWithin = 64

// followEnd keeps the transcript of s at its end while it follows, and has it
// follow again when what a disclosure opened or closed left it at the end, or
// what one closed left it near there.
func followEnd(s *ConversationState) {
	stickToEnd(s.Scroll, s.follow)
	c := ui.Current()
	ui.AfterFrame(func() {
		if !s.paused {
			return
		}
		s.paused = false
		// The scroll state learns of this frame's layout only after it.
		c.Post(func() {
			closed := s.Scroll.MaxY() < s.pausedMaxY
			if s.AtLatest() || closed && s.Scroll.Y() >= s.Scroll.MaxY()-resumeWithin {
				s.JumpToLatest()
			}
		})
	})
}

func pulseDot() {
	ui.Box().Style(style.Width(5), style.Height(5), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		alpha := float32(1)
		if !p.ReduceMotion() {
			p.RepaintAfter(50 * time.Millisecond)
			alpha = float32(.45 + .55*(1+math.Sin(float64(p.Now().UnixMilli()%1000)/1000*2*math.Pi))/2)
		}
		p.Fill(r, p.Theme().Accent.Alpha(alpha), r.W/2)
	})
}

func divider() {
	ui.Box().Style(style.Grow(1), style.Height(1), style.Background(style.Palette.Border))
}

// Waku-derived tones layered on the frame theme. Those that are Palette
// tokens (overlay, overlayStrong, tertiary) need no theme to resolve, so
// styles made of them may follow signals set from anywhere.
var (
	overlayTone       = style.Palette.Text.Alpha(.05)
	overlayStrongTone = style.Palette.Text.Alpha(.09)
	tertiaryTone      = style.Palette.TextMuted
)

func secondary(t *ui.Theme) style.Color    { return t.Text.Mix(t.TextMuted, .45) }
func tertiary(*ui.Theme) style.Color       { return tertiaryTone }
func strongBorder(t *ui.Theme) style.Color { return t.Border.Mix(t.Text, .08) }
func overlay(*ui.Theme) style.Color        { return overlayTone }
func overlayStrong(*ui.Theme) style.Color  { return overlayStrongTone }

// themed gives style attributes that depend on the theme's concrete colors or
// metrics, which Palette tokens cannot express: it runs again when the
// window's theme or preferences change. It holds the window it is made in, so
// that it may also follow signals set from outside it.
func themed(attrs func(t *ui.Theme) style.Attr) style.Attr {
	c := ui.Current()
	return style.Dynamic(func() style.Attr { return attrs(c.Theme()) })
}

// openFace shades a popover's trigger, which keeps the shade under the
// pointer, while the popover is open.
func openFace(open func() bool) style.Attr {
	return style.Dynamic(func() style.Attr {
		if open() {
			return style.Of(style.Background(overlayStrongTone), style.Hover(style.Background(overlayStrongTone)), style.Focused(style.Background(overlayStrongTone)))
		}
		return style.Of()
	})
}

// colored, filled and ruled style text, background and border colors from
// one of the tones above.
func colored(tone func(*ui.Theme) style.Color) style.Attr {
	return themed(func(t *ui.Theme) style.Attr { return style.TextColor(tone(t)) })
}

func filled(tone func(*ui.Theme) style.Color) style.Attr {
	return themed(func(t *ui.Theme) style.Attr { return style.Background(tone(t)) })
}

func ruled(tone func(*ui.Theme) style.Color) style.Attr {
	return themed(func(t *ui.Theme) style.Attr { return style.BorderColor(tone(t)) })
}

// glyphOf is a square icon of size in a tone, which keeps its size in a
// tight row. A nil tone inherits the text color.
func glyphOf(src func() *ui.SVG, size float32, tone func(*ui.Theme) style.Color) ui.Element {
	e := components.Icon(src).Style(style.Width(size), style.Height(size), style.NoShrink(true))
	if tone != nil {
		e.Style(colored(tone))
	}
	return e
}

// imageOf shows a source that may change, such as one still loading.
func imageOf(src ui.Reader[ui.ImageSource]) *ui.ImageElement {
	return ui.Image(func() ui.ImageSource { return src.Get() })
}

// flag reads an optional state function, false when absent.
func flag(f func() bool) func() bool {
	if f == nil {
		return func() bool { return false }
	}
	return f
}

// Message lays out a message independently of its surface. Outgoing messages
// align to the trailing edge; incoming content uses the available width.
func Message(outgoing bool, content View) ui.Element {
	e := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true))
	if outgoing {
		e.Style(style.Align(style.End))
	}
	return e.Children(func() {
		if content != nil {
			content()
		}
	})
}

// Bubble is the raised surface of an outgoing message.
func Bubble(content View) ui.Element {
	return ui.Column().Style(style.MinWidth(0), style.MaxWidth(540), style.Padding(9, 14, 8, 14), style.Gap(7), style.Radius(12),
		filled(func(t *ui.Theme) style.Color { return t.Background.Mix(t.Text, .06) })).Children(func() {
		if content != nil {
			content()
		}
	})
}

// ConversationState retains MyGo's scroll state. Use one per transcript;
// replacing a transcript should also replace this state. This first version
// uses ordinary scrolling to preserve selection; it does not virtualize history
// or anchor prepended rows. Applications must bound retained history themselves.
// Its zero value is ready: the signals are made when it is first used.
type ConversationState struct {
	Scroll *ui.ScrollState
	// follow is whether the transcript keeps its end in view as it grows.
	follow *ui.Signal[bool]
	// paused is set by Pause until the frame that shows what it was for, and
	// pausedMaxY is how far the transcript scrolled when it was.
	paused     bool
	pausedMaxY float32
}

func (s *ConversationState) init() {
	if s.Scroll == nil {
		s.Scroll = ui.NewScrollState()
	}
	if s.follow == nil {
		s.follow = ui.NewSignal(true).OwnedWrite()
	}
}

// Pause stops the transcript following its end, so that the view stays where
// it is as a disclosure of the application's own opens or closes in it. This
// package's disclosures do so themselves. Call it from the handler that
// toggles the disclosure.
//
// It covers the next frame alone, so the change of layout must land in that
// one: content that arrives later or a height that animates needs a Pause for
// each frame that changes the layout. Once the frame shows, the transcript
// follows again if it is at its end, or if it became shorter and is within a
// row or two of its end; otherwise it stays until the user returns to the end.
// Outside a conversation, on a nil state, Pause does nothing.
func (s *ConversationState) Pause() {
	if s == nil {
		return
	}
	s.init()
	if !s.paused {
		s.paused, s.pausedMaxY = true, s.Scroll.MaxY()
	}
	s.follow.Set(false)
}

// Build makes content as part of the transcript: turns in it learn whether the
// user is reading, and disclosures which transcript to pause. What the
// transcript's own content function makes directly needs no Build. What is made
// after that does, so call it in the row of a ui.For, the branch of a ui.Show
// and the body of a ui.Dynamic; without it, opening a turn's steps or an
// activity while the transcript follows its end scrolls them away. The parts a
// Turn makes later find their conversation themselves.
func (s *ConversationState) Build(content View) { inConversation(s, content) }

// activeConversation is the transcript whose content is being built, which
// the turns in it learn their reading state and pause following from.
var activeConversation *ConversationState

// remember returns the transcript being built, and keeps it in the state of
// what is built so that building it again, outside the transcript's own
// build, finds it.
func remember(slot **ConversationState) *ConversationState {
	if activeConversation != nil {
		*slot = activeConversation
	}
	return *slot
}

// AtLatest reports whether the previously laid-out viewport is at the bottom.
func (s *ConversationState) AtLatest() bool {
	s.init()
	return s.Scroll.Y() >= s.Scroll.MaxY()-2
}

// away reports whether the transcript neither follows its end nor is there,
// which is when a way back is of use.
func (s *ConversationState) away() bool { return !s.follow.Get() && !s.AtLatest() }

// JumpToLatest resumes bottom following.
func (s *ConversationState) JumpToLatest() {
	s.init()
	s.follow.Set(true)
	s.Scroll.ScrollTo(0, math.MaxFloat32)
}

// ContentWidth is the reading width of transcripts and the composer.
const ContentWidth = 720

// Conversation owns a bounded scroll viewport and a jump button. Give its
// parent a bounded height. Supply a localized jumpLabel. Following uses MyGo's
// scroll state and yields when the user scrolls up. The button is overlaid so
// its appearance cannot change viewport height.
func Conversation(state *ConversationState, jumpLabel string, content View) ui.Element {
	return ConversationWith(state, ConversationOptions{JumpLabel: jumpLabel}, content)
}

// ConversationOptions tunes a conversation.
type ConversationOptions struct {
	// JumpLabel names the button that returns to the end.
	JumpLabel string
	// JumpHidden hides that button while it reports true, for a host that
	// offers its own way back, following the signals it reads. Nil never does.
	JumpHidden func() bool
	// Compact tightens the padding and the gap between turns for a sidebar.
	Compact bool
}

// ConversationWith is Conversation with options. Wrap what content makes later,
// such as the rows of a ui.For over the turns, in ConversationState.Build:
//
//	chat.ConversationWith(&state, options, func() {
//		ui.For(turns, turnID, func(t turn) {
//			state.Build(func() { chat.Turn(&t.state, t.options()) })
//		})
//	})
func ConversationWith(state *ConversationState, options ConversationOptions, content View) ui.Element {
	state.init()
	jumpHidden := flag(options.JumpHidden)
	padY, padX, gap := float32(22), float32(20), float32(48)
	if options.Compact {
		padY, padX, gap = 12, 14, 28
	}
	return ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.MinWidth(0)).Children(func() {
		components.ScrollView(components.ScrollViewOptions{}).Key("viewport").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).TrackScroll(state.Scroll).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Align(style.Center), style.Padding(padY, padX)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(ContentWidth), style.MinWidth(0), style.Gap(gap)).Children(func() {
					inConversation(state, content)
				})
			})
		})
		followEnd(state)
		ui.Show(func() bool { return state.away() && !jumpHidden() }, func() {
			b := components.Button("", components.ButtonSecondary).Label(options.JumpLabel).OnClick(state.JumpToLatest).Style(
				style.Position(style.Absolute), style.Attach(style.AnchorBottom, style.AnchorBottom), style.Width(28), style.Height(28), style.Padding(0), style.Radius(14),
				themed(func(t *ui.Theme) style.Attr { return style.Margin(t.Space(2)) }))
			b.Children(func() { glyphOf(lucide.ArrowDown, 14, nil) })
			components.Tooltip(b, options.JumpLabel)
		})
	})
}

// inConversation builds content as the transcript of state.
func inConversation(state *ConversationState, content View) {
	saved := activeConversation
	activeConversation = state
	defer func() { activeConversation = saved }()
	if content != nil {
		content()
	}
}

// ComposerOptions supplies localized labels and optional application controls.
// Enter sends outside input-method composition and Shift+Enter inserts a
// newline. While Running, Stop is shown, and a nonempty draft also offers
// Send so the application can interrupt the run with the new message.
type ComposerOptions struct {
	Label, Placeholder, SendLabel, StopLabel string
	// Running, SendDisabled and StopDisabled give the composer's state, read
	// as it changes: pass a signal's Get. Nil is false.
	Running func() bool
	// Accessory holds controls in the card's bottom row, such as model chips.
	Accessory View
	// Trailing holds compact controls immediately before Send or Stop, with
	// an 8-point gap. Unlike Accessory, this slot does not shrink.
	Trailing View
	// Attachments appears above the editor; Footer below the card.
	Attachments, Footer View
	// HasAttachments reports whether Attachments has anything to show, for a
	// draft that gains and loses them: without any, they take no room. Nil
	// always shows the row.
	HasAttachments func() bool
	// AcceptFiles makes the card a drop target for files from other apps,
	// whose paths OnFiles gets. Reading or attaching them remains application
	// work.
	AcceptFiles bool
	OnFiles     func(paths []string)
	// DropOptions additionally accepts native data such as images, which
	// OnDrop gets. The host prepares the Drop; the composer never reads files
	// or stores data.
	DropOptions transfer.DropOptions
	OnDrop      func(drop transfer.Drop)
	// OnSend runs when the draft is sent, by Enter or the Send button; the
	// application clears the draft after accepting it. OnStop runs for Stop,
	// and the application owns request cancellation.
	OnSend, OnStop func()
	// OnKey sees a key pressed in the editor before the composer does, plain
	// Enter among them, for menus the draft opens or recalling earlier
	// messages. Return true to consume it. As with ui.TextAreaElement's
	// OnTextKey, it sees neither the keys that type text nor those an input
	// method takes.
	OnKey func(k ui.TextKey) bool
	// OnPaste runs for keyboard and menu paste, including non-text clipboard
	// contents. Return true to consume it; false preserves normal text editing.
	// Hosts may read the clipboard here, but must prepare attachments off-thread.
	OnPaste func(text string) bool
	// SendDisabled prevents sending while the host prepares attachments or is
	// otherwise not ready. Editing and Stop remain available.
	SendDisabled func() bool
	// StopDisabled keeps Stop shown but inactive while the host's run cannot
	// be interrupted yet. Editing and Send remain available.
	StopDisabled func() bool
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

// ComposerResult holds the composer's elements. Dragging reports either kind
// of accepted drag over the card.
type ComposerResult struct {
	Root ui.Element
	// Input is the editor.
	Input *ui.TextAreaElement
	// Card is the editor surface, excluding Footer. Hosts may style its
	// background or material without changing the frame theme.
	Card     ui.Element
	Dragging ui.Reader[bool]
}

// Composer builds a multiline editor card with send/stop and an accessory row.
// Keep draft outside the frame; a running request never discards the next draft.
func Composer(draft *ui.Signal[string], options ComposerOptions) ComposerResult {
	var result ComposerResult
	running, sendDisabled, stopDisabled := flag(options.Running), flag(options.SendDisabled), flag(options.StopDisabled)
	empty := func() bool { return strings.TrimSpace(draft.Get()) == "" }
	canSend := func() bool { return !empty() && !sendDisabled() }
	send := func() {
		if options.OnSend != nil {
			options.OnSend()
		}
	}
	filesOver, dataOver := ui.NewSignal(false), ui.NewSignal(false)
	dragging := ui.NewMemo(func() bool { return filesOver.Get() || dataOver.Get() })
	result.Dragging = dragging
	result.Root = ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true)).Children(func() {
		card := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 0), style.Radius(13), style.BorderWidth(1),
			style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: style.RGBA(0, 0, 0, .04)}),
			themed(func(t *ui.Theme) style.Attr {
				if dragging.Get() {
					return style.Of(style.BorderColor(style.Palette.Accent.Alpha(.7)), style.Background(t.Surface.Mix(t.Text, .09)))
				}
				return style.Of(style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface), style.FocusWithin(style.BorderColor(strongBorder(t))))
			}))
		result.Card = card
		card.Children(func() {
			if options.Attachments != nil {
				row := func() {
					ui.Row().Key("attachments").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6), style.Padding(0, 10, 6, 10)).Children(func() { options.Attachments() })
				}
				if options.HasAttachments == nil {
					row()
				} else {
					ui.Show(options.HasAttachments, row)
				}
			}
			result.Input = composerEditor(draft, options, canSend, send)
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Margin(8, 0, 0, 0), style.Padding(0, 10), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(4)).Children(func() {
					if options.Accessory != nil {
						options.Accessory()
					}
				})
				if options.Trailing != nil {
					ui.Row().Key("trailing").Style(style.NoShrink(true), style.Align(style.Center), style.Gap(8)).Children(func() { options.Trailing() })
				}
				ui.Show(func() bool { return running() && empty() }, func() {
					pillAction(options.StopLabel, style.Palette.Danger.Alpha(.14), style.Palette.Danger, stopDisabled).OnClick(func() {
						if options.OnStop != nil {
							options.OnStop()
						}
					})
				}, func() {
					pillAction(options.SendLabel, style.Palette.Accent, style.Palette.AccentText, func() bool { return !canSend() }).OnClick(send)
				})
			})
		})
		if options.AcceptFiles {
			card.OnFileDrop(func(files []string) {
				if options.OnFiles != nil {
					options.OnFiles(files)
				}
			})
			card.OnFileDragOver(filesOver.Set)
		}
		if len(options.DropOptions.Formats) > 0 {
			card.OnDataDrop(options.DropOptions, func(d transfer.Drop) {
				if options.OnDrop != nil {
					options.OnDrop(d)
				}
			})
			card.OnDataDragOver(func(_ transfer.Offer, over bool) { dataOver.Set(over) })
		}
		if options.Footer != nil {
			ui.Row().Key("composer-footer").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(4, 10, 0, 10), style.Align(style.Center), style.Gap(2),
				// The 28-DIP strip holds a fine pointer's compact controls; a
				// coarse one's TouchMin-sized controls raise it.
				themed(func(t *ui.Theme) style.Attr { return style.Height(max(float32(28), components.TouchMin()+4)) })).
				Children(func() { options.Footer() })
		}
	})
	return result
}

// composerEditor is the card's text area. It takes plain Enter as it arrives,
// as the multiline editor would insert a newline for it; composition keeps
// its own Enter, and Shift+Enter still reaches the editor.
func composerEditor(draft *ui.Signal[string], options ComposerOptions, canSend func() bool, send func()) *ui.TextAreaElement {
	kb := composerEditorOptions(options)
	area := ui.TextAreaBase(draft).Keyboard(kb.Keyboard).ReturnKey(kb.ReturnKey).Capitalize(kb.Capitalize).Autofill(kb.Autofill).Lines(1, 10)
	if kb.Autocorrect != nil {
		area.Autocorrect(*kb.Autocorrect)
	}
	area.Placeholder(options.Placeholder)
	area.OnTextKey(func(k ui.TextKey) bool {
		if options.OnKey != nil && options.OnKey(k) {
			return true
		}
		if k.Key != ui.KeyEnter || k.Mods != 0 || area.Composing() {
			return false
		}
		if canSend() {
			send()
		}
		return true
	})
	// MyGo's OnPaste wraps fn without a nil check, so attach only a real hook.
	if options.OnPaste != nil {
		area.OnPaste(options.OnPaste)
	}
	area.Label(options.Label).FocusRing(false).Style(style.Width(style.Fill), style.MinHeight(40), style.Padding(2, 14, 0, 14), style.FontSize(13.5), style.Disabled(style.Opacity(.45)))
	return area
}

// pillAction is a rounded text button of fill and ink, muted while disabled
// reports true.
func pillAction(label string, fill, ink style.Color, disabled func() bool) ui.Element {
	b := ui.ButtonBase().Label(label).Disabled(disabled).Style(style.Padding(0, 12), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center),
		style.Background(fill), style.TextColor(ink),
		style.Hover(style.Opacity(.9)), style.Pressed(style.Opacity(.8)),
		style.Disabled(style.Background(overlayStrongTone), style.TextColor(tertiaryTone)),
		themed(func(t *ui.Theme) style.Attr {
			h := max(float32(26), components.TouchMin())
			return style.Of(style.Height(h), style.Radius(h/2))
		}))
	b.Children(func() {
		components.Text(label).Style(style.SingleLine(true), style.FontSize(12.5), style.FontWeight(600))
	})
	return b
}

// IconAction is a keyboard-operable, named icon button with a focus tooltip.
func IconAction(label string, icon func() *ui.SVG) ui.Element {
	b := ui.ButtonBase().Label(label).Style(style.NoShrink(true), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Transparent),
		themed(func(t *ui.Theme) style.Attr {
			hit := max(float32(26), components.TouchMin())
			return style.Of(style.Width(hit), style.Height(hit), style.TextColor(tertiary(t)),
				style.Hover(style.Background(overlay(t)), style.TextColor(style.Palette.Text)),
				style.Focused(style.Background(overlay(t)), style.TextColor(style.Palette.Text)))
		}))
	b.Children(func() { glyphOf(icon, 14, nil) })
	components.Tooltip(b, label)
	return b
}
