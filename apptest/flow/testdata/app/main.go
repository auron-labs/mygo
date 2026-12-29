// Command app is the app the flow package's test drives.
package main

import (
	"fmt"
	"log"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/devices/formfactor"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func main() {
	name, done := ui.NewSignal(""), ui.NewSignal(false)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Flow", Width: 640, Height: 640, Content: ui.View(func() {
			safe := ui.Current().SafeArea()
			ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
					ui.Text(func() string {
						in := safe.Get()
						return fmt.Sprintf("phone %v, safe %.0f %.0f", formfactor.Phone(), in.Top, in.Bottom)
					})
					ui.TextInput(name).Label("Name")
					ui.Show(func() bool { return name.Get() != "" }, func() {
						ui.Text(func() string { return "Hello, " + name.Get() })
					})
					ui.Box().Style(style.Height(1200))
					ui.Button("Finish").OnClick(func() { done.Set(true) })
					ui.Show(done.Get, func() { ui.Text("Finished") })
				})
			})
		})})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
