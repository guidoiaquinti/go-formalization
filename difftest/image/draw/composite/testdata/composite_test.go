package draw

import (
	"fmt"
	"image"
	"image/color"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type plainCompositeImage struct{ Image }
type plainCompositeSource struct{ image.Image }

type compositeProfile struct {
	op, x, y, w, h, sx, sy, mx, my, over, masked, same, narrow, generic int
	seed                                                                uint32
	maskValue                                                           uint32
}

func fixtureCompositeColor(seed uint32, index int, narrow bool) color.RGBA64 {
	value := (uint64(seed) + uint64(index*23017+index*index*193) + uint64(seed)/uint64(index%7+1)) % 65536
	a := value
	if narrow {
		a = a / 256 * 257
	}
	part := func(weight uint64) uint16 {
		v := (value*weight + uint64(index*541)) % (a + 1)
		if narrow {
			v = v / 256 * 257
		}
		return uint16(v)
	}
	return color.RGBA64{part(7), part(11), part(19), uint16(a)}
}

func (p compositeProfile) run(t *testing.T, rows *strings.Builder) {
	t.Helper()
	bounds := image.Rect(0, 0, 5, 4)
	var dst Image
	var narrow *image.RGBA
	if p.narrow == 1 {
		narrow = image.NewRGBA(bounds)
		dst = narrow
	} else {
		dst = image.NewRGBA64(bounds)
	}
	src64 := image.NewRGBA64(bounds)
	mask16 := image.NewAlpha16(bounds)
	var original, source, want [20]color.RGBA64
	for i := range original {
		x, y := i%5, i/5
		original[i] = fixtureCompositeColor(p.seed, i, p.narrow == 1)
		want[i] = original[i]
		source[i] = fixtureCompositeColor(p.seed, i+31, false)
		dst.Set(x, y, original[i])
		src64.SetRGBA64(x, y, source[i])
		value := p.maskValue
		if value == 65536 {
			value = uint32((uint64(p.seed) + uint64(i*27183+i*i*29)) % 65536)
		}
		mask16.SetAlpha16(x, y, color.Alpha16{A: uint16(value)})
	}
	var src image.Image = src64
	var mask image.Image
	if p.masked == 1 {
		mask = mask16
	}
	if p.same == 1 {
		source = original
		src = dst
	}
	drawDst := dst
	if p.generic == 1 {
		wrapped := &plainCompositeImage{dst}
		drawDst = wrapped
		if p.op == 3 {
			drawDst = dst
		}
		if p.same == 1 && p.op != 3 {
			src = wrapped
		} else if p.same == 0 {
			src = plainCompositeSource{src}
		}
		if mask != nil {
			mask = plainCompositeSource{mask}
		}
	}
	r := image.Rect(p.x, p.y, p.x+p.w, p.y+p.h)
	sp, mp := image.Pt(p.sx, p.sy), image.Pt(p.mx, p.my)
	operation := Src
	if p.over == 1 {
		operation = Over
	}
	switch p.op {
	case 0:
		Draw(drawDst, r, src, sp, operation)
	case 1:
		DrawMask(drawDst, r, src, sp, mask, mp, operation)
	case 2:
		operation.Draw(drawDst, r, src, sp)
	case 3:
		drawRGBA(narrow, r, src, sp, mask, mp, operation)
	}
	for i := range want {
		x, y := i%5, i/5
		pos := image.Pt(x, y)
		if !pos.In(r) {
			continue
		}
		s := pos.Sub(r.Min).Add(sp)
		m := pos.Sub(r.Min).Add(mp)
		if !s.In(bounds) || (mask != nil && !m.In(bounds)) {
			continue
		}
		alpha := uint64(65535)
		if mask != nil {
			alpha = uint64(mask16.Alpha16At(m.X, m.Y).A)
		}
		in := source[s.Y*5+s.X]
		remain := uint64(0)
		if operation == Over {
			remain = 65535 - uint64(in.A)*alpha/65535
		}
		blend := func(d, s uint16) uint16 {
			value := uint16((uint64(d)*remain + uint64(s)*alpha) / 65535)
			if p.narrow == 1 {
				value = value / 256 * 257
			}
			return value
		}
		old := original[i]
		want[i] = color.RGBA64{blend(old.R, in.R), blend(old.G, in.G), blend(old.B, in.B), blend(old.A, in.A)}
	}
	var digest uint64 = 14695981039346656037
	var recorded color.RGBA64
	for i, expect := range want {
		got := dst.(image.RGBA64Image).RGBA64At(i%5, i/5)
		if got != expect {
			t.Fatalf("profile %+v pixel %d = %v, want %v", p, i, got, expect)
		}
		for _, v := range [4]uint16{got.R, got.G, got.B, got.A} {
			digest = (digest ^ uint64(v)) * 1099511628211
		}
		if i == int(p.seed%20) {
			recorded = got
		}
	}
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d|%d %d,%d,%d,%d\n",
		p.op, strconv.IntSize, p.x, p.y, p.w, p.h, p.sx, p.sy, p.mx, p.my, p.over, p.masked, p.same, p.narrow, p.seed, p.maskValue,
		digest, recorded.R, recorded.G, recorded.B, recorded.A)
}

