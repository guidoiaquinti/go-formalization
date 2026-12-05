package draw

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type maskOverProfile struct {
	op, w, h, dx, dy, sx, sy, mx, my, dp, sp, mp int
	seed                                         uint32
	same, maskValue                              int
	channels                                     [4]uint16
}

type fixtureRGBA64 struct {
	*image.RGBA64
	at []image.Point
}

func (im *fixtureRGBA64) RGBA64At(x, y int) color.RGBA64 {
	im.at = append(im.at, image.Pt(x, y))
	return im.RGBA64.RGBA64At(x, y)
}

func (*fixtureRGBA64) At(int, int) color.Color { panic("expected RGBA64At") }

func (p maskOverProfile) check(t *testing.T, rows *strings.Builder) {
	t.Helper()
	bpp := 4
	if p.op == 1 {
		bpp = 1
	}
	if p.op == 3 && p.same == 0 {
		bpp = 8
	}
	ds, ss, ms := 20+p.dp, 5*bpp+p.sp, 5+p.mp
	sourceStart := ds*4 + 7
	maskStart := sourceStart + ss*4 + 7
	if p.same == 1 {
		ss = ds
		sourceStart = 0
		maskStart = ds*4 + 7
	}
	initial := make([]byte, maskStart+ms*4)
	for i := range initial {
		initial[i] = byte(uint64(p.seed) + uint64(i*73+i*i*19) + uint64(p.seed)/uint64(i%7+1))
	}
	d0, s0, m0 := p.dy*ds+p.dx*4, sourceStart+p.sy*ss+p.sx*bpp, maskStart+p.my*ms+p.mx
	if p.maskValue != 256 {
		for y := range p.h {
			for x := range p.w {
				initial[m0+y*ms+x] = byte(p.maskValue)
			}
		}
	}
	got, want := bytes.Clone(initial), bytes.Clone(initial)
	destBounds := image.Rect(-2, 3, 3, 7)
	srcBounds := destBounds
	maskBounds := image.Rect(10, -5, 15, -1)
	r := image.Rect(p.dx-2, p.dy+3, p.dx-2+p.w, p.dy+3+p.h)
	sp := image.Pt(p.sx-2, p.sy+3)
	mp := image.Pt(p.mx+10, p.my-5)
	dst := &image.RGBA{Pix: got[:ds*4], Stride: ds, Rect: destBounds}
	mask := &image.Alpha{Pix: got[maskStart:], Stride: ms, Rect: maskBounds}
	ink := color.RGBA64{R: p.channels[0], G: p.channels[1], B: p.channels[2], A: p.channels[3]}
	switch p.op {
	case 0:
		drawGlyphOver(dst, r, image.NewUniform(ink), mask, mp)
	case 1:
		drawGrayMaskOver(dst, r, &image.Gray{Pix: got[sourceStart:maskStart], Stride: ss, Rect: srcBounds}, sp, mask, mp)
	case 2:
		src := dst
		if p.same == 0 {
			src = &image.RGBA{Pix: got[sourceStart:maskStart], Stride: ss, Rect: srcBounds}
		}
		drawRGBAMaskOver(dst, r, src, sp, mask, mp)
	case 3:
		if p.same == 1 {
			drawRGBA64ImageMaskOver(dst, r, dst, sp, mask, mp)
		} else {
			source := &fixtureRGBA64{RGBA64: &image.RGBA64{Pix: got[sourceStart:maskStart], Stride: ss, Rect: srcBounds}}
			drawRGBA64ImageMaskOver(dst, r, source, sp, mask, mp)
			if len(source.at) != p.w*p.h {
				t.Fatalf("RGBA64At called %d times", len(source.at))
			}
			for i, at := range source.at {
				if expected := sp.Add(image.Pt(i%p.w, i/p.w)); at != expected {
					t.Fatalf("RGBA64At called at %v, want %v", at, expected)
				}
			}
		}
	}
	for y := range p.h {
		for x := range p.w {
			d, s, m := d0+y*ds+x*4, s0+y*ss+x*bpp, m0+y*ms+x
			opacity := uint64(initial[m]) * 257
			channels := p.channels
			switch p.op {
			case 1:
				gray := uint16(initial[s]) * 257
				channels = [4]uint16{gray, gray, gray, 65535}
			case 2, 3:
				for i := range channels {
					if bpp == 8 {
						channels[i] = binary.BigEndian.Uint16(initial[s+2*i:])
					} else {
						channels[i] = uint16(initial[s+i]) * 257
					}
				}
			}
			inverse := 65535 - uint64(channels[3])*opacity/65535
			for i, v := range channels {
				numerator := uint64(initial[d+i])*257*inverse + uint64(v)*opacity
				want[d+i] = byte(uint64(uint32(numerator)) / (65535 * 256))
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
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d|%d [",
		p.op, p.w, p.h, p.dx, p.dy, p.sx, p.sy, p.mx, p.my, p.dp, p.sp, p.mp, p.seed, p.same, p.maskValue,
		p.channels[0], p.channels[1], p.channels[2], p.channels[3], digest)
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

func TestGoLeanDrawMaskOver(t *testing.T) {
	var rows strings.Builder
	var counts [4]int
	emit := func(p maskOverProfile) { p.check(t, &rows); counts[p.op]++ }
	for op := range 4 {
		for _, dims := range [][2]int{{1, 1}, {1, 3}, {3, 1}, {3, 3}} {
			for _, start := range [][4]int{{0, 0, 0, 0}, {1, 0, 0, 0}, {0, 0, 1, 0}, {0, 1, 0, 0}, {0, 0, 0, 1}, {2, 1, 0, 0}} {
				for _, ma := range []int{0, 1, 127, 254, 255} {
					for same := range 2 {
						if op < 2 && same == 1 {
							continue
						}
						emit(maskOverProfile{op: op, w: dims[0], h: dims[1], dx: start[0], dy: start[1], sx: start[2], sy: start[3], mx: 1, my: 1,
							dp: 3, sp: 5, mp: 2, seed: 123, same: same, maskValue: ma, channels: [4]uint16{16384, 64000, 32768, 64321}})
					}
				}
			}
		}
	}
	t.Logf("boundary profiles in Glyph, Gray, RGBA and RGBA64 order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			for op := range 4 {
				w, h := 1+rng.IntN(3), 1+rng.IntN(3)
				same := 0
				if op >= 2 {
					same = rng.IntN(2)
				}
				alpha := rng.Uint32N(65536)
				emit(maskOverProfile{op: op, w: w, h: h, dx: rng.IntN(6 - w), dy: rng.IntN(5 - h), sx: rng.IntN(6 - w), sy: rng.IntN(5 - h),
					mx: rng.IntN(6 - w), my: rng.IntN(5 - h), dp: rng.IntN(7), sp: rng.IntN(7), mp: rng.IntN(7), seed: rng.Uint32(),
					same: same, maskValue: 256, channels: [4]uint16{uint16(rng.Uint32N(alpha + 1)), uint16(rng.Uint32N(alpha + 1)),
						uint16(rng.Uint32N(alpha + 1)), uint16(alpha)}})
			}
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_DRAW_MASK_OVER"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
