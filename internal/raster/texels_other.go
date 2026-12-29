//go:build !amd64 || amd64.v3

package raster

var texelsAssembly = false

func blendTexels(dst, top, bottom []byte, cols []imageColumn, wy, cov float32) {
	blendTexelsGo(dst, top, bottom, cols, wy, cov)
}
