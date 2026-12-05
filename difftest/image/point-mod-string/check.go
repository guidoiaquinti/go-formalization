package main

import (
	"fmt"
	"image"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var modulus = new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)

func adjust(a, b int, op func(*big.Int, *big.Int, *big.Int) *big.Int) int {
	value := op(new(big.Int), big.NewInt(int64(a)), big.NewInt(int64(b)))
	return int(int64(value.Mod(value, modulus).Uint64()))
}

func pointMod(point image.Point, rect image.Rectangle) (result image.Point, panicked bool) {
	defer func() {
		if raised := recover(); raised != nil {
			if failure, ok := raised.(runtime.Error); ok && failure.Error() == "runtime error: integer divide by zero" {
				panicked = true
				return
			}
			panic(raised)
		}
	}()
	return point.Mod(rect), false
}

func main() {
	var input strings.Builder
	var rows []string
	pointText := func(p image.Point) string { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }
	record := func(p image.Point, r image.Rectangle) {
		profile := fmt.Sprintf("%d %d %d %d %d %d %d", strconv.IntSize, p.X, p.Y, r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
		wantPoint := pointText(p)
		wantRectangle := pointText(r.Min) + "-" + pointText(r.Max)
		if p.String() != wantPoint || r.String() != wantRectangle {
			log.Fatalf("%s: wrong formatting (%q, %q)", profile, p.String(), r.String())
		}
		dx := adjust(r.Max.X, r.Min.X, (*big.Int).Sub)
		dy := adjust(r.Max.Y, r.Min.Y, (*big.Int).Sub)
		got, panicked := pointMod(p, r)
		wantMod := "panic"
		if dx != 0 && dy != 0 {
			axis := func(value, lower, span int) int {
				offset := adjust(value, lower, (*big.Int).Sub)
				rem := adjust(offset, span, (*big.Int).Rem)
				if rem < 0 {
					rem = adjust(rem, span, (*big.Int).Add)
				}
				return adjust(lower, rem, (*big.Int).Add)
			}
			want := image.Point{X: axis(p.X, r.Min.X, dx), Y: axis(p.Y, r.Min.Y, dy)}
			wantMod = pointText(want)
			if panicked || got != want {
				log.Fatalf("%s: Mod=%v panic=%t, want %v", profile, got, panicked, want)
			}
		} else if !panicked {
			log.Fatalf("%s: Mod did not panic for zero span", profile)
		}
		fmt.Fprintln(&input, profile)
		rows = append(rows, wantPoint+" | "+wantRectangle+" | "+wantMod)
	}
	for _, x := range []int{math.MinInt, -3, -1, 0, 1, 3, math.MaxInt} {
		for _, lo := range []int{math.MinInt, -2, 0, 2, math.MaxInt} {
			for _, hi := range []int{math.MinInt, -2, 0, 2, math.MaxInt} {
				record(image.Point{X: x, Y: ^x}, image.Rectangle{Min: image.Point{X: lo, Y: hi}, Max: image.Point{X: hi, Y: lo}})
			}
		}
	}
	record(image.Point{X: math.MinInt}, image.Rect(math.MaxInt-3, 0, math.MaxInt, 1))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		point := func() image.Point { return image.Point{X: int(random.Uint64()), Y: int(random.Uint64())} }
		for range 16800 {
			record(point(), image.Rectangle{Min: point(), Max: point()})
		}
	}
	for i, got := range check.LeanRows("godiff-image-point-mod-string", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per point mod and string method matched in Go and Lean\n", len(rows))
}
