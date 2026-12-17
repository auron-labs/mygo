package components

import (
	"path/filepath"
	"strings"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

// FileDropZoneOptions configures FileDropZone. The zero value is a zone that
// takes any file and shows the default icon and texts.
type FileDropZoneOptions struct {
	// Icon is the icon above the texts. Nil shows lucide's upload icon.
	Icon func() *ui.SVG
	// Title is the main line. Empty shows the localized "Drop files here".
	Title string
	// Hint is the muted line under the title. Empty shows the localized
	// "or click to browse"; the line is hidden without OnBrowse.
	Hint string
	// Extensions are the file extensions the zone takes, in lower case with the
	// dot (".png"). Files match regardless of the case of their extension.
	// Empty takes every file.
	Extensions []string
	// OnDrop runs with the paths of the files dropped on the zone that
	// Extensions let through. It does not run when none did.
	OnDrop func(paths []string)
	// OnReject runs with the paths of the dropped files that Extensions
	// refused, for telling the user.
	OnReject func(paths []string)
	// OnBrowse runs when the zone is clicked, or activated with Enter or Space,
	// for opening a file picker. Without it the zone is only a drop target.
	OnBrowse func()
	// Disabled makes the zone ignore drops and clicks, and dims it.
	Disabled bool
	// Children draws custom content in place of the icon and texts, keeping the
	// highlight while files are dragged over it. With it the zone fills the
	// space it is given, so a whole pane can take files.
	Children func()
}

// FileDropZone creates a target for files dragged from other apps: a dashed
// rounded area with an icon, a title and a hint that takes the accent tint
// while files are over it. Activating it calls OnBrowse, and dropping files
// calls OnDrop with those that match Extensions.
func FileDropZone(options FileDropZoneOptions) ui.Element {
	over := ui.NewSignal(false)
	var zone ui.Element
	if options.OnBrowse != nil {
		zone = ui.ButtonBase().OnClick(func() {
			if !options.Disabled {
				options.OnBrowse()
			}
		})
	} else {
		zone = ui.Column()
	}
	zone.BaseStyle(s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Padding(16),
		s.BorderStyle(s.Dashed), s.BorderWidth(1.5))
	if options.OnBrowse != nil {
		zone.Style(s.Cursor(s.CursorPointer))
	}
	if options.Children != nil {
		zone.Style(s.Grow(1), s.MinWidth(0))
	}
	zone.Style(themed(func(t *ui.Theme) s.Attr {
		if over.Get() {
			return s.Of(s.Radius(t.Radius), s.BorderColor(t.Accent), s.Background(t.Accent.Alpha(.12)))
		}
		return s.Of(s.Radius(t.Radius), s.BorderColor(t.Border), s.Background(s.Transparent),
			s.Hover(s.BorderColor(t.Text.Alpha(.4))))
	}))
	dimmed(zone.Disabled(options.Disabled))

	zone.OnFileDragOver(func(in bool) { over.Set(in && !options.Disabled) })
	zone.OnFileDrop(func(paths []string) {
		if options.Disabled {
			return
		}
		accepted, rejected := filterExtensions(paths, options.Extensions)
		if len(rejected) > 0 && options.OnReject != nil {
			options.OnReject(rejected)
		}
		if len(accepted) > 0 && options.OnDrop != nil {
			options.OnDrop(accepted)
		}
	})

	if options.Children != nil {
		return zone.Children(options.Children)
	}
	title := options.Title
	if title == "" {
		title = localized().DropFiles
	}
	hint := options.Hint
	if hint == "" {
		hint = localized().BrowseFiles
	}
	icon := options.Icon
	if icon == nil {
		icon = lucide.Upload
	}
	if options.OnBrowse != nil {
		zone.Label(title)
	}
	return zone.Children(func() {
		Icon(icon).Style(themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Width(t.Space(8)), s.Height(t.Space(8)), s.TextColor(t.TextMuted))
		}))
		Text(title).Style(s.FontWeight(500), s.TextAlign(s.Center))
		if options.OnBrowse != nil {
			Text(hint).Style(s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
		}
	})
}

// filterExtensions splits paths into those whose extension is in extensions
// (lower case, with the dot) and the rest. No extensions accepts all.
func filterExtensions(paths, extensions []string) (accepted, rejected []string) {
	if len(extensions) == 0 {
		return paths, nil
	}
	for _, p := range paths {
		ext := strings.ToLower(filepath.Ext(p))
		ok := false
		for _, want := range extensions {
			if ext == strings.ToLower(want) {
				ok = true
				break
			}
		}
		if ok {
			accepted = append(accepted, p)
		} else {
			rejected = append(rejected, p)
		}
	}
	return accepted, rejected
}
