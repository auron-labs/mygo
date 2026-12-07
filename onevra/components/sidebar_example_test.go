package components_test

import (
	"fmt"

	"github.com/auron-labs/mygo/onevra/components"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func ExampleSidebarItemWithLeading() {
	// The application owns what the mark represents; the slot can compose
	// text, images and status decorations without a new component variant.
	mark := func(size float32) {
		ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Radius(size*.2), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.
			Accent)).Children(func() {
			components.Text("A").Style(s.FontSize(size*.6), s.TextColor(s.Palette.AccentText))
		})
	}
	state := components.SettingsState{}
	tester := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			components.SidebarItemWithLeading("Workspace", true, mark)
			components.Settings(&state, []components.SettingsCategory{{
				ID: "workspace", Title: "Workspace settings", Leading: mark,
			}}, components.SettingsOptions{})
		})
	}, 800, 500)
	fmt.Println(tester.HasText("A"))
	// Output: true
}
