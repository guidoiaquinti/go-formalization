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

type plainPaletteDest struct{ Image }
type plainPaletteSource struct{ image.Image }
type paletteChannels [4]int

var fixturePalettes = [][]paletteChannels{
	{{0, 0, 0, 65535}, {65535, 65535, 65535, 65535}},
	{{65535, 0, 0, 65535}, {0, 65535, 0, 65535}, {0, 0, 65535, 65535}, {65535, 65535, 65535, 65535}},
	{{0, 0, 0, 0}, {0, 0, 0, 65535}, {32768, 32768, 32768, 32768}, {65535, 65535, 65535, 65535}},
	{{0, 0, 0, 65535}, {0, 0, 0, 65535}, {32768, 32768, 32768, 65535}, {65535, 65535, 65535, 65535}},
}

func (c paletteChannels) rgba() color.RGBA64 {
	return color.RGBA64{uint16(c[0]), uint16(c[1]), uint16(c[2]), uint16(c[3])}
}

func paletteSourceColor(seed uint32, index int, narrow bool) paletteChannels {
	value := (uint64(seed) + uint64(index*23017+index*index*193) + uint64(seed)/uint64(index%7+1)) % 65536
	a := value
	if narrow {
		a = a / 256 * 257
	}
	part := func(weight uint64) int {
		v := (value*weight + uint64(index*541)) % (a + 1)
		if narrow {
			v = v / 256 * 257
		}
		return int(v)
	}
	return paletteChannels{part(7), part(11), part(19), int(a)}
}

type paletteProfile struct {
	op, x, y, w, h, sx, sy, dither, kind, palette, wrapped int
	seed                                                   uint32
}

func (p paletteProfile) run(t *testing.T, rows *strings.Builder) {
	t.Helper()
	bounds := image.Rect(0, 0, 5, 4)
	selected := fixturePalettes[p.palette]
	palette := make(color.Palette, len(selected))
	for i, c := range selected {
		palette[i] = c.rgba()
	}
	dst := image.NewPaletted(bounds, palette)
	var target Image = dst
	if p.wrapped == 1 {
		target = plainPaletteDest{dst}
	}
	src64 := image.NewRGBA64(bounds)
	src32 := image.NewRGBA(bounds)
	var source image.Image = src64
	if p.kind == 1 {
		source = src32
	}
	if p.kind == 2 {
		source = plainPaletteSource{src64}
	}
	var samples [20]paletteChannels
	var want [20]uint8
	for i := range samples {
		want[i] = byte((uint64(i) + uint64(p.seed)) % uint64(len(palette)))
		dst.Pix[i] = want[i]
		samples[i] = paletteSourceColor(p.seed, i+31, p.kind == 1)
		src64.SetRGBA64(i%5, i/5, samples[i].rgba())
		src32.Set(i%5, i/5, samples[i].rgba())
	}
	r := image.Rect(p.x, p.y, p.x+p.w, p.y+p.h)
	sp := image.Pt(p.sx, p.sy)
	if p.op == 0 {
		drawPaletted(target, r, source, sp, p.dither == 1)
	} else {
		(floydSteinberg{}).Draw(target, r, source, sp)
	}
	var residual [20]paletteChannels
	pixelInside := func(x, y int) bool {
		pt := image.Pt(x, y)
		return pt.In(bounds) && pt.In(r) && pt.Sub(r.Min).Add(sp).In(bounds)
	}
	for i := range samples {
		x, y := i%5, i/5
		if !pixelInside(x, y) {
			continue
		}
		s := image.Pt(x, y).Sub(r.Min).Add(sp)
		query := samples[s.Y*5+s.X]
		if p.op == 1 || p.dither == 1 {
			for c := range query {
				var total int
				for _, neighbor := range [][3]int{{x - 1, y, 7}, {x - 1, y - 1, 1}, {x, y - 1, 5}, {x + 1, y - 1, 3}} {
					nx, ny, w := neighbor[0], neighbor[1], neighbor[2]
					if pixelInside(nx, ny) {
						total += residual[ny*5+nx][c] * w
					}
				}
				query[c] = min(65535, max(0, query[c]+total/16))
			}
		}
		score := func(c paletteChannels) uint64 {
			var value uint64
			for i, v := range c {
				delta := int64(query[i]) - int64(v)
				value += uint64(delta*delta) / 4
			}
			return value
		}
		best := 0
		for j := 1; j < len(selected); j++ {
			if score(selected[j]) < score(selected[best]) {
				best = j
			}
		}
		want[i] = byte(best)
		for j, c := range query {
			residual[i][j] = c - selected[best][j]
		}
	}
	fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d %d %d %d %d|", p.op, strconv.IntSize, p.x, p.y, p.w, p.h, p.sx, p.sy, p.dither, p.kind, p.palette, p.seed)
	for i, got := range dst.Pix {
		if got != want[i] {
			t.Fatalf("profile %+v pixel %d = %d, want %d", p, i, got, want[i])
		}
		rows.WriteByte('0' + got)
	}
	rows.WriteByte('\n')
}

func TestGoLeanDrawPalette(t *testing.T) {
	var rows strings.Builder
	var counts [2]int
	emit := func(p paletteProfile) { p.run(t, &rows); counts[p.op]++ }
	for op := range 2 {
		for dither := range 2 {
			for kind := range 3 {
				for palette := range 4 {
					for wrapped := range 2 {
						for _, coords := range [][6]int{{0, 0, 1, 1, 0, 0}, {1, 1, 3, 2, 0, 0}, {0, 0, 3, 3, 1, 1}, {2, 1, 3, 3, 0, 0},
							{-1, -1, 3, 3, 1, 0}, {4, 3, 3, 3, 0, 0}, {0, 0, 3, 3, -2, -1}, {6, 5, 2, 2, 0, 0}} {
							if op == 0 && (coords[0] < 0 || coords[1] < 0 || coords[0]+coords[2] > 5 || coords[1]+coords[3] > 4 ||
								coords[4] < 0 || coords[5] < 0) {
								continue
							}
							emit(paletteProfile{op: op, x: coords[0], y: coords[1], w: coords[2], h: coords[3], sx: coords[4], sy: coords[5],
								dither: dither, kind: kind, palette: palette, wrapped: wrapped, seed: 42})
						}
					}
				}
			}
		}
	}
	t.Logf("palette boundary profiles: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			for op := range 2 {
				w, h := 1+rng.IntN(3), 1+rng.IntN(3)
				p := paletteProfile{op: op, w: w, h: h, x: rng.IntN(6 - w), y: rng.IntN(5 - h), sx: rng.IntN(6 - w), sy: rng.IntN(5 - h),
					dither: rng.IntN(2), kind: rng.IntN(3), palette: rng.IntN(4), wrapped: rng.IntN(2), seed: rng.Uint32()}
				if op == 1 && rng.IntN(2) == 0 {
					p.x -= rng.IntN(3)
					p.sy -= rng.IntN(3)
				}
				emit(p)
			}
		}
	}
	t.Logf("all palette profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_DRAW_PALETTE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
