package draw

import (
	"bytes"
	"image"
	"testing"
)

func TestGoLeanReviewNRGBAConversion(t *testing.T) {
	r := image.Rect(11, 21, 12, 23)
	sp := image.Pt(31, 41)
	dstBounds := image.Rect(10, 20, 13, 23)
	src := &image.NRGBA{Pix: bytes.Repeat([]byte{17}, 51), Stride: 17, Rect: image.Rect(30, 40, 33, 43)}
	copy(src.Pix[21:25], []byte{200, 100, 50, 128})
	copy(src.Pix[38:42], []byte{5, 160, 250, 255})
	sourceBefore := bytes.Clone(src.Pix)
	for _, over := range []bool{false, true} {
		dst := &image.RGBA{Pix: bytes.Repeat([]byte{77}, 45), Stride: 15, Rect: dstBounds}
		want := bytes.Clone(dst.Pix)
		if over {
			drawNRGBAOver(dst, r, src, sp)
			copy(want[19:23], []byte{139, 88, 63, 166})
		} else {
			drawNRGBASrc(dst, r, src, sp)
			copy(want[19:23], []byte{100, 50, 25, 128})
		}
		copy(want[34:38], []byte{5, 160, 250, 255})
		if !bytes.Equal(dst.Pix, want) || !bytes.Equal(src.Pix, sourceBefore) {
			t.Fatalf("over=%t: got destination %v, want %v; source %v", over, dst.Pix, want, src.Pix)
		}
	}
}
