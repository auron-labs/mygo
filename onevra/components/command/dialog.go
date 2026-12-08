package command

import (
	"strings"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/internal/l10n"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// CommandDialog hosts CommandView in Onevra's modal surface, shown while open
// is true. The host owns opening shortcuts, query resets and closing on
// activation. Dialog dismissal and focus restoration follow components.Dialog.
// With ExpandOnSearch, its height fits the input until a query is committed.
func CommandDialog[V ui.ListValue[Item]](open *ui.Signal[bool], s *State, items V, options Options, dialog components.DialogOptions) {
	s.ensure()
	if dialog.Label == "" {
		dialog.Label = fallback(options.SearchLabel, l10n.In(ui.Current().Locale()).Text("commands"))
	}
	ui.Watch(open.Get, func(shown, _ bool) {
		if !shown {
			_ = s.ReleaseInputSource() // Restoration failures remain available in s.InputSourceError.
		}
	})
	components.Dialog(open, dialog, func(panel ui.Element) {
		panel.Style(style.Width(640), style.Padding(0), style.Gap(0), style.Overflow(style.Clip),
			themed(func(t *ui.Theme) style.Attr { return style.Radius(t.Radius * 3) }),
			style.Dynamic(func() style.Attr {
				if !options.ExpandOnSearch || len(strings.TrimSpace(s.Query.Get())) > 0 {
					return style.Height(440)
				}
				return style.Of()
			}))
		CommandView(s, items, options)
	})
}
