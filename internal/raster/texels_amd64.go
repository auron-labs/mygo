//go:build !amd64.v3

package raster

// texelsAssembly tells that blendTexels takes a pixel's channels at once,
// which beats keeping a source row's horizontal pass for the next row. From
// GOAMD64=v3 on the compiler fuses the multiplications and additions of the
// Go code, which rounds otherwise than the assembly.
var texelsAssembly = true

//go:noescape
func blendTexelsSSE(dst, top, bottom *byte, cols *imageColumn, n int, wy, cov float32)

func blendTexels(dst, top, bottom []byte, cols []imageColumn, wy, cov float32) {
	if len(cols) == 0 {
		return
	}
	if !texelsAssembly {
		blendTexelsGo(dst, top, bottom, cols, wy, cov)
		return
	}
	_ = dst[4*len(cols)-1]
	blendTexelsSSE(&dst[0], &top[0], &bottom[0], &cols[0], len(cols), wy, cov)
}
