package chat

import (
	"slices"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/transfer"
	"github.com/auron-labs/mygo/ui"
)

// SidebarState retains a Sidebar's draft and presentation. Keep one per
// sidebar for its lifetime: it resets the transcript's scroll and the turns'
// folding itself when SidebarOptions.Conversation changes. Its zero value is
// ready: the signals are made when the sidebar is first built, or by
// NewSidebarState for an application that reads the draft before then.
type SidebarState struct {
	// Draft is the composer's text. Clear it after accepting Send.
	Draft *ui.Signal[string]
	// History shows the conversation list in place of the transcript. The
	// header's History button toggles it; choosing a conversation or New
	// closes it.
	History *ui.Signal[bool]
	// Agent, Model and Effort retain the pickers' popovers.
	Agent, Model PickerState
	Effort       EffortState

	conversation string
	asking       string // the permission the card last showed
	transcript   ConversationState
	history      *ui.ScrollState
	input        *ui.TextAreaElement
	turns        map[string]*TurnState
	groups       map[string]*GroupState
	activities   map[string]*ActivityState
}

// NewSidebarState returns a state with its signals made.
func NewSidebarState() *SidebarState {
	s := &SidebarState{}
	s.init()
	return s
}

func (s *SidebarState) init() {
	if s.Draft == nil {
		s.Draft = ui.NewSignal("")
		s.History = ui.NewSignal(false)
		s.history = ui.NewScrollState()
		s.transcript.init()
		s.Agent.init()
		s.Model.init()
	}
	if s.Effort.Open == nil {
		s.Effort.Open = ui.NewSignal(false)
	}
}

// Turn builds a turn with the sidebar's retained folding, filling each
// step's nil Group and each detailed activity's nil State by ID. Use it to
// build turns in SidebarOptions.Transcript.
func (s *SidebarState) Turn(options TurnOptions) ui.Element {
	s.init()
	options.Steps = s.retainSteps(options.ID, options.Steps)
	if steps := options.StepsFunc; steps != nil {
		options.StepsFunc = func() []Step { return s.retainSteps(options.ID, steps()) }
	}
	turn := retained(&s.turns, options.ID)
	turn.scope = &s.transcript
	return Turn(turn, options)
}

// retainSteps returns a turn's steps with their nil states filled. They are
// copies, which keep the application's slices untouched.
func (s *SidebarState) retainSteps(turn string, steps []Step) []Step {
	steps = slices.Clone(steps)
	for i := range steps {
		step := &steps[i]
		if len(step.Activities) == 0 {
			continue
		}
		if step.Group == nil {
			step.Group = retained(&s.groups, turn+"\x00"+step.ID)
		}
		step.Activities = slices.Clone(step.Activities)
		for j := range step.Activities {
			if a := &step.Activities[j]; a.Content != nil {
				if a.State == nil {
					a.State = retained(&s.activities, turn+"\x00"+a.ID)
				}
				a.State.scope = &s.transcript
			}
		}
	}
	return steps
}

func retained[T any](states *map[string]*T, key string) *T {
	if *states == nil {
		*states = map[string]*T{}
	}
	state := (*states)[key]
	if state == nil {
		state = new(T)
		(*states)[key] = state
	}
	return state
}

// Suggestion starts a conversation: choosing it puts Prompt, or Label when
// Prompt is empty, in the composer.
type Suggestion struct {
	Label, Prompt string
	Icon          func() *ui.SVG
}

// Permission is a question a running turn waits on, such as whether the
// agent may run a command. Detail shows in monospace, as a command or path
// does; Content replaces it, for example with a diff. Options are the
// answers in order, the first being the primary one; only their ID and
// Label are used.
type Permission struct {
	ID, Title, Detail string
	Content           View
	Options           []Option
}

// PermissionAnswer is the option chosen for a permission; both IDs are empty
// when none was.
type PermissionAnswer struct{ Permission, Option string }

