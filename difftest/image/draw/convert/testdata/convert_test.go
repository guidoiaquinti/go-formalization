package draw

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type convertProfile struct {
	op, w, h, dx, dy, sx, sy, dp, sp int
	seed                             uint32
	uniform                          int
	channels                         [4]byte
}

func (p convertProfile) check(t *testing.T, rows *strings.Builder) {
	t.Helper()
	bpp := 4
	if p.op == 2 {
		bpp = 1
	}
	ds, ss := 20+p.dp, 5*bpp+p.sp
	start := ds*4 + 7
	initial := make([]byte, start+ss*4)
	for i := range initial {
		initial[i] = byte(uint64(p.seed) + uint64(i*73+i*i*19) + uint64(p.seed)/uint64(i%7+1))
	}
	d0, s0 := p.dy*ds+p.dx*4, start+p.sy*ss+p.sx*bpp
	if p.uniform == 1 {
		for y := range p.h {
			for x := range p.w {
				s := s0 + y*ss + x*bpp
				copy(initial[s:s+bpp], p.channels[:])
			}
		}
	}
	got, want := bytes.Clone(initial), bytes.Clone(initial)
	dst := &image.RGBA{Pix: got[:ds*4], Stride: ds, Rect: image.Rect(-3, 4, 2, 8)}
	srcBounds := image.Rect(6, -2, 11, 2)
	r := image.Rect(p.dx-3, p.dy+4, p.dx-3+p.w, p.dy+4+p.h)
	sp := image.Pt(p.sx+6, p.sy-2)
	switch p.op {
	case 0:
		drawNRGBAOver(dst, r, &image.NRGBA{Pix: got[start:], Stride: ss, Rect: srcBounds}, sp)
	case 1:
		drawNRGBASrc(dst, r, &image.NRGBA{Pix: got[start:], Stride: ss, Rect: srcBounds}, sp)
	case 2:
		drawGray(dst, r, &image.Gray{Pix: got[start:], Stride: ss, Rect: srcBounds}, sp)
	case 3:
		drawCMYK(dst, r, &image.CMYK{Pix: got[start:], Stride: ss, Rect: srcBounds}, sp)
	}
	for y := range p.h {
		for x := range p.w {
			d, s := d0+y*ds+x*4, s0+y*ss+x*bpp
			switch p.op {
			case 0, 1:
				c := color.NRGBA{R: initial[s], G: initial[s+1], B: initial[s+2], A: initial[s+3]}
				r, g, b, a := c.RGBA()
				for i, v := range [4]uint32{r, g, b, a} {
					value := uint64(v) * 65535
					if p.op == 0 {
						value += uint64(initial[d+i]) * 257 * (65535 - uint64(a))
					}
					want[d+i] = byte(value / (65535 * 256))
				}
			case 2:
				copy(want[d:d+4], []byte{initial[s], initial[s], initial[s], 255})
			case 3:
				for i := range 3 {
					value := 257 * (255 - uint64(initial[s+3])) * (255 - uint64(initial[s+i]))
					want[d+i] = byte(value / (255 * 256))
				}
				want[d+3] = 255
			}
		}
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("profile %+v: pixels=%v, want %v", p, got, want)
	}
	var digest uint64 = 14695981039346656037
	for _, b := range got {
		digest = (digest ^ uint64(b)) * 1099511628211
	}
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d|%d [",
		p.op, p.w, p.h, p.dx, p.dy, p.sx, p.sy, p.dp, p.sp, p.seed, p.uniform, p.channels[0], p.channels[1], p.channels[2], p.channels[3], digest)
	for y := range p.h {
		if y != 0 {
			rows.WriteByte(';')
		}
		for i := range p.w * 4 {
			if i != 0 {
				rows.WriteByte(',')
			}
			rows.WriteString(strconv.Itoa(int(got[d0+y*ds+i])))
		}
	}
	rows.WriteString("]\n")
}

func TestGoLeanDrawConvert(t *testing.T) {
	var rows strings.Builder
	var counts [4]int
	emit := func(p convertProfile) { p.check(t, &rows); counts[p.op]++ }
	for op := range 4 {
		for _, dims := range [][2]int{{1, 1}, {1, 3}, {3, 1}, {3, 3}} {
			for _, start := range [][4]int{{0, 0, 0, 0}, {1, 0, 0, 0}, {0, 0, 1, 0}, {0, 1, 0, 0}, {0, 0, 0, 1}, {2, 1, 0, 0}} {
				for _, channels := range [][4]byte{{0, 0, 0, 0}, {255, 255, 255, 255}, {255, 128, 1, 0}, {255, 128, 127, 1},
					{1, 254, 128, 127}, {0, 255, 128, 128}, {127, 1, 255, 254}, {255, 1, 127, 255}} {
					emit(convertProfile{op: op, w: dims[0], h: dims[1], dx: start[0], dy: start[1], sx: start[2], sy: start[3],
						dp: 3, sp: 5, seed: 123, uniform: 1, channels: channels})
				}
			}
		}
	}
	t.Logf("boundary profiles in NRGBAOver, NRGBASrc, Gray, CMYK order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			for op := range 4 {
				w, h := 1+rng.IntN(3), 1+rng.IntN(3)
				emit(convertProfile{op: op, w: w, h: h, dx: rng.IntN(6 - w), dy: rng.IntN(5 - h),
					sx: rng.IntN(6 - w), sy: rng.IntN(5 - h), dp: rng.IntN(7), sp: rng.IntN(7), seed: rng.Uint32()})
			}
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_DRAW_CONVERT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
