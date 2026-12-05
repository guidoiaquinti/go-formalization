package draw

import (
	"bytes"
	"image"
	"testing"
)

func TestGoLeanReviewCMYKGray(t *testing.T) {
	r := image.Rect(11, 21, 12, 23)
	sp := image.Pt(31, 41)
	dstBounds := image.Rect(10, 20, 13, 23)
	srcBounds := image.Rect(30, 40, 33, 43)
	newDst := func() *image.RGBA {
		return &image.RGBA{Pix: bytes.Repeat([]byte{77}, 45), Stride: 15, Rect: dstBounds}
	}
	assertPixels := func(dst *image.RGBA, row1, row2 []byte) {
		t.Helper()
		want := bytes.Repeat([]byte{77}, 45)
		copy(want[19:23], row1)
		copy(want[34:38], row2)
		if !bytes.Equal(dst.Pix, want) {
			t.Fatalf("got destination %v, want %v", dst.Pix, want)
		}
	}
	gray := &image.Gray{Pix: bytes.Repeat([]byte{13}, 15), Stride: 5, Rect: srcBounds}
	gray.Pix[6], gray.Pix[11] = 45, 193
	dst := newDst()
	drawGray(dst, r, gray, sp)
	assertPixels(dst, []byte{45, 45, 45, 255}, []byte{193, 193, 193, 255})

	cmyk := &image.CMYK{Pix: bytes.Repeat([]byte{17}, 51), Stride: 17, Rect: srcBounds}
	copy(cmyk.Pix[21:25], []byte{255, 0, 0, 128})
	copy(cmyk.Pix[38:42], []byte{0, 255, 255, 0})
	dst = newDst()
	drawCMYK(dst, r, cmyk, sp)
	assertPixels(dst, []byte{0, 127, 127, 255}, []byte{255, 0, 0, 255})
}
