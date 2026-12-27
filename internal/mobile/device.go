package mobile

import (
	"encoding/base64"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/auron-labs/mygo/internal/mobile/wire"
	"github.com/auron-labs/mygo/internal/platform"
)

// What phones and tablets have that desktops don't (platform.DeviceBackend).

func (b *Backend) Haptic(kind string) { b.call(&wire.Haptic{Kind: kind}, nil) }

func (b *Backend) SetSystemBars(style string, hidden bool) {
	b.call(&wire.SetSystemBars{Style: style, Hidden: hidden}, nil)
}

func (b *Backend) SetOrientations(mask uint32) { b.call(&wire.SetOrientations{Mask: int(mask)}, nil) }

func (b *Backend) Share(s platform.ShareRequest, done func(error)) {
	req := b.request(func(r wire.Reader) {
		var e wire.ShareResultEvent
		e.Decode(&r)
		done(errorOf(e.Error))
	})
	b.call(&wire.Share{Req: req, Text: s.Text, URL: s.URL, Paths: s.Paths, X: s.X, Y: s.Y}, nil)
}

func (b *Backend) SaveFile(path, name string, done func(string, error)) {
	req := b.request(func(r wire.Reader) {
		var e wire.FilesResultEvent
		e.Decode(&r)
		saved := ""
		if len(e.Paths) > 0 {
			saved = e.Paths[0]
		}
		done(saved, errorOf(e.Error))
	})
	b.call(&wire.SaveFile{Req: req, Path: path, Name: name}, nil)
}

func (b *Backend) Battery() platform.BatteryStatus {
	var r wire.BatteryReply
	b.call(&wire.Battery{}, &r)
	return platform.BatteryStatus{Level: r.Level, Charging: r.Charging, LowPower: r.LowPower}
}

func (b *Backend) DeviceModel() string {
	var r wire.DeviceInfoReply
	b.call(&wire.DeviceInfo{}, &r)
	if runtime.GOOS == "android" {
		return androidModelName(r.Manufacturer, r.Model)
	}
	return iosModelName(r.Model)
}

func (b *Backend) DeviceName() string {
	var r wire.DeviceInfoReply
	b.call(&wire.DeviceInfo{}, &r)
	return r.Name
}

