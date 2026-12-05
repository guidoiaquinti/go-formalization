package jpeg

import (
	"bufio"
	"fmt"
	"image"
	"os"
	"testing"
)

func TestGoLeanJPEGRGBConversion(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_RGB_CONVERSION_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		var d decoder
		var w, h, y, vertical, seed int
		var want string
		if _, err := fmt.Sscan(scanner.Text(), &d.comp[0].h, &d.comp[1].h, &d.comp[2].h,
			&d.comp[0].v, &d.comp[1].v, &d.comp[2].v, &w, &h, &y, &vertical, &seed, &want); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		stride := w + 2
		plane := func(bias int) []byte {
			data := make([]byte, stride*h)
			for j := range data {
				data[j] = byte(seed + j*17 + bias)
			}
			return data
		}
		ratio := image.YCbCrSubsampleRatio444
		switch d.comp[0].h / d.comp[1].h {
		case 2:
			ratio = image.YCbCrSubsampleRatio422
		case 4:
			ratio = image.YCbCrSubsampleRatio411
		}
		if vertical == 2 {
			switch ratio {
			case image.YCbCrSubsampleRatio422:
				ratio = image.YCbCrSubsampleRatio420
			case image.YCbCrSubsampleRatio411:
				ratio = image.YCbCrSubsampleRatio410
			default:
				ratio = image.YCbCrSubsampleRatio440
			}
		}
		bounds := image.Rect(3, y, 3+w, y+h)
		d.img3 = &image.YCbCr{Y: plane(0), Cb: plane(51), Cr: plane(103),
			YStride: stride, CStride: stride, SubsampleRatio: ratio, Rect: bounds}
		img, err := d.convertToRGB()
		got := "unsupported"
		if err == nil {
			rgba, ok := img.(*image.RGBA)
			if !ok || rgba.Bounds() != bounds || rgba.Stride != 4*w {
				t.Fatalf("case %d: bad RGBA result: %T, bounds %v", i, img, img.Bounds())
			}
			got = fmt.Sprintf("rgba:%x", rgba.Pix)
		} else if err != errUnsupportedSubsamplingRatio || img != nil {
			t.Fatalf("case %d: unexpected result: %v %v", i, img, err)
		}
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, scanner.Text(), got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
