package components

import (
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// IconToolbarSize is the square of an IconToolbar's buttons.
type IconToolbarSize int

const (
	// IconToolbarCompact is IconButtonCompact's small square. This is the
	// default.
	IconToolbarCompact IconToolbarSize = iota
	// IconToolbarRegular is IconButton's standard square.
	IconToolbarRegular
)

// ToolbarItem is a button of an IconToolbar.
type ToolbarItem struct {
	// Label is the accessible name and the tooltip.
	Label string
	Icon  *ui.SVG
	// On makes the item a toggle, checked while it returns true. It is read
	// reactively, so it follows the signals it reads and needs no
	// resynchronising after Run. Nil makes a plain action button.
	On func() bool
	// Run is the action; for a toggle, what the click does.
	Run func()
	// Disabled turns the item off while it returns true.
	Disabled func() bool
}

// IconToolbarOptions configures an IconToolbar.
type IconToolbarOptions struct {
	// Label names the toolbar for assistive technology.
	Label string
	// Size is the buttons' square.
	Size IconToolbarSize
	// KeepFocus leaves the keyboard focus where it is when a button is
	// pressed, as a formatting bar over a text editor needs.
	KeepFocus bool
	// Disabled turns every item off while it returns true.
	Disabled func() bool
	// Wrap lets the rows of buttons wrap onto further lines instead of the
	// ones that do not fit going into an overflow menu.
	Wrap bool
}

// IconToolbar creates a toolbar of icon buttons, one cluster per group,
// the clusters set apart by thin dividers: a formatting bar, view options,
// drawing tools. It is one stop of Tab, and the arrow keys, Home and End
// move among its enabled buttons. An item with On is a toggle that shows
// the accent face of a ToggleButton while on.
func IconToolbar(groups [][]ToolbarItem, opts IconToolbarOptions) ui.Element {
	style := IconButtonCompact
	if opts.Size == IconToolbarRegular {
		style = IconButtonPlain
	}
	bar := ui.Toolbar(func() {
		for i, group := range groups {
			if i > 0 {
				ui.Box().Style(s.Width(1), s.NoShrink(true), s.Background(s.Palette.Border),
					themed(func(t *ui.Theme) s.Attr { return s.Of(s.Height(t.Rem(1)), s.Margin(0, t.Space(1))) }))
			}
			for _, item := range group {
				b := dimmed(IconButton(item.Icon, item.Label, style)).Style(s.Checked(
					s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
				if item.On != nil {
					b.Role(ui.RoleToggleButton).Checked(item.On)
				}
				if item.Run != nil {
					b.OnClick(item.Run)
				}
				if item.Disabled != nil || opts.Disabled != nil {
					b.Disabled(func() bool {
						return opts.Disabled != nil && opts.Disabled() || item.Disabled != nil && item.Disabled()
					})
				}
			}
		}
	})
	if opts.Label != "" {
		bar.Label(opts.Label)
	}
	if opts.KeepFocus {
		bar.KeepFocus()
	}
	if opts.Wrap {
		bar.Style(s.Wrap(true))
	}
	return bar
}