// SidebarOptions describes the shown conversation and what surrounds it.
// Strings are application content. The sidebar names its own controls from
// Onevra's catalog in the window's language; applications change them with
// "onevra.chat…" messages in their catalogs. The handlers run after the
// control they belong to has done its part, such as closing History.
type SidebarOptions struct {
	// Conversation is the shown conversation's stable ID. Changing it resets
	// the transcript's scroll and the turns' folding.
	Conversation string
	// Title names the conversation in the header; empty reads
	// "New conversation".
	Title string
	// Turns are the conversation's requests and responses, oldest first,
	// built as SidebarState.Turn builds them.
	Turns []TurnOptions
	// Transcript replaces the built Turns and the empty state, for content
	// such as turns interleaved with notices. Build its turns with
	// SidebarState.Turn to keep their folding.
	Transcript View
	// Running shows Stop in the composer and disables New, History and the
	// pickers until the turn ends.
	Running bool
	// Permissions are the questions the running turn waits on, oldest first.
	// The first shows as a card at the end of the transcript, scrolled into
	// view when it arrives; OnAnswer gets the option chosen.
	Permissions []Permission
	OnAnswer    func(PermissionAnswer)

	// EmptyIcon (Sparkles by default), EmptyTitle and EmptyText introduce a
	// conversation without turns, above Suggestions. Empty replaces all four.
	EmptyIcon             func() *ui.SVG
	EmptyTitle, EmptyText string
	Suggestions           []Suggestion
	Empty                 View

	// Conversations are what History lists, newest first: Label is a
	// conversation's title, Detail trailing text such as when it was last
	// updated, and Group a heading such as "Today" over consecutive ones.
	// Nil omits History. OnNew asks for a new conversation, and OnOpen and
	// OnDelete name one from History.
	Conversations []Option
	// Deletable gives each listed conversation a delete button.
	Deletable bool
	OnNew     func()
	OnOpen    func(id string)
	OnDelete  func(id string)

	// Agents fill the picker below the composer, and Models and Efforts the
	// model and reasoning pickers in it; Agent, Model and Effort are the
	// chosen IDs, and OnAgent, OnModel and OnEffort get the ID chosen. Empty
	// lists omit their pickers. The composer's footer, which holds the agent
	// picker, exists only when the sidebar is first built with Agents,
	// RefreshAgents or Composer.Footer set: give Agents an empty, non-nil
	// list to reserve it for agents found later.
	Agents   []Option
	Agent    string
	Models   []Option
	Model    string
	Efforts  []Option
	Effort   string
	OnAgent  func(id string)
	OnModel  func(id string)
	OnEffort func(id string)
	// RefreshAgents shows a button beside the agent picker that asks to
	// look for agents again, which OnRefreshAgents handles.
	RefreshAgents   bool
	OnRefreshAgents func()

	// Notice is short status above the composer, such as while the
	// application looks for agents, or why a request cannot be sent.
	Notice string
	// Composer is passed to the composer, whose handlers (OnSend, OnStop,
	// OnFiles, OnDrop, OnPaste) and flags (SendDisabled, StopDisabled) are
	// called as they are in the options at the time. The sidebar sets
	// Running, fills empty labels and the placeholder, adds the model and
	// reasoning pickers after Accessory, and the agent picker before Footer;
	// its views are taken when the sidebar is first built.
	Composer ComposerOptions
	// HeaderActions builds controls in the header before History and New,
	// such as one that closes the sidebar. Top builds content between the
	// header and the transcript, such as what the conversation works on.
	HeaderActions, Top View
	// TopInset reserves room above the header for a title bar the sidebar
	// sits under, such as sidebar.HeaderHeight(c) in a sidebar shell's Right.
	TopInset float32
}

// SidebarResult holds the sidebar's elements.
type SidebarResult struct {
	Root ui.Element
	// Composer holds the composer's elements.
	Composer ComposerResult
}

