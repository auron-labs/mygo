package raster

import (
	"fmt"
	"image"
	"testing"

	"github.com/auron-labs/mygo/internal/scene"
)

// BenchmarkScaledImage draws a photo, opaque and translucent, on one core,
// shrunk and enlarged.
func BenchmarkScaledImage(b *testing.B) {
	const w, h = 512, 384
	img := imagePixelsFixture(1024, 768)
	translucent := imagePixelsFixture(1024, 768)
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	for _, scale := range []float32{1.4, 0.7, 0.3} {
		for i, img := range []*scene.Image{img, translucent} {
			b.Run(fmt.Sprintf("%v/%s", scale, []string{"opaque", "translucent"}[i]), func(b *testing.B) {
				op := scene.Op{Kind: scene.OpImage, Image: img, Rect: scene.Rect{W: w, H: h}, Src: scene.Rect{X: 3, Y: 2, W: w * scale, H: h * scale}}
				r := renderer{dst: NewImage(w, h), area: image.Rect(0, 0, w, h)}
				r.updateBounds()
				for b.Loop() {
					r.image(&op)
				}
			})
		}
	}
}

func BenchmarkImageRGBA(b *testing.B) {
	img := NewImage(1920, 1080)
	b.SetBytes(int64(len(img.Pix)))
	for b.Loop() {
		img.RGBA()
	}
}
