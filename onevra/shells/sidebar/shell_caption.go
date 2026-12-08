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
	w := s.host
	m := l10n.In(c.Locale())
	// Use a consistent compact glyph size without shrinking the hit targets.
	glyph := func(t *ui.Theme) float32 { return t.Rem(0.875) }
	ui.Row().Key("window-controls").Style(style.NoShrink(true), style.Gap(4), style.Align(style.Center)).Children(func() {
		// Asymmetric padding lowers the centered glyph by 2 DIPs at normal scale.
		iconButton(lucide.Minus(), m.Text("minimizeWindow"), glyph).
			Style(themed(func(t *ui.Theme) style.Attr { return style.Padding(t.Rem(0.25), 0, 0, 0) })).
			OnClick(func() {
				if w != nil {
					w.Minimize()
				}
			})
		ui.DynamicOn(s.maximized.Get, func(maximized bool) {
			icon, label := lucide.Square(), m.Text("maximizeWindow")
			if maximized {
				icon, label = lucide.Copy(), m.Text("restoreWindow")
			}
			iconButton(icon, label, glyph).MaximizeButton().OnClick(func() {
				if w != nil {
					w.ToggleMaximize()
				}
			})
		})
		iconButton(lucide.X(), m.Text("closeWindow"), glyph).Style(
			style.Hover(style.Background(style.RGB(232, 17, 35)), style.TextColor(style.RGB(255, 255, 255))),
			style.Pressed(style.Background(style.RGB(196, 43, 28)), style.TextColor(style.RGB(255, 255, 255))),
		).OnClick(func() {
			if w != nil {
				// Close (not Destroy) preserves application close cancellation.
				w.Close()
			}
		})
	})
}

// captionWidth is the width of the caption buttons' row in the window c.
func captionWidth(c *ui.Context) float32 {
	return 3*max(32, c.Theme().Rem(2)) + 2*4
}
