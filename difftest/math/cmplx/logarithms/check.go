package main

import (
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/binary64"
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
	var input strings.Builder
	var expected []string
	appendCase := func(re, im uint64) {
		x, y := math.Float64frombits(re), math.Float64frombits(im)
		z := complex(x, y)
		r, angle := math.Log(math.Hypot(x, y)), math.Atan2(y, x)
		want := observe(r) + " " + observe(angle) + " | " +
			observe(math.Log10E*r) + " " + observe(math.Log10E*angle)
		natural, decimal := cmplx.Log(z), cmplx.Log10(z)
		got := observe(real(natural)) + " " + observe(imag(natural)) + " | " +
			observe(real(decimal)) + " " + observe(imag(decimal))
		if got != want {
			log.Fatalf("input (%#x, %#x): Go returned %q, want %q", re, im, got, want)
		}
		fmt.Fprintln(&input, hypot, atan, re, im)
		expected = append(expected, want)
	}
	words := binary64.Boundaries()
	for _, value := range []float64{-10, -5, -4, -3, -2, 0.1, 2, 3, 4, 5, 10, 100} {
		words = append(words, math.Float64bits(value))
	}
	for _, re := range words {
		for _, im := range words {
			appendCase(re, im)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			re, im := random.Uint64(), random.Uint64()
			switch i % 4 {
			case 1:
				re, im = math.Float64bits(8*random.Float64()-4), math.Float64bits(8*random.Float64()-4)
			case 2:
				re = re&^(uint64(2047)<<52) | im&(uint64(2047)<<52)
			case 3:
				im &= 1<<52 - 1
				im |= (random.Uint64() & (1 << 63))
			}
			appendCase(re, im)
		}
	}
	for i, got := range check.LeanRows("godiff-cmplx-logarithms", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic complex logarithm profiles matched\n", len(expected))
}
