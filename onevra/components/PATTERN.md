# Porting a widget to ui 1.0

Ported and tested: `button.go`, `icon_button.go`, `badge.go`, `text.go`, and
the helpers in `controls.go`. Read them next to this guide.

A widget's constructor runs once. It makes elements, gives them styles and
handlers, and returns. Nothing in it reads `Hovered()`, `Clicked()` or a
bound `*T`; what changes later is a signal, a state style or a binding.

## Styles

Constant looks go in `BaseStyle`, which the caller's `Style` merges over.
`BaseStyle` replaces the base the element had, so restate what the base
gave (`ui.ButtonBase()` is a centered row that does not shrink):

```go
b.BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
	s.NoShrink(true), s.Padding(6, 14), s.Cursor(s.CursorDefault))
```

Base style paddings, gaps and sizes are written for a theme `Spacing` of 4
(`t.Space(1.5)` is `6`) and scale with the theme on their own. `BaseStyle`
takes constants only: properties, states, bundles. Anything that reads the
theme goes in `Style`.

Hover, press, focus and disabled are state styles inside the style, never
read:

```go
s.Of(s.Background(s.Palette.Surface),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)))
```

`s.Focused`, `s.FocusVisible`, `s.Disabled`, `s.Checked`, `s.Enter` and
`s.Exit` work the same. The engine does not hover or press a disabled
element, and dims it to half opacity unless its `s.Disabled` style sets an
opacity; `dimmed(e)` sets Onevra's 0.45 that way.

## Theme colors

| Old | New |
|---|---|
| `t.Surface`, `t.Text`, `t.Accent`, `t.Border`... in a style | `s.Palette.Surface`... (resolved at paint, follows theme changes) |
| `t.Text.Alpha(.14)` | `s.Palette.Text.Alpha(.14)` (`Alpha` keeps the token) |
| `t.Background.Mix(t.Text, .08)`, `.Over`, `t.Dark`, `t.Radius`, `t.Rem(n)`, `t.Space(n)` outside base style | `themed(func(t *ui.Theme) s.Attr {...})` in `Style` |
| `ui.Color`, `ui.Hex`, `ui.RGBA` | `s.Color`, `s.Hex`, `s.RGBA`; transparent is `s.Transparent`; never build `s.Color{R: ...}` literals (they draw nothing) |

`s.Palette.X.Mix(...)` blends as black. Derive colors from the concrete theme
inside `themed`, defined in `controls.go`. It is one `s.Dynamic` binding that
reads `ui.Current().Theme()`, so a theme change restyles the element:

```go
b.Style(themed(func(t *ui.Theme) s.Attr {
	return s.Of(s.Background(t.Background.Mix(t.Text, .08)), s.Radius(t.Radius))
}))
```

Reading `ui.Current().Theme()`, `Preferences()` or a signal directly in the
constructor is reported by `Tester.Untracked`. Read it inside `themed`, a
function-valued property, `ui.Watch` or a handler; where one read at build
is right, wrap it in `ui.Untrack(func() T {...})` and say why (`Badge`'s
`rise`). `TouchMin()` and `fontDIPs()` read preferences: call them in
`themed`. The old `.Size(w, h)` is `s.Width(w), s.Height(h)`.

## State, callbacks, bound values

- State that changes is a signal made in the constructor
  (`ui.NewSignal`), read with `Get` in bindings and `Peek` in handlers,
  written in handlers.
- `x.Clicked()` is `.OnClick(fn)` on the returned element; `Changed()` is
  `.OnChange(fn)`; `Submitted()` is `.OnSubmit(fn)`. A component whose
  handle is not an element keeps its own handler methods (`TextControl`
  has `OnChange` and `OnSubmit`, which return `*TextControl`).
- A bound `*string`, `*bool`, `*float64` parameter becomes
  `*ui.Signal[string]`, `*ui.Signal[bool]`, `*ui.Signal[float64]`
  (`TextOptions.Editable` is a `*ui.Signal[string]`). Text a widget only
  shows is a string, or a `ui.StringValue` (string, func, signal, memo):
  `Badge` takes `~string | func() string | *ui.Signal[string] | *ui.Memo[string]`
  so a changing label morphs.
- `ui.Local(el, key, init)` is a signal or a variable captured by the
  constructor's closures. `fingerTrack` is such a captured struct.
- Changing structure is `ui.Show`, `ui.For` or `ui.Dynamic`/`ui.DynamicOn`,
  not an `if` in the body.
- A finger on a control is `fingerTrack.attach(e, axis, enabled, moved)`,
  which wires `OnTouch` and `OnScroll` once.

## Animation

`el.Transition(ui.ElementTransition{...})` is a style attribute:

```go
ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true, Colors: true})
```

With no property named it animates all that paints; `Position` and `Size`
only when named. `ui.Motion{Y: n}` Enter and Exit are `s.Enter(...)` and
`s.Exit(...)` styles. A label replaced when its content changes is
`ui.DynamicOn(key, func(k K) {...})` making an element with Enter and Exit
styles (`badge.go`): the old one plays its Exit while the new one enters.
Values animated from code are `ui.AnimateTo`, `ui.NewAnimated`.

## Popups and overlays

An overlay is ui's, with Onevra's look in its panel's `Style`. Open state is a
`*ui.Signal[bool]` the caller passes in. The build function runs each time it
opens, so it may read signals (`Peek`) and its elements go as it closes;
nothing needs to be called every frame:

