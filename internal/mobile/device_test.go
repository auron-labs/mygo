package mobile

import (
	"testing"

	"github.com/auron-labs/mygo/internal/mobile/wire"
)

func TestIOSModelName(t *testing.T) {
	for _, c := range []struct {
		id, want string
	}{
		{"iPhone11,2", "iPhone XS"},
		{"iPhone11,6", "iPhone XS Max"},
		{"iPhone12,8", "iPhone SE (2nd generation)"},
		{"iPhone17,1", "iPhone 16 Pro"},
		{"iPhone17,5", "iPhone 16e"},
		{"iPhone18,4", "iPhone Air"},
		{"iPhone18,5", "iPhone 17e"},
		{"iPhone19,2", "iPhone 18 Pro"},
		{"iPhone19,3", "iPhone 18 Pro Max"},
		{"iPhone19,4", "iPhone Duo"},
		{"iPhone19,7", "iPhone 18 Pro Max"},
		{"iPad7,1", "iPad Pro (12.9-inch) (2nd generation)"},
		{"iPad14,1", "iPad mini (6th generation)"},
		{"iPad14,8", "iPad Air 11-inch (M2)"},
		{"iPad16,3", "iPad Pro 11-inch (M4)"},
		{"iPad16,8", "iPad Air 11-inch (M4)"},
		{"iPad16,10", "iPad Air 13-inch (M4)"},
		{"iPad17,4", "iPad Pro 13-inch (M5)"},
		// A newer device falls back to its family, never the identifier.
		{"iPhone19,1", "iPhone"},
		{"iPad99,1", "iPad"},
		{"iPod9,1", "iPod"},
		{"arm64", ""},
		{"", ""},
	} {
		if got := iosModelName(c.id); got != c.want {
			t.Errorf("iosModelName(%q) = %q, want %q", c.id, got, c.want)
		}
	}
}

func TestAndroidModelName(t *testing.T) {
	for _, c := range []struct {
		manufacturer, model, want string
	}{
		{"Google", "Pixel 9", "Pixel 9"},
		{"google", "Pixel 9a", "Pixel 9a"},
		{"samsung", "SM-S921B", "Samsung SM-S921B"},
		{"samsung", "Samsung Galaxy S24", "Samsung Galaxy S24"},
		{"OnePlus", "ONEPLUS A6003", "ONEPLUS A6003"},
		{"motorola", "moto g84 5G", "Motorola moto g84 5G"},
		{"Xiaomi", "Xiaomi 14", "Xiaomi 14"},
		{"", "Pixel 9", "Pixel 9"},
		{"Google", "", ""},
		{"samsung", "", ""},
	} {
		if got := androidModelName(c.manufacturer, c.model); got != c.want {
			t.Errorf("androidModelName(%q, %q) = %q, want %q", c.manufacturer, c.model, got, c.want)
		}
	}
}

func TestDeviceInfo(t *testing.T) {
	b, h := startBackend(t)
	h.mu.Lock()
	h.answer = func(op uint64, r *wire.Reader) []byte {
		if op != wire.CallDeviceInfo {
			return nil
		}
		var w wire.Writer
		w.String("iPhone17,1")
		w.String("Apple")
		w.String("Jane's iPhone")
		return w.Buf
	}
	h.mu.Unlock()
	var model, name string
	onMain(b, func() {
		model = b.DeviceModel()
		name = b.DeviceName()
	})
	if model != "iPhone 16 Pro" || name != "Jane's iPhone" {
		t.Errorf("DeviceInfo = %q, %q; want %q, %q", model, name, "iPhone 16 Pro", "Jane's iPhone")
	}
}
