package draw

import (
	"bytes"
	"fmt"
	"image"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type fillCopyProfile struct {
	op, w, h              int
	dx, dy, sx, sy        int
	separate, bpp, dp, sp int
	seed                  uint32
	channels              [4]uint32
}

func (p fillCopyProfile) check(t *testing.T, rows *strings.Builder) {
	t.Helper()
	ds, ss := 5*p.bpp+p.dp, 5*p.bpp+p.dp
	start, length := 0, ds*4
	if p.separate == 1 {
		ss = 5*p.bpp + p.sp
		start = ds*4 + 7
		length = start + ss*4
	}
	initial := make([]byte, length)
	for i := range initial {
		initial[i] = byte(uint64(p.seed) + uint64(i*73+i*i*19) + uint64(p.seed)/uint64(i%7+1))
	}
	want := bytes.Clone(initial)
	got := bytes.Clone(initial)
	d0, s0 := p.dy*ds+p.dx*p.bpp, start+p.sy*ss+p.sx*p.bpp
	copyBounds := image.Rect(-2, 3, 3, 7)
	r := image.Rect(p.dx-2, p.dy+3, p.dx-2+p.w, p.dy+3+p.h)
	sp := image.Pt(p.sx-2, p.sy+3)
	dst := &image.RGBA{Pix: got[:ds*4], Stride: ds, Rect: copyBounds}
	src := &image.RGBA{Pix: got[start:], Stride: ss, Rect: copyBounds}
	r8, g8, b8, a8 := p.channels[0], p.channels[1], p.channels[2], p.channels[3]
	switch p.op {
	case 0:
		drawFillOver(dst, r, r8, g8, b8, a8)
	case 1:
		drawFillSrc(dst, r, r8, g8, b8, a8)
	case 2:
		drawCopySrc(got[d0:], ds, r, got[s0:], ss, sp, p.w*p.bpp)
	case 3:
		drawCopyOver(dst, r, src, sp)
	}
	for y := range p.h {
		for x := range p.w {
			d, s := d0+y*ds+x*p.bpp, s0+y*ss+x*p.bpp
			alpha := p.channels[3]
			if p.op == 3 {
				alpha = uint32(initial[s+3]) * 257
			}
			for i := range p.bpp {
				switch p.op {
				case 0, 3:
					channel := p.channels[i]
					if p.op == 3 {
						channel = uint32(initial[s+i]) * 257
					}
					// Combine Porter-Duff source-over as one rational expression,
					// rounding once at the final byte conversion.
					numerator := uint64(channel)*65535 + uint64(initial[d+i])*257*(65535-uint64(alpha))
					want[d+i] = byte(numerator / (65535 * 256))
				case 1:
					want[d+i] = byte(p.channels[i] / 256)
				case 2:
					want[d+i] = initial[s+i]
				}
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
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d|%d [",
		p.op, p.w, p.h, p.dx, p.dy, p.sx, p.sy, p.separate, p.bpp, p.dp, p.sp, p.seed, r8, g8, b8, a8, digest)
	for y := range p.h {
		if y != 0 {
			rows.WriteByte(';')
		}
		for i := range p.w * p.bpp {
			if i != 0 {
				rows.WriteByte(',')
			}
			rows.WriteString(strconv.Itoa(int(got[d0+y*ds+i])))
		}
	}
	rows.WriteString("]\n")
}

func TestGoLeanDrawFillCopy(t *testing.T) {
	var rows strings.Builder
	var counts [4]int
	emit := func(p fillCopyProfile) { p.check(t, &rows); counts[p.op]++ }
	for op := range 4 {
		for _, dims := range [][2]int{{1, 1}, {1, 3}, {3, 1}, {3, 3}} {
			for _, start := range [][4]int{{0, 0, 0, 0}, {1, 0, 0, 0}, {0, 0, 1, 0}, {0, 1, 0, 0}, {0, 0, 0, 1}, {2, 1, 0, 0}} {
				for separate := range 2 {
					for _, alpha := range []uint32{0, 255, 256, 32768, 65534, 65535} {
						for _, bpp := range []int{1, 2, 4, 8} {
							if op != 2 && bpp != 4 {
								continue
							}
							p := fillCopyProfile{op: op, w: dims[0], h: dims[1], dx: start[0], dy: start[1], sx: start[2], sy: start[3],
								separate: separate, bpp: bpp, dp: 3, sp: 5, seed: 123, channels: [4]uint32{alpha / 2, alpha / 3, alpha, alpha}}
							emit(p)
						}
					}
				}
			}
		}
	}
	t.Logf("boundary profiles in FillOver, FillSrc, CopySrc, CopyOver order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			for op := range 4 {
				w, h := 1+rng.IntN(3), 1+rng.IntN(3)
				p := fillCopyProfile{op: op, w: w, h: h, dx: rng.IntN(6 - w), dy: rng.IntN(5 - h),
					sx: rng.IntN(6 - w), sy: rng.IntN(5 - h), separate: rng.IntN(2), bpp: 4, dp: rng.IntN(7), sp: rng.IntN(7), seed: rng.Uint32()}
				if op == 2 {
					p.bpp = 1 << rng.IntN(4)
				}
				alpha := uint32(rng.IntN(65536))
				p.channels = [4]uint32{rng.Uint32N(alpha + 1), rng.Uint32N(alpha + 1), rng.Uint32N(alpha + 1), alpha}
				emit(p)
			}
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_DRAW_FILL_COPY"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