// iosModelName turns an iOS hardware identifier, as utsname.machine gives it,
// into the device's marketing name. Only devices that run iOS 17, the default
// minimum, are listed; an unknown identifier (a newer device) falls back to
// its family, never the raw identifier.
func iosModelName(identifier string) string {
	switch identifier {
	case "iPhone11,2":
		return "iPhone XS"
	case "iPhone11,4", "iPhone11,6":
		return "iPhone XS Max"
	case "iPhone11,8":
		return "iPhone XR"
	case "iPhone12,1":
		return "iPhone 11"
	case "iPhone12,3":
		return "iPhone 11 Pro"
	case "iPhone12,5":
		return "iPhone 11 Pro Max"
	case "iPhone12,8":
		return "iPhone SE (2nd generation)"
	case "iPhone13,1":
		return "iPhone 12 mini"
	case "iPhone13,2":
		return "iPhone 12"
	case "iPhone13,3":
		return "iPhone 12 Pro"
	case "iPhone13,4":
		return "iPhone 12 Pro Max"
	case "iPhone14,2":
		return "iPhone 13 Pro"
	case "iPhone14,3":
		return "iPhone 13 Pro Max"
	case "iPhone14,4":
		return "iPhone 13 mini"
	case "iPhone14,5":
		return "iPhone 13"
	case "iPhone14,6":
		return "iPhone SE (3rd generation)"
	case "iPhone14,7":
		return "iPhone 14"
	case "iPhone14,8":
		return "iPhone 14 Plus"
	case "iPhone15,2":
		return "iPhone 14 Pro"
	case "iPhone15,3":
		return "iPhone 14 Pro Max"
	case "iPhone15,4":
		return "iPhone 15"
	case "iPhone15,5":
		return "iPhone 15 Plus"
	case "iPhone16,1":
		return "iPhone 15 Pro"
	case "iPhone16,2":
		return "iPhone 15 Pro Max"
	case "iPhone17,1":
		return "iPhone 16 Pro"
	case "iPhone17,2":
		return "iPhone 16 Pro Max"
	case "iPhone17,3":
		return "iPhone 16"
	case "iPhone17,4":
		return "iPhone 16 Plus"
	case "iPhone17,5":
		return "iPhone 16e"
	case "iPhone18,1":
		return "iPhone 17 Pro"
	case "iPhone18,2":
		return "iPhone 17 Pro Max"
	case "iPhone18,3":
		return "iPhone 17"
	case "iPhone18,4":
		return "iPhone Air"
	case "iPhone18,5":
		return "iPhone 17e"
	case "iPhone19,2":
		return "iPhone 18 Pro"
	case "iPhone19,3", "iPhone19,7":
		return "iPhone 18 Pro Max"
	case "iPhone19,4":
		return "iPhone Duo"

	case "iPad7,1", "iPad7,2":
		return "iPad Pro (12.9-inch) (2nd generation)"
	case "iPad7,3", "iPad7,4":
		return "iPad Pro (10.5-inch)"
	case "iPad7,5", "iPad7,6":
		return "iPad (6th generation)"
	case "iPad7,11", "iPad7,12":
		return "iPad (7th generation)"
	case "iPad8,1", "iPad8,2", "iPad8,3", "iPad8,4":
		return "iPad Pro (11-inch)"
	case "iPad8,5", "iPad8,6", "iPad8,7", "iPad8,8":
		return "iPad Pro (12.9-inch) (3rd generation)"
	case "iPad8,9", "iPad8,10":
		return "iPad Pro (11-inch) (2nd generation)"
	case "iPad8,11", "iPad8,12":
		return "iPad Pro (12.9-inch) (4th generation)"
	case "iPad11,1", "iPad11,2":
		return "iPad mini (5th generation)"
	case "iPad11,3", "iPad11,4":
		return "iPad Air (3rd generation)"
	case "iPad11,6", "iPad11,7":
		return "iPad (8th generation)"
	case "iPad12,1", "iPad12,2":
		return "iPad (9th generation)"
	case "iPad13,1", "iPad13,2":
		return "iPad Air (4th generation)"
	case "iPad13,4", "iPad13,5", "iPad13,6", "iPad13,7":
		return "iPad Pro (11-inch) (3rd generation)"
	case "iPad13,8", "iPad13,9", "iPad13,10", "iPad13,11":
		return "iPad Pro (12.9-inch) (5th generation)"
	case "iPad13,16", "iPad13,17":
		return "iPad Air (5th generation)"
	case "iPad13,18", "iPad13,19":
		return "iPad (10th generation)"
	case "iPad14,1", "iPad14,2":
		return "iPad mini (6th generation)"
	case "iPad14,3", "iPad14,4":
		return "iPad Pro (11-inch) (4th generation)"
	case "iPad14,5", "iPad14,6":
		return "iPad Pro (12.9-inch) (6th generation)"
	case "iPad14,8", "iPad14,9":
		return "iPad Air 11-inch (M2)"
	case "iPad14,10", "iPad14,11":
		return "iPad Air 13-inch (M2)"
	case "iPad15,3", "iPad15,4":
		return "iPad Air 11-inch (M3)"
	case "iPad15,5", "iPad15,6":
		return "iPad Air 13-inch (M3)"
	case "iPad15,7", "iPad15,8":
		return "iPad (A16)"
	case "iPad16,1", "iPad16,2":
		return "iPad mini (A17 Pro)"
	case "iPad16,3", "iPad16,4":
		return "iPad Pro 11-inch (M4)"
	case "iPad16,5", "iPad16,6":
		return "iPad Pro 13-inch (M4)"
	case "iPad16,8", "iPad16,9":
		return "iPad Air 11-inch (M4)"
	case "iPad16,10", "iPad16,11":
		return "iPad Air 13-inch (M4)"
	case "iPad17,1", "iPad17,2":
		return "iPad Pro 11-inch (M5)"
	case "iPad17,3", "iPad17,4":
		return "iPad Pro 13-inch (M5)"
	}
	switch {
	case strings.HasPrefix(identifier, "iPhone"):
		return "iPhone"
	case strings.HasPrefix(identifier, "iPad"):
		return "iPad"
	case strings.HasPrefix(identifier, "iPod"):
		return "iPod"
	}
	return ""
}

// androidModelName formats Android's Build.MANUFACTURER and Build.MODEL.
// Android has no public marketing name: Google's models are already names
// such as "Pixel 9", and makers that put their name in the model need no
// prefix, while others (Samsung, for one) report a code such as "SM-S921B"
// that shows best as "Samsung SM-S921B".
func androidModelName(manufacturer, model string) string {
	if model == "" {
		return ""
	}
	if manufacturer == "" || strings.EqualFold(manufacturer, "google") {
		return model
	}
	if strings.HasPrefix(strings.ToLower(model), strings.ToLower(manufacturer)) {
		return model
	}
	return capitalize(manufacturer) + " " + model
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func (b *Backend) SetBarItems(pw platform.Window, items []platform.BarItem) {
	w, ok := pw.(*window)
	if !ok {
		return
	}
	w.barItems = items
	m := wire.SetBarItems{ID: w.id}
	for _, it := range items {
		m.Titles = append(m.Titles, it.Title)
		m.Symbols = append(m.Symbols, it.Symbol)
		m.Icons = append(m.Icons, base64.StdEncoding.EncodeToString(it.Icon))
	}
	b.call(&m, nil)
}

func (b *Backend) IsTV() bool { return b.appInfo().TV }

func (b *Backend) PluginCall(plugin, method string, args []byte, done func([]byte, error)) {
	req := b.request(func(r wire.Reader) {
		var e wire.PluginResultEvent
		e.Decode(&r)
		if e.Error != "" || e.Code != "" {
			done(nil, &platform.PluginError{Code: e.Code, Message: e.Error})
			return
		}
		done([]byte(e.Result), nil)
	})
	b.call(&wire.PluginCall{Req: req, Plugin: plugin, Method: method, Args: string(args)}, nil)
}

func (b *Backend) OnPluginEvent(fn func(plugin, name string, data []byte)) { b.pluginEvents = fn }

// StartedHidden reports whether the system started the app for something in the
// background, and it hasn't shown yet.
func (b *Backend) StartedHidden() bool { return b.startedHidden }

// WasEndedBySystem reports whether this launch follows the system ending the
// app, rather than the user.
func (b *Backend) WasEndedBySystem() bool { return b.appInfo().Restoring }
