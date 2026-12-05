package main

import (
	"fmt"
	"image"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var modulus = new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)

func difference(upper, lower int) int {
	value := new(big.Int).Sub(big.NewInt(int64(upper)), big.NewInt(int64(lower)))
	return int(int64(value.Mod(value, modulus).Uint64()))
}

func main() {
	var input strings.Builder
	var rows []string
	render := func(r image.Rectangle) string {
		return fmt.Sprintf("%d %d %d %d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
	}
	record := func(x0, y0, x1, y1 int) {
		profile := fmt.Sprintf("%d %d %d %d %d", strconv.IntSize, x0, y0, x1, y1)
		raw := image.Rectangle{Min: image.Point{X: x0, Y: y0}, Max: image.Point{X: x1, Y: y1}}
		canonical := image.Rectangle{
			Min: image.Point{X: min(x0, x1), Y: min(y0, y1)},
			Max: image.Point{X: max(x0, x1), Y: max(y0, y1)},
		}
		x, y := difference(x1, x0), difference(y1, y0)
		empty := x1 <= x0 || y1 <= y0
		if got := image.Rect(x0, y0, x1, y1); got != canonical {
			log.Fatalf("%s: Rect=%v, want %v", profile, got, canonical)
		}
		if got := raw.Canon(); got != canonical {
			log.Fatalf("%s: Canon=%v, want %v", profile, got, canonical)
		}
		if dx, dy := raw.Dx(), raw.Dy(); dx != x || dy != y {
			log.Fatalf("%s: Dx,Dy=(%d,%d), want (%d,%d)", profile, dx, dy, x, y)
		}
		if got := raw.Size(); got != (image.Point{X: x, Y: y}) {
			log.Fatalf("%s: Size=%v, want (%d,%d)", profile, got, x, y)
		}
		if got := raw.Empty(); got != empty {
			log.Fatalf("%s: Empty=%t, want %t", profile, got, empty)
		}
		fmt.Fprintln(&input, profile)
		rows = append(rows, fmt.Sprintf("%s | %s | %d %d | %d %d | %t", render(canonical), render(canonical), x, y, x, y, empty))
	}
	boundaries := []int{math.MinInt, math.MinInt + 1, -3, -1, 0, 1, 3, math.MaxInt - 1, math.MaxInt}
	for _, x0 := range boundaries {
		for _, y0 := range boundaries {
			for _, x1 := range boundaries {
				for _, y1 := range boundaries {
					record(x0, y0, x1, y1)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for range 16800 {
			record(int(random.Uint64()), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-image-rectangle-dimensions", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per rectangle operation matched in Go and Lean (int%d)\n", len(rows), strconv.IntSize)
}
