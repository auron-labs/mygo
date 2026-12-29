//go:build !mygo_noinspector && !ios && !android && !js

package flow_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/auron-labs/mygo/apptest/flow"
	"github.com/auron-labs/mygo/devices"
)

func TestFlowOnAPhone(t *testing.T) {
	for _, name := range []string{"MYGO_FLOW_DEVICE", "MYGO_FLOW_STATES", "MYGO_FLOW_ATTACH", "MYGO_FLOW_SCREEN", "MYGO_FLOW_OUTPUT"} {
		t.Setenv(name, "")
	}
	pixel, err := devices.Find("Pixel 9")
	if err != nil {
		t.Fatal(err)
	}
	bare, err := pixel.Screen()
	if err != nil {
		t.Fatal(err)
	}
	keyboard, err := pixel.Screen(devices.Keyboard)
	if err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	t.Run("walk", func(t *testing.T) {
		f := flow.Start(t, flow.Options{Device: pixel.Name, Dir: "testdata/app", Output: output})
		f.WaitText(fmt.Sprintf("phone true, safe %.0f %.0f", bare.Insets.Top, bare.Insets.Bottom))
		f.Type("Name", "Ada")
		f.WaitText("Hello, Ada")
		// The keyboard is up with the field.
		f.WaitText(fmt.Sprintf("safe %.0f %.0f", keyboard.Insets.Top, keyboard.Insets.Bottom))
		// The button is far down the page, and the keyboard over its end.
		f.Tap("Finish")
		f.WaitText("Finished")
		f.Screenshot("finished")
	})
	dir := filepath.Join(output, "pixel-9")
	index, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	const shot = "testflowonaphone-walk/01-finished.png"
	if !strings.Contains(string(index), shot) {
		t.Fatalf("the sheet does not show %s:\n%s", shot, index)
	}
	b, err := os.ReadFile(filepath.Join(dir, shot))
	if err != nil {
		t.Fatal(err)
	}
	c, err := png.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := int(bare.Width*pixel.Scale+0.5), int(bare.Height*pixel.Scale+0.5); c.Width != w || c.Height != h {
		t.Fatalf("screenshot is %dx%d, the phone's screen %dx%d", c.Width, c.Height, w, h)
	}
}
