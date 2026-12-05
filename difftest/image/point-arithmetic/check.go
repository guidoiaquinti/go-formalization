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

func divide(p image.Point, k int) (out image.Point, panicked bool) {
	defer func() {
		if raised := recover(); raised != nil {
			if failure, ok := raised.(runtime.Error); ok && failure.Error() == "runtime error: integer divide by zero" {
				panicked = true
				return
			}
			panic(raised)
		}
	}()
	return p.Div(k), false
}

var modulus = new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)

func apply(x, y int, operation func(*big.Int, *big.Int, *big.Int) *big.Int) int {
	out := new(big.Int)
	operation(out, big.NewInt(int64(x)), big.NewInt(int64(y)))
	out.Mod(out, modulus)
	return int(int64(out.Uint64()))
}

func main() {
	var input strings.Builder
	var rows []string
	render := func(p image.Point) string { return fmt.Sprintf("%d %d", p.X, p.Y) }
	record := func(x, y, qx, qy, k int) {
		profile := fmt.Sprintf("%d %d %d %d %d %d", strconv.IntSize, x, y, qx, qy, k)
		p, q := image.Point{X: x, Y: y}, image.Point{X: qx, Y: qy}
		wantAdd := image.Point{X: apply(x, qx, (*big.Int).Add), Y: apply(y, qy, (*big.Int).Add)}
		wantSub := image.Point{X: apply(x, qx, (*big.Int).Sub), Y: apply(y, qy, (*big.Int).Sub)}
		wantMul := image.Point{X: apply(x, k, (*big.Int).Mul), Y: apply(y, k, (*big.Int).Mul)}
		if got := image.Pt(x, y); got != p {
			log.Fatalf("%s: Pt=%v, want %v", profile, got, p)
		}
		if got := p.Add(q); got != wantAdd {
			log.Fatalf("%s: Add=%v, want %v", profile, got, wantAdd)
		}
		if got := p.Sub(q); got != wantSub {
			log.Fatalf("%s: Sub=%v, want %v", profile, got, wantSub)
		}
		if got := p.Mul(k); got != wantMul {
			log.Fatalf("%s: Mul=%v, want %v", profile, got, wantMul)
		}
		div := "panic"
		gotDiv, panicked := divide(p, k)
		if k != 0 {
			want := image.Point{X: apply(x, k, (*big.Int).Quo), Y: apply(y, k, (*big.Int).Quo)}
			if panicked || gotDiv != want {
				log.Fatalf("%s: Div=%v panic=%t, want %v", profile, gotDiv, panicked, want)
			}
			div = render(want)
		} else if !panicked {
			log.Fatalf("%s: Div did not panic for zero", profile)
		}
		fmt.Fprintln(&input, profile)
		rows = append(rows, strings.Join([]string{render(p), render(wantAdd), render(wantSub), render(wantMul), div}, " | "))
	}
	boundaries := []int{math.MinInt, math.MinInt + 1, -3, -1, 0, 1, 3, math.MaxInt - 1, math.MaxInt}
	for _, x := range boundaries {
		for _, y := range boundaries {
			for _, k := range boundaries {
				record(x, y, y, x, k)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for range 16800 {
			record(int(random.Uint64()), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()), int(random.Uint64()))
		}
	}
	for i, got := range check.LeanRows("godiff-image-point-arithmetic", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per point operation matched in Go and Lean (int%d)\n", len(rows), strconv.IntSize)
}
