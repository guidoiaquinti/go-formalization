package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Word   uint64
	Narrow uint32
	Sign   int
}

func main() {
	f, err := os.CreateTemp("", "golean-internal-strconv-float")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	out := bufio.NewWriter(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, c.Word, c.Narrow, c.Sign)
		}
		for i, got := range check.LeanRows("godiff-internal-strconv-float-deps", len(cases), &input) {
			c := cases[i]
			nan := ((c.Word>>52)&2047) == 2047 && c.Word%(1<<52) != 0
			inf := uint64(0x7ff0000000000000)
			if c.Sign < 0 {
				inf += 1 << 63
			}
			want := fmt.Sprintf("%d %d %d %d %t %d %d", c.Word, c.Narrow, c.Word, c.Narrow, nan, inf, uint64(0x7ff8000000000001))
			if got != want {
				log.Fatalf("%s row %d: Lean %q expected %q", label, i, got, want)
			}
			_, err := fmt.Fprintln(out, c.Word, c.Narrow, c.Sign, want)
			must(err)
		}
		fmt.Printf("%s: %d Lean float-helper rows agree\n", label, len(cases))
	}
	wide := []uint64{0, 1, 0x000fffffffffffff, 0x0010000000000000, 0x3ff0000000000000, 0x7fefffffffffffff,
		0x7ff0000000000000, 0x7ff0000000000001, 0x7ff7ffffffffffff, 0x7ff8000000000000, 0x7ff8123456789abc, 0x7fffffffffffffff}
	narrow := []uint32{0, 1, 0x007fffff, 0x00800000, 0x3f800000, 0x7f7fffff,
		0x7f800000, 0x7f800001, 0x7fbfffff, 0x7fc00000, 0x7fc12345, 0x7fffffff}
	var fixed []fixture
	for _, x := range wide {
		for _, y := range narrow {
			for signs := range 4 {
				for _, s := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
					fixed = append(fixed, fixture{x | (uint64(signs&1) << 63), y | (uint32(signs>>1) << 31), s})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			cases := make([]fixture, 5000)
			for i := range cases {
				x, y := r.Uint64(), r.Uint32()
				if i%3 == 0 {
					x |= 0x7ff0000000000000
				}
				if i%3 == 1 {
					y |= 0x7f800000
				}
				cases[i] = fixture{x, y, int(r.Uint64())}
			}
			compare(fmt.Sprintf("seed %d block %d", seed, block), cases)
		}
	}
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_STRCONV_FLOAT_DEPS_ROWS", f.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanFloatDeps", "difftest/internal/strconv/float-deps/testdata/bridge_test.go",
		"difftest/internal/strconv/float-deps/testdata/float_deps_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