// Sidebar is an assistant panel: a header with the conversation's title,
// History and New; the transcript, or an empty state with suggestions, and
// the permission the running turn waits on; and the composer with agent,
// model and reasoning pickers. Give its parent a bounded height. It starts
// no work: the application runs turns, keeps conversations and applies the
// handlers' calls.
//
// options is read as the sidebar's parts follow it: the header, transcript,
// pickers and notice each make themselves again when what they show
// changes, and the composer is made once, so that typing and focus are
// never disturbed.
func Sidebar(state *SidebarState, options func() SidebarOptions) SidebarResult {
	state.init()
	var result SidebarResult
	words := l10n.In(ui.Current().Locale())
	showHistory := func() bool { return state.History.Get() && options().Conversations != nil }
	ui.Watch(func() string {
		if q := options().Permissions; len(q) > 0 {
			return q[0].ID
		}
		return ""
	}, func(asking, _ string) {
		if asking != "" && asking != state.asking {
			state.transcript.JumpToLatest()
		}
		state.asking = asking
	})
	ui.Watch(func() bool { return options().Running }, func(running, _ bool) {
		if running {
			state.Agent.Open.Set(false)
			state.Model.Open.Set(false)
			state.Effort.Open.Set(false)
		}
	})
	result.Root = ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.MinWidth(0),
		style.PaddingTop(func() float32 { return max(0, options().TopInset) })).Children(func() {
		sidebarHeader(words, state, options)
		ui.Dynamic(func() {
			if top := options().Top; top != nil {
				ui.Column().Key("top").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Padding(0, 12, 4, 12)).Children(func() { top() })
			}
		})
		ui.Show(showHistory, func() { conversationList(words, state, options) }, func() {
			ConversationWith(&state.transcript, ConversationOptions{JumpLabel: words.Text("chatJumpToLatest"), Compact: true}, func() {
				ui.Dynamic(func() { sidebarTranscript(words, state, options()) })
			})
		})
		ui.Column().Key("composer").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Padding(4, 10, 10, 10), style.Gap(8)).Children(func() {
			notice := ui.NewMemo(func() string { return options().Notice })
			ui.Show(func() bool { return notice.Get() != "" }, func() {
				components.Text(notice.Get()).Style(style.Padding(0, 4), style.FontSize(12), colored(tertiary))
			})
			result.Composer = Composer(state.Draft, sidebarComposer(words, state, options))
			state.input = result.Composer.Input
		})
	})
	return result
}

// sidebarTranscript is what the transcript shows: the app's own, the empty
// state or the turns, and the permission the running turn waits on.
func sidebarTranscript(words l10n.Messages, state *SidebarState, options SidebarOptions) {
	if state.conversation != options.Conversation {
		state.conversation = options.Conversation
		state.turns, state.groups, state.activities = nil, nil, nil
		state.transcript.JumpToLatest()
	}
	switch {
	case options.Transcript != nil:
		options.Transcript()
	case len(options.Turns) == 0:
		emptyState(state, options)
	default:
		for _, turn := range options.Turns {
			state.Turn(turn)
		}
	}
	if len(options.Permissions) > 0 {
		permissionCard(words, options.Permissions, options.OnAnswer)
	}
}

// sidebarHeader shows the title and the History and New actions, which
// follow what they depend on.
func sidebarHeader(words l10n.Messages, state *SidebarState, options func() SidebarOptions) {
	type header struct {
		title                          string
		running, history, conversation bool
	}
	view := ui.NewMemo(func() header {
		o := options()
		return header{title: o.Title, running: o.Running, history: state.History.Get(), conversation: o.Conversations != nil}
	})
	ui.Row().Key("header").Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Padding(0, 8, 0, 14), style.Align(style.Center), style.Gap(2),
		themed(func(t *ui.Theme) style.Attr { return style.Height(max(float32(40), components.TouchMin()+8)) })).Children(func() {
		ui.Dynamic(func() {
			h := view.Get()
			title := h.title
			switch {
			case h.history:
				title = words.Text("chatConversations")
			case title == "":
				title = words.Text("chatNewConversation")
			}
			components.Text(title).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontSize(13), style.FontWeight(600), style.TextColor(style.Palette.Text))
			if actions := options().HeaderActions; actions != nil {
				ui.Row().Key("actions").Style(style.NoShrink(true), style.Align(style.Center), style.Gap(2)).Children(func() { actions() })
			}
			if h.conversation {
				history := IconAction(words.Text("chatHistory"), lucide.Clock).Checked(h.history).Disabled(h.running)
				if h.history {
					history.Style(filled(overlayStrong), style.TextColor(style.Palette.Text))
				}
				history.OnClick(func() { state.History.Update(func(open bool) bool { return !open }) })
			}
			IconAction(words.Text("chatNewConversation"), lucide.SquarePen).Disabled(h.running).OnClick(func() {
				state.History.Set(false)
				if f := options().OnNew; f != nil {
					f()
				}
			})
		})
	})
}

