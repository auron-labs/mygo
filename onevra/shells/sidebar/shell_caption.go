package sidebar

import (
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

type shellCaptionWindow interface {
	Minimize()
	ToggleMaximize()
	IsMaximized() bool
	Close()
}

func (s *Shell) captionButtons() {
	c := ui.Current()
	w, _ := s.host.(shellCaptionWindow)
	m := l10n.In(c.Locale())
	// Use a consistent compact glyph size without shrinking the hit targets.
	iconSize := c.Theme().Rem(0.875)
	ui.Row().Key("window-controls").Style(style.NoShrink(true), style.Gap(4), style.Align(style.Center)).Children(func() {
		// Asymmetric padding lowers the centered glyph by 2 DIPs at normal scale.
		// TODO(mygo 1.0): .Padding(c.Theme().Rem(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		minimize := iconButton(lucide.Minus(), m.Text("minimizeWindow"), iconSize).
			Style(style.Padding(c.Theme().Rem(0.25), 0, 0, 0))
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if minimize.Clicked() && w != nil {
			w.Minimize()
		}
		icon, label := lucide.Square(), m.Text("maximizeWindow")
		if w != nil && w.IsMaximized() {
			icon, label = lucide.Copy(), m.Text("restoreWindow")
		}
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if iconButton(icon, label, iconSize).MaximizeButton().Clicked() && w != nil {
			w.ToggleMaximize()
		}
		closeButton := iconButton(lucide.X(), m.Text("closeWindow"), iconSize)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		if closeButton.Hovered() || closeButton.Pressed() {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			closeButton.TextColor(style.RGB(255, 255, 255))
		}
		closeButton.Draw(func(p *ui.Painter, r ui.Rect) {
			// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
			if closeButton.IsDisabled() {
				return
			}
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if closeButton.Pressed() {
				p.Fill(r, style.RGB(196, 43, 28), c.Theme().Radius)
			} else if closeButton.Hovered() {
				p.Fill(r, style.RGB(232, 17, 35), c.Theme().Radius)
			}
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if closeButton.Clicked() && w != nil {
			// Close (not Destroy) preserves application close cancellation.
			w.Close()
		}
	})
}

// captionWidth is the width of the caption buttons' row.
func captionWidth() float32 {
	c := ui.Current()
	return 3*max(32, c.Theme().Rem(2)) + 2*4
}
