package draw

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func TestGoLeanReviewMaskedOver(t *testing.T) {
	overlap := image.NewRGBA(image.Rect(0, 0, 3, 1))
	copy(overlap.Pix, []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255})
	mask := image.NewAlpha(image.Rect(0, 0, 2, 1))
	copy(mask.Pix, []byte{255, 255})
	drawRGBAMaskOver(overlap, image.Rect(1, 0, 3, 1), overlap, image.Point{}, mask, image.Point{})
	wantOverlap := []byte{255, 0, 0, 255, 255, 0, 0, 255, 0, 255, 0, 255}
	if !bytes.Equal(overlap.Pix, wantOverlap) {
		t.Fatalf("rightward overlap = %v, want %v", overlap.Pix, wantOverlap)
	}

	src := image.NewRGBA64(image.Rect(6, 8, 7, 9))
	src.SetRGBA64(6, 8, color.RGBA64{R: 65535, A: 65535})
	dst := image.NewRGBA(image.Rect(-2, 4, -1, 5))
	copy(dst.Pix, []byte{0, 0, 255, 255})
	half := image.NewAlpha(image.Rect(9, 7, 10, 8))
	half.Pix[0] = 128
	drawRGBA64ImageMaskOver(dst, dst.Rect, src, src.Rect.Min, half, half.Rect.Min)
	if want := []byte{128, 0, 127, 255}; !bytes.Equal(dst.Pix, want) {
		t.Fatalf("partial mask produced %v, want %v", dst.Pix, want)
	}
}