func conversationList(words l10n.Messages, state *SidebarState, options func() SidebarOptions) {
	components.ScrollView(components.ScrollViewOptions{}).Key("history").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).TrackScroll(state.history).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(4, 8, 12, 8), style.Gap(1)).Children(func() {
			ui.Dynamic(func() {
				o := options()
				if len(o.Conversations) == 0 {
					components.Text(words.Text("chatNoConversations")).Style(style.Padding(8), style.FontSize(12.5), colored(tertiary))
					return
				}
				group := ""
				for i, c := range o.Conversations {
					if c.Group != "" && (i == 0 || c.Group != group) {
						components.Text(c.Group).Style(style.Padding(10, 8, 3, 8), style.FontSize(11.5), style.FontWeight(500), colored(tertiary))
					}
					group = c.Group
					conversationRow(words, state, o, c, options)
				}
			})
		})
	})
}

func conversationRow(words l10n.Messages, state *SidebarState, o SidebarOptions, c Option, options func() SidebarOptions) {
	ui.Row().Key(c.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(2)).Children(func() {
		current := c.ID == o.Conversation
		b := ui.ButtonBase().Label(c.Label).Selected(current).Style(style.Grow(1), style.MinWidth(0), style.Padding(0, 8), style.Radius(6), style.Justify(style.Start), style.Align(style.Center), style.Gap(8),
			style.Background(style.Transparent), style.TextColor(style.Palette.Text),
			themed(func(t *ui.Theme) style.Attr {
				face := style.Of(style.Height(max(float32(32), components.TouchMin())), style.Hover(style.Background(overlay(t))), style.Focused(style.Background(overlay(t))))
				if current {
					return style.Of(face, style.Background(overlay(t)))
				}
				return face
			}))
		b.Children(func() {
			tone, weight := colored(secondary), 400
			if current {
				tone, weight = style.TextColor(style.Palette.Text), 500
			}
			components.Text(c.Label).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontSize(13), style.FontWeight(weight), tone)
			if c.Detail != "" {
				components.Text(c.Detail).Style(style.Shrink(0), style.FontSize(11.5), colored(tertiary))
			}
		})
		b.OnClick(func() {
			state.History.Set(false)
			if f := options().OnOpen; f != nil {
				f(c.ID)
			}
		})
		if o.Deletable {
			IconAction(words.Label("chatDeleteConversation", c.Label), lucide.Trash).OnClick(func() {
				if f := options().OnDelete; f != nil {
					f(c.ID)
				}
			})
		}
	})
}

// emptyState introduces a conversation without turns. Choosing a suggestion
// fills the draft and focuses the editor.
func emptyState(state *SidebarState, options SidebarOptions) {
	if options.Empty != nil {
		options.Empty()
		return
	}
	ui.Column().Key("empty").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(8), style.Padding(20, 4, 0, 4)).Children(func() {
		icon := options.EmptyIcon
		if icon == nil {
			icon = lucide.Sparkles
		}
		ui.Row().Style(style.Width(40), style.Height(40), style.NoShrink(true), style.Radius(10), style.Align(style.Center), style.Justify(style.Center), filled(overlay)).Children(func() {
			glyphOf(icon, 20, nil).Style(style.TextColor(style.Palette.Accent))
		})
		if options.EmptyTitle != "" {
			components.Text(options.EmptyTitle).Style(style.TextAlign(style.Center), style.FontSize(14), style.FontWeight(600), style.TextColor(style.Palette.Text))
		}
		if options.EmptyText != "" {
			components.Text(options.EmptyText).Style(style.TextAlign(style.Center), style.FontSize(12.5), colored(tertiary))
		}
		if len(options.Suggestions) == 0 {
			return
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Margin(8, 0, 0, 0), style.Gap(6)).Children(func() {
			for _, sug := range options.Suggestions {
				b := ui.ButtonBase().Label(sug.Label).Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(0, 10), style.Radius(8), style.BorderWidth(1), style.Justify(style.Start), style.Align(style.Center), style.Gap(8),
					style.Background(style.Transparent), style.TextColor(style.Palette.Text), ruled(strongBorder),
					themed(func(t *ui.Theme) style.Attr {
						return style.Of(style.Height(max(float32(32), components.TouchMin())), style.Hover(style.Background(overlay(t))), style.Focused(style.Background(overlay(t))))
					}))
				b.Children(func() {
					if sug.Icon != nil {
						glyphOf(sug.Icon, 14, tertiary)
					}
					components.Text(sug.Label).Style(style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"), style.FontSize(13), colored(secondary))
				})
				b.OnClick(func() {
					prompt := sug.Prompt
					if prompt == "" {
						prompt = sug.Label
					}
					state.Draft.Set(prompt)
					if state.input != nil {
						state.input.Focus()
					}
				})
			}
		})
	})
}

