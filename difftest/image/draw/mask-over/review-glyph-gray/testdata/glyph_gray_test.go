package draw

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestGoLeanReviewGlyphGray(t *testing.T) {
	r := image.Rect(11, 21, 12, 23)
	sp := image.Pt(10, 20)
	mp := image.Pt(31, 41)
	dstBounds := image.Rect(10, 20, 13, 23)
	gray := &image.Gray{Pix: bytes.Repeat([]byte{27}, 15), Stride: 5, Rect: dstBounds}
	gray.Pix[0], gray.Pix[5] = 192, 64
	mask := &image.Alpha{Pix: bytes.Repeat([]byte{63}, 18), Stride: 6, Rect: image.Rect(30, 40, 33, 43)}
	mask.Pix[7], mask.Pix[13] = 0, 128
	sourceBefore, maskBefore := bytes.Clone(gray.Pix), bytes.Clone(mask.Pix)
	initial := bytes.Repeat([]byte{0, 0, 255, 255, 0, 0, 255, 255, 0, 0, 255, 255, 77, 77, 77}, 3)
	for _, glyph := range []bool{false, true} {
		dst := &image.RGBA{Pix: bytes.Clone(initial), Stride: 15, Rect: dstBounds}
		want := bytes.Clone(initial)
		if glyph {
			drawGlyphOver(dst, r, image.NewUniform(color.RGBA64{R: 32768, A: 32768}), mask, mp)
			copy(want[34:38], []byte{64, 0, 191, 255})
		} else {
			drawGrayMaskOver(dst, r, gray, sp, mask, mp)
			copy(want[34:38], []byte{32, 32, 159, 255})
		}
		if !bytes.Equal(dst.Pix, want) || !bytes.Equal(gray.Pix, sourceBefore) || !bytes.Equal(mask.Pix, maskBefore) {
			t.Fatalf("glyph=%t: destination %v, want %v; gray=%v mask=%v", glyph, dst.Pix, want, gray.Pix, mask.Pix)
		}
	}
}