```go
func Popover(anchor ui.Element, open *ui.Signal[bool], build func(panel ui.Element), place ...ui.Placement) {
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(s.Direction(s.Vertical), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			themed(func(t *ui.Theme) s.Attr { return s.Of(s.Padding(t.Space(4)), s.Radius(t.Radius*1.5)) }),
		).Material(glass.Glass{Tint: s.Palette.Background.Alpha(.92)})
		build(panel)
	}, place...)
}
```

- `ui.Popover`, `ui.SelectBase`, `ui.TooltipBase(anchor, text, fn)`,
  `ui.DialogBase` and `ui.ToastViewportBase` give the behaviour (placement,
  focus, Escape, outside press) and the accessible roles; style the `panel`
  they hand over. `Material` is an element method, not a style attribute.
  `ui.Popover`'s own look is merged under yours; a `Material` replaces its
  `Background`.
- Handlers replace per-frame results: `item.OnClick(fn)` for `Chosen()`,
  `trigger.OnChange(fn)` for `Changed()`, an `OnResult` option for a dialog's
  result. They run after the menu or dialog closed.
- A pointer moving onto an option or menu item moves the focus (the
  highlight) to it and it stays there when the pointer leaves, so style the
  highlight with `s.Focused`, not only `s.Hover`; the chosen option is
  `s.Checked`, which wins over both.
- State styles (`s.Hover`, `s.Focused`, `s.GroupHover`...) hold constants, so a
  look that depends on signals goes in an `s.Dynamic` that builds the state
  with the current numbers; `Element.Group()` lets children follow the
  parent's hover or focus (`toast.go`).
- Menus (`ContextMenu`, `MenuButton`) wrap ui's drawn `PopoverMenu`: their
  look is `m.Style`, `m.ItemStyle`. ui's menu cannot take a `Material` or its
  own highlight, so they have no glass.
- A modal layer built by hand is `ui.Show(open, func() { ui.Overlay(...) })`
  with `Modal()` on its backdrop and `OverlayShortcut(0, ui.KeyEscape, ...)`
  (`dialog.go`); `s.Enter` and `s.Exit` in a `ui.Animate` style animate it.
- A tip, popup or dialog is made when it shows, so a test reaches its panel
  from the build function (capture `DrawOver` bounds there) or finds its text.
- State that must be per window and outlive one build (the dialog drag strip
  height, the dialog nesting depth) is kept in a map keyed by `ui.Current()`,
  as `ui.Local` is gone (`dialog_host.go`).

## Tests

```go
tt := ui.NewTester(func() {
	ui.Current().SetTheme(theme.LightPalette())
	Button("OK", ButtonPrimary).OnClick(func() { clicked = true })
}, 300, 100)
```

| Old | New |
|---|---|
| width/height `int` | `float32` |
| `tt.Move(x, y)` | `tt.MoveTo(ui.Point{X: x, Y: y})` |
| `tt.Press(x, y)`, `tt.Release(x, y)` | `tt.Press(ui.Point{...}, 0)`, `tt.Release(ui.Point{...})` |
| hover feedback | move the pointer, read `tt.Image()` pixels (`RGBAAt`, `Pix`) |
| a widget toggled between frames | a signal made outside the view, `Set`, then `tt.Advance(time.Second)` |
| `ui.Text("x").Label("y")` with the same text as another node | `Find` returns the first match; order nodes so the one you need comes first |

Finish with `if u := tt.Untracked(); len(u) > 0 { t.Fatalf(...) }` where the
widget is meant to read nothing while building. Never wait on a clock:
`tt.Advance` moves it.

## Old to new, as met

| Old | New |
|---|---|
| `e.IsDisabled()` | gone: `s.Disabled(...)`, or `.Disabled(v)` on the element; a disabled ancestor reaches a `RichText` run's click but not its hover |
| `e.Hovered()`, `e.Pressed()` | `s.Hover(...)`, `s.Pressed(...)`, or `.OnHover(func(in bool))` |
| `.Padding(a, b)`, `.Radius(r)`, `.Background(c)`, `.TextColor(c)`, `.Border(w, c)`, `.Shadow(x, y, b, sp, c)`, `.Opacity(o)` | `s.Padding(a, b)`, `s.Radius(r)`, `s.Background(c)`, `s.TextColor(c)`, `s.BorderWidth(w), s.BorderColor(c)`, `s.Shadow(s.BoxShadow{X, Y, Blur, Spread, Color})`, `s.Opacity(o)` |
| `.SingleLine()`, `.Bold()`, `.FontSize(n)`, `.Shrink(0)`, `.AlignItems(a)`, `.Clip()` | `s.SingleLine(true)`, `s.FontWeight(s.Bold)`, `s.FontSize(n)`, `s.NoShrink(true)`, `s.Align(a)`, `s.Overflow(s.Clip)` |
| `RichText().Children(fn)` | `ui.RichText(fn)` |
| `Draw` reading hover/press to paint a face | a state style on the element |
| `c.Region()` | `c.Region().Get()` |
| `ui.InputEvent` scroll with `DX`, `DY` | `ui.ScrollEvent` in `.OnScroll(func(ev) bool)` |
| `e.Touches()` | `.OnTouch(func(ui.Touch))`; `Touch` has `StartX`, `StartY` |
| `Local(e, key, init)` for a fingerTrack | `var f fingerTrack` in the constructor, `f.attach(...)` |