func permissionCard(words l10n.Messages, permissions []Permission, answer func(PermissionAnswer)) {
	p := permissions[0]
	ui.Column().Key("permission-"+p.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true), style.Padding(12), style.Radius(10), style.BorderWidth(1), style.Background(style.Palette.Surface), style.Gap(10), ruled(strongBorder)).Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
			glyphOf(lucide.ShieldAlert, 13, nil).Style(style.TextColor(style.Palette.Warning))
			components.Text(words.Text("chatNeedsApproval")).Style(style.FontSize(11.5), style.FontWeight(600), style.TextColor(style.Palette.Warning))
		})
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
			components.Text(p.Title).Style(style.FontSize(13), style.FontWeight(600), style.TextColor(style.Palette.Text))
			switch {
			case p.Content != nil:
				p.Content()
			case p.Detail != "":
				components.Text(p.Detail).Selectable().Style(style.Font("monospace"), style.FontSize(12), colored(secondary))
			}
		})
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(6)).Children(func() {
			for i, o := range p.Options {
				variant := components.ButtonSecondary
				if i == 0 {
					variant = components.ButtonPrimary
				}
				components.Button(o.Label, variant).OnClick(func() {
					if answer != nil {
						answer(PermissionAnswer{Permission: p.ID, Option: o.ID})
					}
				})
			}
		})
		if waiting := len(permissions) - 1; waiting > 0 {
			components.Text(words.Count("chatMoreWaiting", waiting)).Style(style.FontSize(12), colored(tertiary))
		}
	})
}

// sidebarComposer adds the sidebar's labels and pickers to the application's
// composer options. The application's handlers and flags are looked up as they
// are called.
func sidebarComposer(words l10n.Messages, state *SidebarState, options func() SidebarOptions) ComposerOptions {
	first := options()
	composer := first.Composer
	composer.Running = func() bool { return options().Running }
	composer.SendDisabled = func() bool { f := options().Composer.SendDisabled; return f != nil && f() }
	composer.StopDisabled = func() bool { f := options().Composer.StopDisabled; return f != nil && f() }
	composer.OnSend = func() {
		if f := options().Composer.OnSend; f != nil {
			f()
		}
	}
	composer.OnStop = func() {
		if f := options().Composer.OnStop; f != nil {
			f()
		}
	}
	composer.OnFiles = func(paths []string) {
		if f := options().Composer.OnFiles; f != nil {
			f(paths)
		}
	}
	composer.OnDrop = func(d transfer.Drop) {
		if f := options().Composer.OnDrop; f != nil {
			f(d)
		}
	}
	if first.Composer.OnPaste != nil {
		composer.OnPaste = func(text string) bool {
			f := options().Composer.OnPaste
			return f != nil && f(text)
		}
	}
	composer.OnKey = func(k ui.TextKey) bool {
		f := options().Composer.OnKey
		return f != nil && f(k)
	}
	for _, label := range []struct {
		value *string
		key   string
	}{
		{&composer.Label, "chatMessage"},
		{&composer.Placeholder, "chatPlaceholder"},
		{&composer.SendLabel, "chatSend"},
		{&composer.StopLabel, "chatStop"},
	} {
		if *label.value == "" {
			*label.value = words.Text(label.key)
		}
	}
	accessory := composer.Accessory
	composer.Accessory = func() {
		if accessory != nil {
			accessory()
		}
		sidebarPickers(words, state, options)
	}
	footer := composer.Footer
	if footer != nil || first.Agents != nil || first.RefreshAgents {
		composer.Footer = func() {
			sidebarAgents(words, state, options)
			if footer != nil {
				footer()
			}
		}
	}
	return composer
}

// pickerView is what the model and reasoning pickers show.
type pickerView struct {
	models, efforts []Option
	model, effort   string
	running         bool
}

