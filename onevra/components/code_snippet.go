package components

import (
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CopyButtonOptions tunes a CopyButton.
type CopyButtonOptions struct {
	// For is how long the button shows it copied before it reverts. Zero is
	// 1.5 seconds.
	For time.Duration
	// OnCopy receives the text instead of the clipboard, for a custom sink.
	OnCopy func(string)
	// Label and CopiedLabel override the localized "Copy" and "Copied".
	Label, CopiedLabel string
	// IconSize is the icon's in DIPs, for a small button beside text. Zero is
	// 1.25 rem.
	IconSize float32
}

// CopyButton creates an icon button that copies text() to the clipboard and
// shows a check mark, labeled "Copied", for a moment before it reverts.
// text runs at each click, so it can read changing state.
func CopyButton(text func() string, opts ...CopyButtonOptions) ui.Element {
	if len(opts) > 1 {
		panic("components.CopyButton: at most one options value")
	}
	var o CopyButtonOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	words := localized()
	label := words.Copy
	if o.Label != "" {
		label = o.Label
	}
	copied := words.Copied
	if o.CopiedLabel != "" {
		copied = o.CopiedLabel
	}
	hold := o.For
	if hold <= 0 {
		hold = 1500 * time.Millisecond
	}
	c := ui.Current()
	done := ui.NewSignal(false)
	var cancel func()
	name := func() string {
		if done.Get() {
			return copied
		}
		return label
	}
	b := ui.ButtonBase().Label(name)
	b.Style(
		s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorDefault),
		s.Hover(s.Background(s.Palette.Text.Alpha(0.08))),
		s.Pressed(s.Background(s.Palette.Text.Alpha(0.14))),
		themed(func(t *ui.Theme) s.Attr {
			side := max(32, t.Rem(2), TouchMin())
			return s.Of(s.Radius(t.Radius), s.Width(side), s.Height(side))
		}))
	b.Children(func() {
		glyph := themed(func(t *ui.Theme) s.Attr {
			size := o.IconSize
			if size <= 0 {
				size = t.Rem(1.25)
			}
			return s.Of(s.Width(size), s.Height(size))
		})
		ui.Show(done, func() {
			Icon(lucide.Check()).Style(glyph, s.TextColor(s.Palette.Success))
		}, func() {
			Icon(lucide.Copy()).Style(glyph)
		})
	})
	Tooltip(b, name)
	b.OnClick(func() {
		if o.OnCopy != nil {
			o.OnCopy(text())
		} else {
			c.WriteClipboard(text())
		}
		if cancel != nil {
			cancel()
		}
		done.Set(true)
		cancel = c.After(hold, func() { done.Set(false) })
	})
	return b
}

// SnippetPart is a run of a CodeSnippet.
type SnippetPart struct {
	Text string
	// Placeholder draws the run as a value for the reader to replace, in the
	// accent color on a faint tint of it.
	Placeholder bool
}

// SnippetOptions tunes a CodeSnippet.
type SnippetOptions struct {
	// Wrap breaks long text over lines. Otherwise it stays on one line and
	// is cut off with an ellipsis.
	Wrap bool
	// Prefix is shown muted before the text, as a shell prompt ("$ "). It is
	// not copied.
	Prefix string
	// Copy tunes the trailing copy button.
	Copy CopyButtonOptions
}

// CodeSnippetText is CodeSnippet of a command with no placeholders.
func CodeSnippetText(text string, opts ...SnippetOptions) ui.Element {
	return CodeSnippet([]SnippetPart{{Text: text}}, opts...)
}

// CodeSnippet creates a bordered, monospace, selectable box for a command or
// a short piece of code, with a button that copies its plain text. Parts
// marked Placeholder stand out so the reader knows what to replace.
func CodeSnippet(parts []SnippetPart, opts ...SnippetOptions) ui.Element {
	if len(opts) > 1 {
		panic("components.CodeSnippet: at most one options value")
	}
	var o SnippetOptions
	if len(opts) == 1 {
		o = opts[0]
	}
	var plain strings.Builder
	for _, p := range parts {
		plain.WriteString(p.Text)
	}
	copyText := plain.String()
	spans := make([]ui.Span, 0, len(parts)+1)
	if o.Prefix != "" {
		spans = append(spans, ui.Span{Text: o.Prefix, Style: s.Of(s.TextColor(s.Palette.TextMuted))})
	}
	for _, p := range parts {
		span := ui.Span{Text: p.Text}
		if p.Placeholder {
			span.Style = s.Of(
				s.TextColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.12)),
				s.Padding(0, 3), s.Radius(3))
		}
		spans = append(spans, span)
	}
	box := ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(4), s.MinWidth(0),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(t.Radius), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.FontSize(t.FontSize-1))
		}))
	box.Children(func() {
		body := ui.Spans(spans).Style(s.Font("monospace"), s.Grow(1), s.Shrink(1), s.MinWidth(0)).Selectable()
		if o.Wrap {
			body.Style(s.Wrap(true))
		} else {
			body.Style(s.SingleLine(true))
		}
		CopyButton(func() string { return copyText }, o.Copy).Style(s.NoShrink(true))
	})
	return box
}
