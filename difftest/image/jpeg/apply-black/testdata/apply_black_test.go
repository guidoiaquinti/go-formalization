package jpeg

import (
	"bufio"
	"fmt"
	"image"
	"os"
	"testing"
)

func TestGoLeanJPEGApplyBlack(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_APPLY_BLACK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	ratios := map[[2]int]image.YCbCrSubsampleRatio{
		{1, 1}: image.YCbCrSubsampleRatio444, {2, 1}: image.YCbCrSubsampleRatio422,
		{2, 2}: image.YCbCrSubsampleRatio420, {1, 2}: image.YCbCrSubsampleRatio440,
		{4, 1}: image.YCbCrSubsampleRatio411, {4, 2}: image.YCbCrSubsampleRatio410,
	}
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		var d decoder
		var valid, w, h, ox, oy, hd, vd, flags, seed int
		var want string
		if _, err := fmt.Sscan(scanner.Text(), &valid, &d.adobeTransform,
			&w, &h, &ox, &oy, &hd, &vd, &flags, &seed, &want); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		d.adobeTransformValid = valid == 1
		for c := range 4 {
			d.comp[c].h, d.comp[c].v = 2, 2
			if c > 0 && flags&(1<<(c-1)) != 0 {
				d.comp[c].h = 1
			}
		}
		plane := func(channel int) []byte {
			data := make([]byte, (w+channel+1)*h)
			for j := range data {
				data[j] = byte(seed + j*17 + channel*51)
			}
			return data
		}
		bounds := image.Rect(ox, oy, ox+w, oy+h)
		d.img3 = &image.YCbCr{Y: plane(0), Cb: plane(1), Cr: plane(2),
			YStride: w + 1, CStride: w + 2, SubsampleRatio: ratios[[2]int{hd, vd}], Rect: bounds}
		d.blackPix, d.blackStride = plane(3), w+4
		img, err := d.applyBlack()
		got := "unsupported"
		if err == nil {
			cmyk, ok := img.(*image.CMYK)
			if !ok || cmyk.Bounds() != bounds || cmyk.Stride != 4*w {
				t.Fatalf("case %d: bad CMYK layout: %v", i, img)
			}
			got = fmt.Sprintf("cmyk:%x", cmyk.Pix)
		} else if err != UnsupportedError("unknown color model: 4-component JPEG doesn't have Adobe APP14 metadata") || img != nil {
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