func (a pickerView) same(b pickerView) bool {
	return a.model == b.model && a.effort == b.effort && a.running == b.running &&
		sameOptions(a.models, b.models) && sameOptions(a.efforts, b.efforts)
}

// sameOptions compares what the pickers show of options; the functions that
// lead them are only checked for being there, as functions cannot be compared.
func sameOptions(a, b []Option) bool {
	return slices.EqualFunc(a, b, func(x, y Option) bool {
		return x.ID == y.ID && x.Label == y.Label && x.Detail == y.Detail && x.Description == y.Description && x.Group == y.Group &&
			(x.Icon == nil) == (y.Icon == nil) && (x.Image == nil) == (y.Image == nil) && (x.Leading == nil) == (y.Leading == nil)
	})
}

// sidebarPickers are the model and reasoning pickers in the composer.
func sidebarPickers(words l10n.Messages, state *SidebarState, options func() SidebarOptions) {
	view := ui.NewMemoFunc(func() pickerView {
		o := options()
		return pickerView{models: o.Models, efforts: o.Efforts, model: o.Model, effort: o.Effort, running: o.Running}
	}, pickerView.same)
	ui.Row().Key("pickers").Style(style.MinWidth(0), style.Shrink(1), style.Align(style.Center), style.Gap(2)).Disabled(func() bool { return view.Get().running }).Children(func() {
		ui.Dynamic(func() {
			v := view.Get()
			if len(v.models) > 0 {
				Picker(&state.Model, PickerOptions{
					Label:       optionLabel(v.models, v.model, words.Text("chatModel")),
					SearchLabel: words.Text("chatSearchModels"), EmptyText: words.Text("chatNoMatches"),
					Options: v.models, Selected: v.model,
					OnChoose: func(id string) {
						if f := options().OnModel; f != nil {
							f(id)
						}
					},
				})
			}
			if len(v.efforts) > 0 {
				effort := ui.NewMemo(func() string { return view.Get().effort })
				EffortPicker(&state.Effort, EffortPickerOptions{
					Label: words.Text("chatEffort"), Icon: lucide.Brain, Levels: v.efforts, Selected: effort.Get,
					OnChoose: func(id string) {
						if f := options().OnEffort; f != nil {
							f(id)
						}
					},
				})
			}
		})
	})
}

// sidebarAgents are the agent picker and its refresh action, in the
// composer's footer.
func sidebarAgents(words l10n.Messages, state *SidebarState, options func() SidebarOptions) {
	type agents struct {
		options []Option
		agent   string
		refresh bool
		running bool
	}
	view := ui.NewMemoFunc(func() agents {
		o := options()
		return agents{options: o.Agents, agent: o.Agent, refresh: o.RefreshAgents, running: o.Running}
	}, func(a, b agents) bool {
		return a.agent == b.agent && a.refresh == b.refresh && a.running == b.running && sameOptions(a.options, b.options)
	})
	ui.Row().Key("agents").Style(style.MinWidth(0), style.Shrink(1), style.Align(style.Center), style.Gap(2)).Disabled(func() bool { return view.Get().running }).Children(func() {
		ui.Dynamic(func() {
			v := view.Get()
			ui.Row().Style(style.MinWidth(0), style.Shrink(1)).Disabled(len(v.options) == 0).Children(func() {
				Picker(&state.Agent, PickerOptions{
					Label: optionLabel(v.options, v.agent, words.Text("chatChooseAgent")), Icon: lucide.Bot,
					SearchLabel: words.Text("chatSearchAgents"), EmptyText: words.Text("chatNoMatches"),
					Options: v.options, Selected: v.agent,
					OnChoose: func(id string) {
						if f := options().OnAgent; f != nil {
							f(id)
						}
					},
				})
			})
			if v.refresh {
				IconAction(words.Text("chatRefreshAgents"), lucide.RotateCw).OnClick(func() {
					if f := options().OnRefreshAgents; f != nil {
						f()
					}
				})
			}
		})
	})
}

// optionLabel is the label of the chosen option, or fallback when none is.
func optionLabel(options []Option, id, fallback string) string {
	for _, o := range options {
		if o.ID == id {
			return o.Label
		}
	}
	return fallback
}
