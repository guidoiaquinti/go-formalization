package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var modulus = new(big.Int).Lsh(big.NewInt(1), strconv.IntSize)
var midpoint = new(big.Int).Rsh(new(big.Int).Set(modulus), 1)

func normalize(value *big.Int) int {
	value.Mod(value, modulus)
	if value.Cmp(midpoint) >= 0 {
		value.Sub(value, modulus)
	}
	return int(value.Int64())
}

func add(a, b int) int {
	return normalize(new(big.Int).Add(big.NewInt(int64(a)), big.NewInt(int64(b))))
}
func sub(a, b int) int {
	return normalize(new(big.Int).Sub(big.NewInt(int64(a)), big.NewInt(int64(b))))
}

func insetAxis(lo, hi, n int) (int, int) {
	if sub(hi, lo) < add(n, n) {
		center := add(lo, hi) / 2
		return center, center
	}
	return add(lo, n), sub(hi, n)
}

func main() {
	var input strings.Builder
	var rows []string
	render := func(r image.Rectangle) string { return fmt.Sprintf("%d %d %d %d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y) }
	record := func(r image.Rectangle, p image.Point, n int) {
		profile := fmt.Sprintf("%d %s %d %d %d", strconv.IntSize, render(r), p.X, p.Y, n)
		translate := func(v image.Point, adjust func(int, int) int) image.Point {
			return image.Point{X: adjust(v.X, p.X), Y: adjust(v.Y, p.Y)}
		}
		wantAdd := image.Rectangle{Min: translate(r.Min, add), Max: translate(r.Max, add)}
		wantSub := image.Rectangle{Min: translate(r.Min, sub), Max: translate(r.Max, sub)}
		x0, x1 := insetAxis(r.Min.X, r.Max.X, n)
		y0, y1 := insetAxis(r.Min.Y, r.Max.Y, n)
		wantInset := image.Rectangle{Min: image.Point{X: x0, Y: y0}, Max: image.Point{X: x1, Y: y1}}
		kind := "transparent"
		var expectedColor color.Color = color.Transparent
		var channel uint16
		if p.X >= r.Min.X && p.X < r.Max.X && p.Y >= r.Min.Y && p.Y < r.Max.Y {
			kind, expectedColor, channel = "opaque", color.Opaque, 65535
		}
		wantRGBA := color.RGBA64{R: channel, G: channel, B: channel, A: channel}
		if got := r.Add(p); got != wantAdd {
			log.Fatalf("%s: Add=%v, want %v", profile, got, wantAdd)
		}
		if got := r.Sub(p); got != wantSub {
			log.Fatalf("%s: Sub=%v, want %v", profile, got, wantSub)
		}
		if got := r.Inset(n); got != wantInset {
			log.Fatalf("%s: Inset=%v, want %v", profile, got, wantInset)
		}
		if got := r.At(p.X, p.Y); got != expectedColor {
			log.Fatalf("%s: At=%v, want %v", profile, got, expectedColor)
		}
		if got := r.RGBA64At(p.X, p.Y); got != wantRGBA {
			log.Fatalf("%s: RGBA64At=%v, want %v", profile, got, wantRGBA)
		}
		if got := r.Bounds(); got != r {
			log.Fatalf("%s: Bounds=%v, want %v", profile, got, r)
		}
		if got := r.ColorModel(); got != color.Alpha16Model {
			log.Fatalf("%s: ColorModel=%v, want Alpha16Model", profile, got)
		}
		fmt.Fprintln(&input, profile)
		rows = append(rows, fmt.Sprintf("%s | %s | %s | %s %d %d %d %d | %s 16", render(wantAdd), render(wantSub), render(wantInset), kind, channel, channel, channel, channel, render(r)))
	}
	rect := func(x0, y0, x1, y1 int) image.Rectangle {
		return image.Rectangle{Min: image.Point{X: x0, Y: y0}, Max: image.Point{X: x1, Y: y1}}
	}
	boundaries := []int{math.MinInt, math.MinInt + 1, -3, -1, 0, 1, 3, math.MaxInt - 1, math.MaxInt}
	for _, lo := range boundaries {
		for _, hi := range boundaries {
			for _, n := range boundaries {
				record(rect(lo, hi, hi, lo), image.Point{X: n, Y: lo}, n)
				record(rect(lo, lo, hi, hi), image.Point{X: lo, Y: hi}, n)
				record(rect(lo, lo, hi, hi), image.Point{X: lo, Y: lo}, n)
			}
		}
	}
	record(image.Rect(math.MaxInt-2, 0, math.MaxInt, 4), image.Point{}, 2)
	record(image.Rect(0, 0, 1, 1), image.Point{}, math.MaxInt)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		value := func() int { return int(random.Uint64()) }
		for range 16800 {
			record(rect(value(), value(), value(), value()), image.Point{X: value(), Y: value()}, value())
		}
	}
	for i, got := range check.LeanRows("godiff-image-rectangle-transforms", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("%d cases per rectangle transform or image method matched in Go and Lean\n", len(rows))
}
