package draw

import (
	"bytes"
	"image"
	"testing"
)

func TestGoLeanReviewFillCopySrc(t *testing.T) {
	storage := []byte{1, 2, 70, 3, 4, 71, 5, 6, 72}
	drawCopySrc(storage[3:], 3, image.Rect(0, 1, 2, 3), storage, 3, image.Point{}, 2)
	wantCopy := []byte{1, 2, 70, 1, 2, 71, 3, 4, 72}
	if !bytes.Equal(storage, wantCopy) {
		t.Fatalf("downward overlapping copy got %v, want %v", storage, wantCopy)
	}
	r := image.Rect(1, 1, 3, 3)
	dst := &image.RGBA{Pix: bytes.Repeat([]byte{77}, 60), Stride: 15, Rect: image.Rect(0, 0, 3, 4)}
	drawFillSrc(dst, r, 255, 256, 32768, 65535)
	wantFill := bytes.Repeat([]byte{77}, 60)
	firstRow := []byte{0, 1, 128, 255, 0, 1, 128, 255}
	copy(wantFill[19:27], firstRow)
	copy(wantFill[34:42], firstRow)
	if !bytes.Equal(dst.Pix, wantFill) {
		t.Fatalf("two-row fill got %v, want %v", dst.Pix, wantFill)
	}
}
