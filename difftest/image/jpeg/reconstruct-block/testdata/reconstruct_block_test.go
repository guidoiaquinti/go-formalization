package jpeg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJPEGReconstructBlock(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_RECONSTRUCT_BLOCK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Plane, X, Y, H, V, Seed, Pattern, Quant int
		Want                                    string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		var d decoder
		var b block
		for j := range b {
			switch tc.Pattern {
			case 1:
				if j == tc.Seed%64 {
					b[j] = int32(tc.Seed - 128)
				}
			case 2:
				b[j] = int32((int64(tc.Seed)*8191+int64(j*j*113+j*991))%65536 - 32768)
			}
			d.quant[2][j] = int32(1 + (tc.Quant+17*j)%65535)
		}
		stride := 8*(tc.X+1)*tc.H + 3 + tc.Plane
		length := stride * (8*(tc.Y+1)*tc.V + 1)
		planes := [5][]byte{}
		for j := range planes {
			planes[j] = bytes.Repeat([]byte{165}, length)
		}
		d.nComp = 4
		if tc.Plane == 0 {
			d.nComp = 1
		}
		component := max(0, tc.Plane-1)
		d.comp[component].tq = 2
		d.comp[component].expandH, d.comp[component].expandV = tc.H, tc.V
		d.flex = tc.H != 1 || tc.V != 1
		d.img1 = &image.Gray{Pix: planes[0], Stride: stride}
		d.img3 = &image.YCbCr{Y: planes[1], Cb: planes[2], Cr: planes[3], YStride: stride, CStride: stride}
		d.blackPix, d.blackStride = planes[4], stride
		if err := d.reconstructBlock(&b, tc.X, tc.Y, component); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		origin := 8 * (tc.Y*tc.V*stride + tc.X*tc.H)
		width, height := 8*tc.H, 8*tc.V
		var patch []byte
		for p, plane := range planes {
			for j, sample := range plane {
				rel := j - origin
				if p == tc.Plane && rel >= 0 && rel/stride < height && rel%stride < width {
					patch = append(patch, sample)
				} else if sample != 165 {
					t.Fatalf("case %d: write outside the patch at plane %d offset %d", i, p, j)
				}
			}
		}
		coeff := make([]string, len(b))
		for j, v := range b {
			coeff[j] = strconv.FormatInt(int64(v), 10)
		}
		got := fmt.Sprintf("%d|%d|%x|%s", origin, width, patch, strings.Join(coeff, ","))
		if got != tc.Want {
			t.Fatalf("case %d %+v: Go %s", i, tc, got)
		}
	}
}
