package draw

import (
	"image"
	"testing"
)

func TestGoLeanReviewClip(t *testing.T) {
	dst := image.NewRGBA(image.Rect(3, 4, 8, 9))
	src := image.NewRGBA(image.Rect(10, 20, 13, 24))
	r, sp := image.Rect(2, 3, 8, 9), image.Pt(9, 19)
	clip(dst, &r, src, &sp, nil, nil)
	if r != image.Rect(3, 4, 6, 8) || sp != image.Pt(10, 20) {
		t.Fatalf("unmasked clip produced %v %v", r, sp)
	}
	r, sp = image.Rect(2, 3, 8, 9), image.Pt(9, 19)
	mask, mp := image.NewAlpha(image.Rect(30, 40, 32, 42)), image.Pt(29, 38)
	clip(dst, &r, src, &sp, mask, &mp)
	if r != image.Rect(3, 5, 5, 7) || sp != image.Pt(10, 21) || mp != image.Pt(30, 40) {
		t.Fatalf("masked clip produced %v %v %v", r, sp, mp)
	}
}