func TestGoLeanDrawComposite(t *testing.T) {
	var rows strings.Builder
	var counts [4]int
	emit := func(p compositeProfile) { p.run(t, &rows); counts[p.op]++ }
	for op := range 4 {
		for _, coords := range [][8]int{{0, 0, 2, 2, 0, 0, 0, 0}, {1, 1, 3, 2, 0, 0, 1, 1}, {0, 0, 3, 2, 1, 1, 0, 0},
			{1, 0, 2, 3, 0, 0, 0, 0}, {0, 0, 3, 2, 1, 0, 0, 0}, {-1, -1, 3, 3, 1, 0, 0, 1}, {4, 3, 3, 3, 0, 0, 1, 1},
			{0, 0, 3, 3, -2, -1, 2, -1}, {6, 5, 2, 2, 0, 0, 0, 0}} {
			for over := range 2 {
				for same := range 2 {
					for generic := range 2 {
						for _, alpha := range []uint32{0, 1, 32767, 65534, 65535} {
							masked := 0
							if op == 1 || op == 3 {
								masked = 1
							}
							if op == 3 && (coords[0] < 0 || coords[1] < 0 || coords[0]+coords[2] > 5 || coords[1]+coords[3] > 4 ||
								coords[4] < 0 || coords[5] < 0 || coords[6] < 0 || coords[7] < 0) {
								continue
							}
							emit(compositeProfile{op: op, x: coords[0], y: coords[1], w: coords[2], h: coords[3], sx: coords[4], sy: coords[5],
								mx: coords[6], my: coords[7], over: over, masked: masked, same: same, narrow: op / 3, generic: generic, seed: 42, maskValue: alpha})
						}
					}
				}
			}
		}
	}
	t.Logf("boundary profiles in Draw, DrawMask, Op.Draw, drawRGBA order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			for op := range 4 {
				w, h := 1+rng.IntN(3), 1+rng.IntN(3)
				p := compositeProfile{op: op, w: w, h: h, x: rng.IntN(6 - w), y: rng.IntN(5 - h), sx: rng.IntN(6 - w), sy: rng.IntN(5 - h),
					mx: rng.IntN(6 - w), my: rng.IntN(5 - h), over: rng.IntN(2), same: rng.IntN(2), narrow: op / 3, generic: rng.IntN(2),
					seed: rng.Uint32(), maskValue: 65536}
				if op == 1 || op == 3 {
					p.masked = rng.IntN(2)
				}
				if op != 3 && rng.IntN(2) == 0 {
					p.x -= rng.IntN(3)
					p.sy -= rng.IntN(3)
					p.mx += rng.IntN(3)
				}
				emit(p)
			}
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_DRAW_COMPOSITE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
