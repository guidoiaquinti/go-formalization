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

func TestGoLeanJPEGProgressiveImage(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_PROGRESSIVE_IMAGE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		N, W, H, MaxH, MaxV, Layout, Mask, Flex, Seed int
		Want                                          string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		d := decoder{width: tc.W, height: tc.H, maxH: tc.MaxH, maxV: tc.MaxV, nComp: tc.N, flex: tc.Flex == 1}
		mx := (tc.W + 8*tc.MaxH - 1) / (8 * tc.MaxH)
		my := (tc.H + 8*tc.MaxV - 1) / (8 * tc.MaxV)
		var planes [4][]byte
		var strides [4]int
		for c := range tc.N {
			h, v := tc.MaxH, tc.MaxV
			if c != 0 && tc.Layout&(1<<c) != 0 {
				h, v = 1, 1
			}
			d.comp[c].h, d.comp[c].v, d.comp[c].tq = h, v, uint8(c)
			d.comp[c].expandH, d.comp[c].expandV = 1, 1
			if d.flex {
				d.comp[c].expandH, d.comp[c].expandV = tc.MaxH/h, tc.MaxV/v
			}
			stride := 8*mx*h*d.comp[c].expandH + 3
			strides[c] = stride
			planes[c] = bytes.Repeat([]byte{165}, stride*8*my*v*d.comp[c].expandV)
			for j := range d.quant[c] {
				d.quant[c][j] = int32(1 + (tc.Seed+17*j+c)%255)
			}
			if tc.Mask&(1<<c) != 0 {
				d.progCoeffs[c] = make([]block, mx*my*h*v)
				for k := range d.progCoeffs[c] {
					for j := range d.progCoeffs[c][k] {
						d.progCoeffs[c][k][j] = int32((tc.Seed+c*107+k*19+j*71)%2048 - 1024)
					}
				}
			}
		}
		d.img1 = &image.Gray{Pix: planes[0], Stride: strides[0]}
		d.img3 = &image.YCbCr{Y: planes[0], Cb: planes[1], Cr: planes[2], YStride: strides[0], CStride: strides[1]}
		if tc.N > 2 && strides[1] != strides[2] && !d.flex {
			// A YCbCr image represents both chroma planes with a shared stride.
			// Redirect the fixture to matching chroma sampling.
			t.Fatal("inconsistent test layout")
		}
		d.blackPix, d.blackStride = planes[3], strides[3]
		if err := d.reconstructProgressiveImage(); err != nil {
			t.Fatalf("case %d: unexpected error: %v", i, err)
		}
		var got strings.Builder
		got.WriteByte('_')
		for c := range tc.N {
			h, v := d.comp[c].h, d.comp[c].v
			eh, ev := d.comp[c].expandH, d.comp[c].expandV
			touched := make([]bool, len(planes[c]))
			visited := make([]bool, len(d.progCoeffs[c]))
			if d.progCoeffs[c] != nil {
				for by := 0; by*(8*tc.MaxV/v) < tc.H; by++ {
					for bx := 0; bx*(8*tc.MaxH/h) < tc.W; bx++ {
						index := by*mx*h + bx
						visited[index] = true
						origin := 8 * (by*ev*strides[c] + bx*eh)
						var pixels []byte
						for y := range 8 * ev {
							start := origin + y*strides[c]
							pixels = append(pixels, planes[c][start:start+8*eh]...)
							for x := range 8 * eh {
								touched[start+x] = true
							}
						}
						coeff := make([]string, 64)
						for j, v := range d.progCoeffs[c][index] {
							coeff[j] = strconv.FormatInt(int64(v), 10)
						}
						fmt.Fprintf(&got, ";%d:%d:%d:%d:%x:%s", c, index, origin, 8*eh, pixels, strings.Join(coeff, ","))
					}
				}
			}
			for j, b := range planes[c] {
				if !touched[j] && b != 165 {
					t.Fatalf("case %d: unexpected write in component %d at %d", i, c, j)
				}
			}
			for k, block := range d.progCoeffs[c] {
				if visited[k] {
					continue
				}
				for j, v := range block {
					if v != int32((tc.Seed+c*107+k*19+j*71)%2048-1024) {
						t.Fatalf("case %d: unexpected coefficient mutation in component %d block %d", i, c, k)
					}
				}
			}
		}
		if got.String() != tc.Want {
			t.Fatalf("case %d %+v: Go %s", i, tc, got.String())
		}
	}
}
