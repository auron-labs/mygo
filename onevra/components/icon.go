package components

import "github.com/auron-labs/mygo/ui"

// Icon creates an SVG icon from a parsed asset or a named accessor such as
// lucide.Search (without calling it). Accessors are followed, so the icon
// updates when a signal the accessor reads changes; the asset package owns
// parsing and caching. A typed nil SVG or accessor produces an empty icon.
//
// Icons inherit text color and font size from their parent. Use Size to set
// explicit dimensions and Label to supply application-owned accessible text.
// MyGo owns rendering, aspect ratio and element semantics. No icon registry or
// dependency on a particular icon pack is introduced.
func Icon[T *ui.SVG | func() *ui.SVG](source T) ui.Element {
	switch value := any(source).(type) {
	case *ui.SVG:
		return ui.Icon(value)
	case func() *ui.SVG:
		if value != nil {
			return ui.Icon(value)
		}
	}
	return ui.Icon((*ui.SVG)(nil))
}
