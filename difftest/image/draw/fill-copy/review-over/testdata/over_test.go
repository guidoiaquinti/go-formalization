package draw

import (
	"bytes"
	"image"
	"testing"
)

func TestGoLeanReviewFillCopyOver(t *testing.T) {
	backing := []byte{0, 0, 255, 255, 9, 8, 7, 6, 0, 0, 255, 255}
	fill := &image.RGBA{Pix: backing, Stride: 8, Rect: image.Rect(2, 4, 3, 6)}
	drawFillOver(fill, fill.Rect, 32768, 0, 0, 32768)
	wantFill := []byte{128, 0, 127, 255, 9, 8, 7, 6, 128, 0, 127, 255}
	if !bytes.Equal(backing, wantFill) {
		t.Fatalf("two-row fill result %v, want %v", backing, wantFill)
	}

	overlap := image.NewRGBA(image.Rect(0, 0, 3, 1))
	copy(overlap.Pix, []byte{255, 0, 0, 255, 0, 255, 0, 255, 0, 0, 255, 255})
	drawCopyOver(overlap, image.Rect(1, 0, 3, 1), overlap, image.Point{})
	wantCopy := []byte{255, 0, 0, 255, 255, 0, 0, 255, 0, 255, 0, 255}
	if !bytes.Equal(overlap.Pix, wantCopy) {
		t.Fatalf("overlapping copy result %v, want %v", overlap.Pix, wantCopy)
	}
}
