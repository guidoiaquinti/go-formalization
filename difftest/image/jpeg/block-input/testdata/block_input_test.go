package jpeg

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"testing"
)

func TestGoLeanJPEGBlockInput(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_BLOCK_INPUT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		W, H, X, Y, Seed, Subsample int
		A, B                        int32
		Want                        string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	plane := func(data block) string {
		var b [64]byte
		for i, v := range data {
			b[i] = byte(v)
		}
		return hex.EncodeToString(b[:])
	}
	colors := func(y, cb, cr block) string {
		var b [192]byte
		for i := range y {
			b[3*i], b[3*i+1], b[3*i+2] = byte(y[i]), byte(cb[i]), byte(cr[i])
		}
		return hex.EncodeToString(b[:])
	}
	for i, tc := range cases {
		sample := func(i int) byte { return byte(tc.Seed + 17*i) }
		bounds := image.Rect(3, 5, 3+tc.W, 5+tc.H)
		p := image.Pt(3+tc.X, 5+tc.Y)
		gray := image.NewGray(bounds)
		for j := range gray.Pix {
			gray.Pix[j] = sample(j)
		}
		var y block
		grayToY(gray, p, &y)
		grayText := plane(y)
		stride := 4*tc.W + 4
		rgba := &image.RGBA{Rect: bounds, Stride: stride, Pix: make([]byte, stride*tc.H)}
		for j := range rgba.Pix {
			rgba.Pix[j] = sample(j)
		}
		var cb, cr, referenceY, referenceCb, referenceCr block
		rgbaToYCbCr(rgba, p, &y, &cb, &cr)
		toYCbCr(rgba, p, &referenceY, &referenceCb, &referenceCr)
		if y != referenceY || cb != referenceCb || cr != referenceCr {
			t.Fatalf("case %d: RGBA fast and general paths differ", i)
		}
		rgbText := colors(y, cb, cr)
		ratio := image.YCbCrSubsampleRatio444
		if tc.Subsample == 1 {
			ratio = image.YCbCrSubsampleRatio420
		}
		ycbcr := image.NewYCbCr(bounds, ratio)
		copy(ycbcr.Y, gray.Pix)
		for j := range ycbcr.Cb {
			ycbcr.Cb[j], ycbcr.Cr[j] = sample(j+1), sample(j+2)
		}
		yCbCrToYCbCr(ycbcr, p, &y, &cb, &cr)
		chromaText := colors(y, cb, cr)
		var src [4]block
		for j := range src {
			for k := range src[j] {
				src[j][k] = int32(sample(64*j + k))
			}
		}
		scale(&y, &src)
		got := fmt.Sprintf("%d|%s|%s|%s|%s", div(tc.A, tc.B), grayText, rgbText, chromaText, plane(y))
		if got != tc.Want {
			t.Fatalf("case %d %+v: got %q; want %q", i, tc, got, tc.Want)
		}
	}
}
