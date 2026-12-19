package components

import (
	"strings"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// LogLevel says how a log line is coloured.
type LogLevel int

const (
	// LogDefault is a line of no particular level: LogView classifies it with
	// LogViewOptions.Classify.
	LogDefault LogLevel = iota
	// LogDebug dims a line.
	LogDebug
	// LogInfo shows a line in the normal text colour, without classifying it.
	LogInfo
	// LogWarning shows a line in the warning colour.
	LogWarning
	// LogError shows a line in the danger colour.
	LogError
	// LogSuccess shows a line in the success colour.
	LogSuccess
)

// LogLine is one line of a LogView. Time, when set, shows dimmed before Text.
type LogLine struct {
	Text  string
	Time  string
	Level LogLevel
}

// ClassifyLogLine guesses a line's level from common markers of tools and CI
// logs, ignoring case: "error:", "fatal", "panic:", "::error", "warning:",
// "warn", "::warning", a leading cross. It gives LogDefault for any other.
func ClassifyLogLine(text string) LogLevel {
	t := strings.ToLower(strings.TrimSpace(text))
	for _, p := range []string{"error:", "err ", "::error", "fatal", "panic:", "✗", "❌"} {
		if strings.HasPrefix(t, p) {
			return LogError
		}
	}
	for _, p := range []string{"warning:", "warn", "::warning"} {
		if strings.HasPrefix(t, p) {
			return LogWarning
		}
	}
	return LogDefault
}

// LogViewOptions configures LogView. Lines is required.
type LogViewOptions struct {
	// Lines gives the lines to show; it may read signals, which the view
	// follows.
	Lines func() []LogLine
	// Classify picks the level of a line whose Level is LogDefault. Nil uses
	// ClassifyLogLine.
	Classify func(text string) LogLevel
	// Follow, when set, says whether the view sticks to the end as lines
	// arrive. Scrolling away from the end sets it false, scrolling back or the
	// header's toggle sets it true. Nil follows the end until scrolled away,
	// without outside state.
	Follow *ui.Signal[bool]
	// Header shows the bar with the Title, the follow toggle and Copy all. A
	// Title or Actions shows it too.
	Header bool
	// Title heads the header.
	Title string
	// Actions adds buttons to the header, after Copy all.
	Actions func()
	// Empty replaces the text shown while there are no lines; empty means the
	// localized default.
	Empty string
	// MinHeight and MaxHeight, when either is set, size the view to its lines
	// within these bounds, in DIPs, rather than filling its parent.
	MinHeight, MaxHeight float32
}

// LogView shows process, build or daemon output: monospace, selectable
// lines in a virtualized list that follows the end as lines arrive. A level
// colours each line; a header offers following and copying every line.
func LogView(o LogViewOptions) ui.Element {
	classify := o.Classify
	if classify == nil {
		classify = ClassifyLogLine
	}
	follow := o.Follow
	if follow == nil {
		follow = ui.NewSignal(true)
	}
	lines := o.Lines
	rowHeight := func(t *ui.Theme) float32 { return t.Rem(1.25) }

	box := ui.Column()
	box.Style(s.MinHeight(0), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }))
	if o.MinHeight > 0 || o.MaxHeight > 0 {
		box.Style(s.NoShrink(true))
	} else {
		box.Style(s.Grow(1))
	}

	state := &ListState{FollowEnd: true}
	box.Children(func() {
		if o.Header || o.Title != "" || o.Actions != nil {
			logHeader(o, follow, lines)
		}
		body := ui.Box().Style(s.Direction(s.Vertical), s.MinHeight(0), s.Overflow(s.Clip))
		if o.MinHeight > 0 || o.MaxHeight > 0 {
			body.Style(themed(func(t *ui.Theme) s.Attr {
				h := float32(len(lines())) * rowHeight(t)
				h = max(h, o.MinHeight, rowHeight(t))
				if o.MaxHeight > 0 {
					h = min(h, o.MaxHeight)
				}
				return s.Height(h)
			}))
		} else {
			body.Style(s.Grow(1))
		}
		body.Children(func() {
			l := collection(state, func() int { return len(lines()) }, ui.RoleList, nil, nil, func(i int) {
				// Rows are kept by index, and the line at an index changes when
				// a capped log drops its oldest lines, so the row reads it live.
				line := func() LogLine {
					if all := lines(); i < len(all) {
						return all[i]
					}
					return LogLine{}
				}
				ui.Row().Style(s.Gap(8), themed(func(t *ui.Theme) s.Attr { return s.Height(rowHeight(t)) }), s.Padding(0, 8), s.Font("monospace"), s.FontSize(12),
					s.Dynamic(func() s.Attr {
						l := line()
						level := l.Level
						if level == LogDefault {
							level = classify(l.Text)
						}
						return s.TextColor(logColor(level))
					})).Children(func() {
					ui.Show(func() bool { return line().Time != "" }, func() {
						ui.Text(func() string { return line().Time }).Style(s.SingleLine(true), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
					})
					ui.Text(func() string { return line().Text }).Style(s.SingleLine(true))
				})
			})
			l.Style(s.Grow(1), s.MinHeight(0)).Selectable()
			logFollow(l, follow)
			ui.Show(func() bool { return len(lines()) == 0 }, func() {
				empty := o.Empty
				if empty == "" {
					empty = localized().NoOutput
				}
				ui.Text(empty).Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Padding(12),
					s.TextColor(s.Palette.TextMuted))
			})
		})
	})
	return box
}

func logColor(l LogLevel) s.Color {
	switch l {
	case LogDebug:
		return s.Palette.TextMuted
	case LogWarning:
		return s.Palette.Warning
	case LogError:
		return s.Palette.Danger
	case LogSuccess:
		return s.Palette.Success
	}
	return s.Palette.Text
}

// logFollow links the follow signal to the list: the toggle jumps to the end
// and a list scrolled away from it turns following off.
func logFollow(l *ui.ListElement[int, any], follow *ui.Signal[bool]) {
	ui.Watch(follow.Get, func(on, _ bool) {
		if on {
			l.ScrollToEnd()
		} else if l.AtEnd() {
			l.HoldPlace()
		}
	})
	ui.Watch(l.AtEnd, func(at, _ bool) {
		if follow.Peek() != at {
			follow.Set(at)
		}
	})
}

func logHeader(o LogViewOptions, follow *ui.Signal[bool], lines func() []LogLine) {
	c := ui.Current()
	ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(1), t.Space(2)) })).Children(func() {
		ui.Text(o.Title).Style(s.SingleLine(true), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
		ToggleButton(follow, localized().FollowOutput).Style(s.FontSize(12))
		IconButton(lucide.Copy(), localized().CopyAll, IconButtonPlain).OnClick(func() {
			all := ui.Untrack(lines)
			text := make([]string, len(all))
			for i, l := range all {
				text[i] = l.Text
			}
			c.WriteClipboard(strings.Join(text, "\n"))
		})
		if o.Actions != nil {
			o.Actions()
		}
	})
}
