// Package camera shows what a phone's camera sees in a window's native UI, and
// takes photos, reads the QR codes and retail barcodes it sees and lights its
// torch: AVCaptureSession on iOS, CameraX on Android (with ZXing for the codes).
// For a photo in the system's own camera screen, use package imagepicker: it
// needs no permission.
//
//	cam, err := camera.New(win, camera.Options{})
//	...
//	ui.WebView(cam).Style(s.Width(s.Fill), s.Height(s.Fill)) // in the view; what it draws after shows over the preview
//	path, err := cam.TakePhoto(ctx)
//
// To scan a QR code, as an app imports a link or a key shown on another screen:
//
//	cam, err := camera.New(win, camera.Options{OnCode: func(code camera.Code) {
//		link = code.Text
//		win.Update(func() {})
//	}})
//
// To scan the barcodes on products' boxes, name their formats:
//
//	cam, err := camera.New(win, camera.Options{Formats: []camera.Format{camera.EAN13, camera.UPCA}, OnCode: ...})
//
// To read the QR codes in an image, a screenshot, a photo the user picked or
// one pasted, on phones and on macOS, with no camera:
//
//	codes, err := camera.ReadCodes(ctx, png)
//
// The preview shows under the content, as a web view does. On desktops and in
// browsers New reports errors.ErrUnsupported; so does ReadCodes on Windows,
// Linux and in browsers.
package camera

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/internal/surface"
)

const pluginID = "camera"

// Options are which camera shows, and what it reads.
type Options struct {
	// Front chooses the camera on the screen's side.
	Front bool
	// Formats are the kinds of code OnCode is told of. None means QR codes
	// only. Reading barcodes without QR codes, the camera zooms in as far as
	// a barcode needs to fill the view from where the lens focuses, which
	// TakePhoto's photos show too.
	Formats []Format
	// OnCode, when set, is called on the main thread with each code that
	// comes into the camera's view: once while it stays in view, as several
	// codes in view are told once each. A code read again after it was out of
	// view for a second is told again.
	OnCode func(Code)
}

// Format is a kind of code the camera reads.
type Format string

// The formats the camera reads.
const (
	QR    Format = "qr"
	EAN13 Format = "ean13"
	EAN8  Format = "ean8"
	// UPCA is UPC-A, 12 digits. With EAN13 too, an EAN-13 code starting with
	// 0 is told as the UPC-A code it also is.
	UPCA Format = "upca"
	UPCE Format = "upce"
)

// Code is a code the camera saw, or a QR code ReadCodes read.
type Code struct {
	// Text is what the code holds: a barcode's digits, its check digit last.
	Text string
	// Format is the code's kind.
	Format Format
}

// Camera is a preview of a camera, which takes photos. Show it with ui.WebView.
type Camera struct {
	view *mygo.PluginView
	off  func()
}

// New asks the user for the camera, the first time, and makes its preview in a
// window showing native UI.
func New(w *mygo.Window, o Options) (*Camera, error) {
	formats := o.Formats
	if len(formats) == 0 {
		formats = []Format{QR}
	}
	v, err := mygo.NewPluginView(w, "camera", map[string]any{"front": o.Front, "codes": o.OnCode != nil, "formats": formats})
	if err != nil {
		return nil, err
	}
	c := &Camera{view: v}
	if fn := o.OnCode; fn != nil {
		c.off = mygo.Native(pluginID).On("code", func(data []byte) {
			var e struct {
				ID     int64  `json:"id"`
				Text   string `json:"text"`
				Format Format `json:"format"`
			}
			if json.Unmarshal(data, &e) == nil && e.ID == int64(v.ID) {
				fn(Code{Text: e.Text, Format: e.Format})
			}
		})
	}
	return c, nil
}

// SurfaceWebView gives package ui the view to show.
func (c *Camera) SurfaceWebView(conn *surface.Conn) platform.WebView {
	return c.view.SurfaceWebView(conn)
}

// TakePhoto takes a photo and returns the path of its JPEG in the app's
// temporary directory.
func (c *Camera) TakePhoto(ctx context.Context) (string, error) {
	var r struct {
		Path string `json:"path"`
	}
	err := mygo.Native(pluginID).Call(ctx, "takePhoto", map[string]any{"id": c.view.ID}, &r)
	return r.Path, err
}

// SetTorch turns the camera's torch on or off. A camera without one, as the
// front camera or a simulator's, reports errors.ErrUnsupported.
func (c *Camera) SetTorch(on bool) error {
	err := mygo.Native(pluginID).Call(context.Background(), "setTorch", map[string]any{"id": c.view.ID, "on": on}, nil)
	if n, ok := errors.AsType[*mygo.NativeError](err); ok && n.Code == "Unsupported" {
		return errors.ErrUnsupported
	}
	return err
}

// Destroy stops the camera and takes its preview away.
func (c *Camera) Destroy() {
	if c.off != nil {
		c.off()
	}
	go mygo.Native(pluginID).Call(context.Background(), "dispose", map[string]any{"id": c.view.ID}, nil)
	c.view.Destroy()
}
