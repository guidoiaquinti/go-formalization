package imageutil

import (
	"bytes"
	"image"
	"testing"
)

func TestGoLeanDrawYCbCrReview(t *testing.T) {
	area := image.Rect(11, 20, 12, 21)
	origin := image.Pt(-2, 8)
	src := &image.YCbCr{
		Rect: image.Rect(-3, 8, 0, 9), YStride: 3, CStride: 3,
		Y: []byte{10, 90, 160}, Cb: []byte{128, 128, 128}, Cr: []byte{128, 128, 128},
	}
	type draw func(*image.RGBA, image.Rectangle, *image.YCbCr, image.Point) bool
	check := func(call draw, ratio image.YCbCrSubsampleRatio, supported bool) bool {
		src.SubsampleRatio = ratio
		dst := &image.RGBA{Rect: image.Rect(10, 20, 13, 21), Stride: 15,
			Pix: bytes.Repeat([]byte{23}, 15)}
		want := bytes.Clone(dst.Pix)
		if supported {
			copy(want[4:8], []byte{90, 90, 90, 255})
		}
		return call(dst, area, src, origin) == supported && bytes.Equal(dst.Pix, want)
	}
	if !check(DrawYCbCr, image.YCbCrSubsampleRatio444, true) ||
		!check(DrawYCbCr, image.YCbCrSubsampleRatio411, false) {
		t.Fatal("translation, output opacity, padding or unsupported-ratio behavior differs")
	}
	if check(func(dst *image.RGBA, r image.Rectangle, src *image.YCbCr, _ image.Point) bool {
		return DrawYCbCr(dst, r, src, src.Rect.Min)
	}, image.YCbCrSubsampleRatio444, true) {
		t.Fatal("control accepted drawing from the source minimum instead of the supplied origin")
	}
}
