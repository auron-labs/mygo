// Package components provides product-neutral common controls built on MyGo.
// Callers own business state, localized text and actions. Native window and
// page composition belong to the shells/plain and shells/sidebar packages.
//
// A control is built once, when its view runs: it holds state in signals and
// follows them through bindings, and answers the user through handlers such as
// OnClick and OnChange.
//
// Common controls use MyGo's unstyled bases, which own pointer, keyboard, focus
// and accessibility semantics. Colors and sizes come from the window's theme
// (see the theme package) as style attributes: Palette tokens, or functions of
// the theme where a color is derived from it; hover, press, focus and disabled
// looks are state styles. Disabled controls use the style's opacity treatment.
// The shells install the theme their ShellOptions names before content builds;
// without a shell, callers can apply one through the theme package.
//
// Complex components live in independent subpackages: chart, command and
// chat. These may compose common controls; this package does not
// depend on its subpackages.
//
// The package covers everyday controls, not MyGo's full catalog. For anything
// else, compose MyGo's styled widgets or its bases directly. Import components
// alongside MyGo's ui package; neither requires an import alias.
package components
