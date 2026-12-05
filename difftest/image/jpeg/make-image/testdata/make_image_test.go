package jpeg

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanJPEGMakeImage(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_MAKE_IMAGE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, want, ok := strings.Cut(scanner.Text(), "|")
		if !ok {
			t.Fatalf("case %d: missing layout", i)
		}
		var d decoder
		var x, y int
		if _, err := fmt.Sscan(input, &d.nComp, &d.width, &d.height, &x, &y, &d.maxH, &d.maxV,
			&d.comp[0].h, &d.comp[0].v, &d.comp[1].h, &d.comp[1].v,
			&d.comp[2].h, &d.comp[2].v, &d.comp[3].h, &d.comp[3].v); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		d.makeImg(x, y)
		var w, h, ys, cs, yl, cl, ratio, flex int
		var planes [][]byte
		if d.nComp == 1 {
			w, h = d.img1.Rect.Dx(), d.img1.Rect.Dy()
			ys, yl = d.img1.Stride, len(d.img1.Pix)
			planes = [][]byte{d.img1.Pix}
		} else {
			w, h = d.img3.Rect.Dx(), d.img3.Rect.Dy()
			ys, cs, yl, cl = d.img3.YStride, d.img3.CStride, len(d.img3.Y), len(d.img3.Cb)
			if cl != len(d.img3.Cr) {
				t.Fatalf("case %d: unequal chroma plane lengths", i)
			}
			ratio = int(d.img3.SubsampleRatio)
			planes = [][]byte{d.img3.Y, d.img3.Cb, d.img3.Cr, d.blackPix}
		}
		if d.flex {
			flex = 1
		}
		for _, plane := range planes {
			for _, b := range plane {
				if b != 0 {
					t.Fatalf("case %d: plane initialized with nonzero byte %d", i, b)
				}
			}
		}
		got := fmt.Sprint(w, h, ys, cs, yl, cl, d.blackStride, len(d.blackPix), ratio, flex)
		if got != want {
			t.Fatalf("case %d (%s): Go %s, Lean %s", i, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
