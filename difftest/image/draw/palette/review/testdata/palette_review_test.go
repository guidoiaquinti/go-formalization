package draw

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestGoLeanReviewPalette(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	src := image.NewRGBA64(image.Rect(0, 0, 2, 1))
	for x := range 2 {
		src.SetRGBA64(x, 0, color.RGBA64{R: 30000, G: 30000, B: 30000, A: 65535})
	}

	r := image.Rect(0, 0, 2, 1)
	dst := image.NewPaletted(r, palette)
	drawPaletted(dst, r, src, image.Point{}, false)
	if !bytes.Equal(dst.Pix, []byte{0, 0}) {
		t.Fatalf("without diffusion = %v, want [0 0]", dst.Pix)
	}
	drawPaletted(dst, r, src, image.Point{}, true)
	if !bytes.Equal(dst.Pix, []byte{0, 1}) {
		t.Fatalf("with diffusion = %v, want [0 1]", dst.Pix)
	}

	padded := image.NewPaletted(image.Rect(0, 0, 4, 1), palette)
	for i := range padded.Pix {
		padded.Pix[i] = 1
	}
	// The requested width exceeds the source. Clipping still leaves both
	// gray pixels available and preserves the surrounding destination.
	(floydSteinberg{}).Draw(padded, image.Rect(1, 0, 4, 1), src, image.Point{})
	if !bytes.Equal(padded.Pix, []byte{1, 0, 1, 1}) {
		t.Fatalf("clipped Floyd-Steinberg = %v, want [1 0 1 1]", padded.Pix)
	}

	tie := image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black, color.Black})
	tie.Pix[0] = 1
	drawPaletted(tie, tie.Rect, image.NewUniform(color.Black), image.Point{}, false)
	if tie.Pix[0] != 0 {
		t.Fatalf("duplicate palette color picked index %d, want first index", tie.Pix[0])
	}
}
