package components

import "github.com/auron-labs/mygo/ui"

// Image displays a decoded *ui.Bitmap or *ui.SVG in its own colors.
// Applications own loading, decoding, caching and errors; reuse decoded assets
// rather than performing file or network I/O in a content builder.
//
// Images default to their intrinsic size in DIPs and contain-fit when resized.
// Use s.Width and s.Height, Fit, s.Radius and Grayscale on the returned element
// to customize its presentation, and Label for application-owned accessible
// text. A nil source produces an empty element. MyGo owns rendering, layout and image semantics.
func Image(source ui.ImageSource) *ui.ImageElement {
	switch v := source.(type) {
	case nil:
		return ui.Image((*ui.Bitmap)(nil))
	case *ui.Bitmap:
		return ui.Image(v)
	case *ui.SVG:
		return ui.Image(v)
	}
	return ui.Image(func() ui.ImageSource { return source })
}
