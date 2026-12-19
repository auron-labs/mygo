package components

import (
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// BannerOptions customizes a banner. The zero value is a neutral notice with
// the info icon and no detail, actions or close button.
type BannerOptions struct {
	// Tone tints the fill, border and title, and picks the default icon.
	Tone BadgeTone
	// Icon replaces the tone's icon. It is decorative; the title must state the
	// status on its own.
	Icon *ui.SVG
	// Detail is a line under the title that wraps.
	Detail string
	// Actions builds the trailing controls, such as buttons, into the banner's
	// row. It runs once.
	Actions func()
	// Open makes the banner dismissible: it shows while the signal is true, and
	// its close button sets it false.
	Open *ui.Signal[bool]
	// DismissLabel names the close button. Empty means the localized default.
	DismissLabel string
}

// Banner creates a persistent inline notice: a full-width row with a leading
// icon, a bold title, an optional wrapping detail and trailing actions. It is
// neither modal nor transient; give it BannerOptions.Open to let the user
// dismiss it, and the banner fades out as it closes.
//
// Danger and warning banners are announced as alerts, the others politely as
// status. The title is the accessible label.
func Banner(title string, options ...BannerOptions) ui.Element {
	if len(options) > 1 {
		panic("components.Banner: at most one options value")
	}
	var o BannerOptions
	if len(options) == 1 {
		o = options[0]
	}
	row := ui.Row()
	if o.Open == nil {
		bannerBuild(row, title, o)
		return row
	}
	// The row is the stable parent; the banner inside comes and goes with Open.
	row.Style(s.Width(s.Fill))
	row.Children(func() {
		ui.Show(o.Open, func() { bannerBuild(ui.Row(), title, o) })
	})
	return row
}

// bannerBuild styles b as the banner and fills it.
func bannerBuild(b ui.Element, title string, o BannerOptions) {
	role := ui.RoleStatus
	if o.Tone == BadgeDanger || o.Tone == BadgeWarning {
		role = ui.RoleAlert
	}
	icon := o.Icon
	if icon == nil {
		icon = bannerIcon(o.Tone)
	}
	b.Role(role).Label(title).Style(
		s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true), s.BorderWidth(1), s.FontWeight(500),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(
				s.Gap(t.Space(3)), s.Padding(t.Space(3), t.Space(4)), s.Radius(t.Radius*1.5), s.FontSize(t.FontSize),
				badgeColors(t, o.Tone), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		}),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Opacity: true, Colors: true}))
	b.Children(func() {
		Icon(icon).Style(s.NoShrink(true),
			themed(func(t *ui.Theme) s.Attr { return s.Of(s.Width(t.Rem(1.125)), s.Height(t.Rem(1.125))) })).Role(ui.RoleNone)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(.5)) })).Children(func() {
			Text(title).Style(s.FontWeight(s.Bold))
			if o.Detail != "" {
				Text(o.Detail).Style(s.FontWeight(400), s.TextColor(s.Palette.Text))
			}
		})
		if o.Actions != nil {
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true), themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(2)) })).Children(o.Actions)
		}
		if o.Open != nil {
			label := o.DismissLabel
			if label == "" {
				label = localized().Dismiss
			}
			IconButton(lucide.X(), label, IconButtonCompact).OnClick(func() { o.Open.Set(false) }).Style(s.NoShrink(true))
		}
	})
}

// bannerIcon is the default icon of a tone.
func bannerIcon(tone BadgeTone) *ui.SVG {
	switch tone {
	case BadgeSuccess:
		return lucide.CircleCheck()
	case BadgeWarning:
		return lucide.TriangleAlert()
	case BadgeDanger:
		return lucide.CircleX()
	}
	return lucide.Info()
}
