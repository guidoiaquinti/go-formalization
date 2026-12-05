package imageutil

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math/rand"
	"os"
	"testing"
)

func TestGoLeanDrawYCbCr(t *testing.T) {
	var rows bytes.Buffer
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			ratio := random.Intn(8) - 1
			sx, sy := random.Intn(9)-4, random.Intn(9)-4
			dx, dy := random.Intn(9)-4, random.Intn(9)-4
			x, y := random.Intn(5), random.Intn(5)
			w, h := random.Intn(5-x), random.Intn(5-y)
			ox, oy := random.Intn(6-w), random.Intn(6-h)
			a, b, c := random.Intn(256), random.Intn(256), random.Intn(256)
			src := &image.YCbCr{
				Rect: image.Rect(sx, sy, sx+5, sy+5), SubsampleRatio: image.YCbCrSubsampleRatio(ratio),
				YStride: 7, CStride: 8, Y: make([]byte, 40), Cb: make([]byte, 40), Cr: make([]byte, 40),
			}
			for i := range src.Y {
				src.Y[i], src.Cb[i], src.Cr[i] = byte(a+11*i), byte(b+17*i), byte(c+29*i)
			}
			dst := &image.RGBA{Rect: image.Rect(dx, dy, dx+4, dy+4), Stride: 19, Pix: bytes.Repeat([]byte{23}, 76)}
			r := image.Rect(dx+x, dy+y, dx+x+w, dy+y+h)
			sp := image.Pt(sx+ox, sy+oy)
			want := &image.RGBA{Rect: dst.Rect, Stride: dst.Stride, Pix: bytes.Clone(dst.Pix)}
			supported := ratio >= 0 && ratio <= 3
			if supported {
				for py := r.Min.Y; py < r.Max.Y; py++ {
					for px := r.Min.X; px < r.Max.X; px++ {
						p := sp.Add(image.Pt(px, py).Sub(r.Min))
						pixel := src.YCbCrAt(p.X, p.Y)
						red, green, blue := color.YCbCrToRGB(pixel.Y, pixel.Cb, pixel.Cr)
						want.SetRGBA(px, py, color.RGBA{R: red, G: green, B: blue, A: 255})
					}
				}
			}
			fmt.Fprintf(&rows, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d|",
				ratio, sx, sy, dx, dy, x, y, w, h, ox, oy, a, b, c)
			ok := DrawYCbCr(dst, r, src, sp)
			if ok != supported || !bytes.Equal(dst.Pix, want.Pix) {
				t.Fatalf("seed %d input %s: got (%t, %v), want (%t, %v)", seed,
					rows.Bytes()[bytes.LastIndexByte(rows.Bytes(), '\n')+1:], ok, dst.Pix, supported, want.Pix)
			}
			fmt.Fprint(&rows, ok)
			for j := range 4 {
				for _, v := range dst.Pix[j*dst.Stride : j*dst.Stride+16] {
					fmt.Fprintf(&rows, " %d", v)
				}
			}
			rows.WriteByte('\n')
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DRAWYCBCR_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
