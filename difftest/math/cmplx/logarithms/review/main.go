package main

import (
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func profiles() (hypot, atan int) {
	switch runtime.GOARCH {
	case "arm64":
		return 1, 1
	case "amd64":
		info, ok := debug.ReadBuildInfo()
		if !ok {
			log.Fatal("cannot determine Atan2 build profile")
		}
		for _, setting := range info.Settings {
			if setting.Key == "GOAMD64" && (setting.Value == "v3" || setting.Value == "v4") {
				return 0, 1
			}
		}
		return 0, 0
	default:
		log.Fatalf("unmodeled Hypot, Atan2 and Log architecture %s", runtime.GOARCH)
		return 0, 0
	}
}

func observe(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	return strconv.FormatUint(math.Float64bits(f), 10)
}

func main() {
	hypot, atan := profiles()
	nz := math.Copysign(0, -1)
	inf := math.Inf(1)
	nan := math.NaN()
	scale := math.Float64frombits(0x3fdbcb7b1526e50e)
	cases := []struct{ x, y, re, im float64 }{
		{0, 0, -inf, 0},
		{0, nz, -inf, nz},
		{nz, 0, -inf, math.Pi},
		{nz, nz, -inf, -math.Pi},
		{1, nz, 0, nz},
		{-1, 0, 0, math.Pi},
		{-1, nz, 0, -math.Pi},
		{0, 1, 0, math.Pi / 2},
		{0, -1, 0, -math.Pi / 2},
		{-inf, -inf, inf, -3 * math.Pi / 4},
		{inf, nan, inf, nan},
		{nan, 1, nan, nan},
		{0.5, 0, -math.Ln2, 0},
		{2, nz, math.Ln2, nz},
		{3, 4, math.Log(5), math.Atan2(4, 3)},
		{-12, -5, math.Log(13), math.Atan2(-5, -12)},
	}
	render := func(z complex128) string { return observe(real(z)) + " " + observe(imag(z)) }
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		z := complex(c.x, c.y)
		wants[i] = render(complex(c.re, c.im)) + " | " + render(complex(scale*c.re, scale*c.im))
		got := render(cmplx.Log(z)) + " | " + render(cmplx.Log10(z))
		if got != wants[i] {
			log.Fatalf("Go Log/Log10 case %d got %q, want %q", i, got, wants[i])
		}
		fmt.Fprintln(&input, hypot, atan, math.Float64bits(c.x), math.Float64bits(c.y))
	}
	for i, got := range check.LeanRows("godiff-cmplx-logarithms", len(cases), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("Lean Log/Log10 case %d got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Log and Log10 component controls agreed\n", len(cases))
}
