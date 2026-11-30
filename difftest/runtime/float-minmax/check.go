package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Width int
	X, Y  uint64
	Want  string
}

func expected(width int, x, y uint64) string {
	a, b := math.Float64frombits(x), math.Float64frombits(y)
	if width == 32 {
		a, b = float64(math.Float32frombits(uint32(x))), float64(math.Float32frombits(uint32(y)))
	}
	var low, high uint64
	switch {
	case math.IsNaN(b):
		low, high = y, y
	case math.IsNaN(a):
		low, high = x, x
	case a < b:
		low, high = x, y
	case a > b:
		low, high = y, x
	case a == 0 && math.Signbit(b):
		low, high = y, x
	default:
		low, high = x, y
	}
	return fmt.Sprintf("%d|%d|%d|%d", low, high, low, high)
}

func main() {
	file, err := os.CreateTemp("", "golean-float-minmax-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	for _, width := range []int{32, 64} {
		compare := func(label string, cases []fixture) {
			var input bytes.Buffer
			for i := range cases {
				c := &cases[i]
				c.Width = width
				c.Want = expected(width, c.X, c.Y)
				must(enc.Encode(c))
				fmt.Fprintln(&input, width, c.X, c.Y)
			}
			for i, got := range check.LeanRows("godiff-runtime-float-minmax", len(cases), &input) {
				if c := cases[i]; got != c.Want {
					log.Fatalf("%s width %d (%016x,%016x): Lean = %q, want %q", label, width, c.X, c.Y, got, c.Want)
				}
			}
			fmt.Printf("%s width %d: %d Lean and numeric-oracle pairs\n", label, width, len(cases))
		}
		sign := uint64(1) << (width - 1)
		mask := sign | (sign - 1)
		exponent, one := uint64(0x7f800000), uint64(0x3f800000)
		fractionBits := 23
		if width == 64 {
			exponent, one = 0x7ff0000000000000, 0x3ff0000000000000
			fractionBits = 52
		}
		leastNormal := uint64(1) << fractionBits
		quietBit := leastNormal / 2
		magnitudes := []uint64{0, 1, leastNormal - 1, leastNormal, one - 1, one, one + 1, exponent - 1, exponent, exponent + 1, exponent + quietBit, sign - 1}
		var fixed []fixture
		for _, x := range magnitudes {
			for _, y := range magnitudes {
				for sx := range uint64(2) {
					for sy := range uint64(2) {
						fixed = append(fixed, fixture{X: x + sx*sign, Y: y + sy*sign})
					}
				}
			}
		}
		compare("boundaries", fixed)
		for _, seed := range []int64{17, 2718, 65537} {
			rng := rand.New(rand.NewSource(seed))
			cases := make([]fixture, 20000)
			for i := range cases {
				x, y := rng.Uint64()&mask, rng.Uint64()&mask
				switch i % 5 {
				case 0:
					x |= exponent | 1
				case 1:
					y |= exponent | 1
				case 2:
					x |= exponent | 1
					y |= exponent | 1
				case 3:
					x &= sign
					y &= sign
				}
				cases[i] = fixture{X: x, Y: y}
			}
			compare(fmt.Sprintf("seed=%d", seed), cases)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_RUNTIME_FLOAT_MINMAX", file.Name()))
	const data = "difftest/runtime/float-minmax/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanFloatMinMax", data+"export_test.go", data+"float_minmax_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
