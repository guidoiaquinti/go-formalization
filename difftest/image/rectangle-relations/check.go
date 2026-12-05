package main

import (
	"fmt"
	"image"
	"log"
	"math/bits"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type outcomes struct {
	eq, in, overlaps    bool
	intersection, union image.Rectangle
}

func pointSet(r image.Rectangle) uint16 {
	var mask uint16
	for x := -1; x <= 2; x++ {
		for y := -1; y <= 2; y++ {
			if x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y {
				mask |= 1 << (4*(x+1) + y + 1)
			}
		}
	}
	return mask
}

func bounds(mask uint16) image.Rectangle {
	if mask == 0 {
		return image.Rectangle{}
	}
	r := image.Rectangle{Min: image.Point{X: 3, Y: 3}, Max: image.Point{X: -1, Y: -1}}
	for mask != 0 {
		i := bits.TrailingZeros16(mask)
		mask &^= 1 << i
		x, y := i/4-1, i%4-1
		r.Min.X, r.Min.Y = min(r.Min.X, x), min(r.Min.Y, y)
		r.Max.X, r.Max.Y = max(r.Max.X, x+1), max(r.Max.Y, y+1)
	}
	return r
}

func expected(r, s image.Rectangle, finite bool) outcomes {
	if finite {
		a, b := pointSet(r), pointSet(s)
		union := bounds(a | b)
		if a == 0 {
			union = s
		} else if b == 0 {
			union = r
		}
		return outcomes{a == b, a&^b == 0, a&b != 0, bounds(a & b), union}
	}
	empty := func(r image.Rectangle) bool { return r.Min.X >= r.Max.X || r.Min.Y >= r.Max.Y }
	largest := image.Rectangle{
		Min: image.Point{X: max(r.Min.X, s.Min.X), Y: max(r.Min.Y, s.Min.Y)},
		Max: image.Point{X: min(r.Max.X, s.Max.X), Y: min(r.Max.Y, s.Max.Y)},
	}
	smallest := image.Rectangle{
		Min: image.Point{X: min(r.Min.X, s.Min.X), Y: min(r.Min.Y, s.Min.Y)},
		Max: image.Point{X: max(r.Max.X, s.Max.X), Y: max(r.Max.Y, s.Max.Y)},
	}
	if empty(r) {
		smallest = s
	} else if empty(s) {
		smallest = r
	}
	overlap := !empty(largest)
	if !overlap {
		largest = image.Rectangle{}
	}
	return outcomes{r == s || empty(r) && empty(s), empty(r) || (s.Min.X <= r.Min.X && s.Min.Y <= r.Min.Y && r.Max.X <= s.Max.X && r.Max.Y <= s.Max.Y), overlap, largest, smallest}
}

func main() {
	var input strings.Builder
	var rows []string
	render := func(r image.Rectangle) string { return fmt.Sprintf("%d %d %d %d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y) }
	record := func(r, s image.Rectangle, finite bool) {
		w := expected(r, s, finite)
		wantPointEq := r.Min == s.Min
		wantPointIn := r.Min.X >= s.Min.X && r.Min.X < s.Max.X && r.Min.Y >= s.Min.Y && r.Min.Y < s.Max.Y
		got := outcomes{r.Eq(s), r.In(s), r.Overlaps(s), r.Intersect(s), r.Union(s)}
		if got != w || r.Min.Eq(s.Min) != wantPointEq || r.Min.In(s) != wantPointIn {
			log.Fatalf("r=%v s=%v: Go relations=%+v Point.Eq=%t Point.In=%t, want %+v %t %t", r, s, got, r.Min.Eq(s.Min), r.Min.In(s), w, wantPointEq, wantPointIn)
		}
		fmt.Fprintf(&input, "%s %s\n", render(r), render(s))
		rows = append(rows, fmt.Sprintf("%t %t %t %t %t | %s | %s", wantPointEq, wantPointIn, w.eq, w.in, w.overlaps, render(w.intersection), render(w.union)))
	}
	rectangles := make([]image.Rectangle, 256)
	for i := range rectangles {
		x0, y0, x1, y1 := i%4-1, i/4%4-1, i/16%4-1, i/64-1
		rectangles[i] = image.Rectangle{Min: image.Point{X: x0, Y: y0}, Max: image.Point{X: x1, Y: y1}}
	}
	for _, r := range rectangles {
		for _, s := range rectangles {
			record(r, s, true)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		point := func() image.Point { return image.Point{X: int(random.Uint64()), Y: int(random.Uint64())} }
		for range 16800 {
			record(image.Rectangle{Min: point(), Max: point()}, image.Rectangle{Min: point(), Max: point()}, false)
		}
	}
	for i, got := range check.LeanRows("godiff-image-rectangle-relations", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per point and rectangle relation matched in Go and Lean\n", len(rows))
}
