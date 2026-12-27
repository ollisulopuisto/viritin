package server

import (
	"image"
	"image/color"
	"testing"
)

func BenchmarkScaleLogo(b *testing.B) {
	src := image.NewNRGBA(image.Rect(0, 0, 2000, 2000))
	for i := range src.Pix {
		src.Pix[i] = uint8(i * 7)
	}
	src.Set(0, 0, color.White)
	b.ReportAllocs()
	for b.Loop() {
		flatten(scale(src, 200, 200))
	}
}
