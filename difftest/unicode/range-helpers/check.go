package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type span struct{ lo, hi, stride uint32 }

func membership(r int64, ranges []span) bool {
	for _, s := range ranges {
		for member := uint64(s.lo); member <= uint64(s.hi); member += uint64(s.stride) {
			if int64(member) == r {
				return true
			}
		}
	}
	return false
}

func run() error {
	var input bytes.Buffer
	var expected []string
	add := func(mode int, r int64, offset int, first, second []span) {
		count := len(first)
		want := "panic"
		if offset < 0 {
			count = -1
		} else {
			in := first
			if mode == 2 {
				if r < 65536 {
					in = first[offset:]
				} else {
					in = second
				}
			}
			want = strconv.FormatBool(membership(r, in))
		}
		fmt.Fprintf(&input, "%d %d %d %d", mode, r, offset, count)
		for _, group := range [][]span{first, second} {
			for _, s := range group {
				fmt.Fprintf(&input, " %d %d %d", s.lo, s.hi, s.stride)
			}
		}
		input.WriteByte('\n')
		expected = append(expected, want)
	}
	for _, width := range []int{0, 1, 18, 19, 25} {
		var bmp, high []span
		for i := range width {
			lo := uint32(250 + 15*i)
			bmp = append(bmp, span{lo, lo + 8, 2})
			high = append(high, span{65536 + lo, 65544 + lo, 2})
		}
		for _, r := range []int64{0, 249, 250, 251, 255, 256, 258, 259, 65535} {
			add(0, r, 0, bmp, nil)
			add(1, r+65536, 0, high, nil)
			add(2, r, min(width, 1), bmp, high)
		}
	}
	add(2, 0, -1, nil, nil)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for sample := range 20_000 {
			count := random.IntN(26)
			bmp, high := make([]span, count), make([]span, count)
			base32 := uint32(65536)
			if sample%4 == 0 {
				base32 = 0xffffe000
			}
			for i := range bmp {
				lo := uint32(10 + 64*i)
				stride := uint32(1 + random.IntN(7))
				bmp[i] = span{lo, lo + 7*stride, stride}
				high[i] = span{base32 + lo, base32 + lo + 7*stride, stride}
			}
			r := int64(random.IntN(1700))
			add(0, r, 0, bmp, nil)
			add(1, r+int64(base32), 0, high, nil)
			if sample%4 == 1 {
				r += 65536
			} else if sample%4 == 2 {
				r = -r
			}
			if base32 != 65536 {
				high = nil
			}
			add(2, r, random.IntN(count+1), bmp, high)
		}
	}
	lean := check.LeanRows("godiff-unicode-range-helpers", len(expected), bytes.NewReader(input.Bytes()))
	f, err := os.CreateTemp("", "golean-range-helpers-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	for i, row := range bytes.Split(input.Bytes(), []byte{'\n'})[:len(expected)] {
		if lean[i] != expected[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, lean[i], expected[i])
		}
		if _, err := fmt.Fprintf(f, "%s %s\n", expected[i], row); err != nil {
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_UNICODE_RANGE_HELPERS", f.Name()); err != nil {
		return err
	}
	const fixture = "difftest/unicode/range-helpers/testdata/ranges_test.go"
	if err := check.TestInPackage("unicode", "TestGoLeanRangeHelpers", fixture, "difftest/unicode/range-helpers/testdata/export_test.go"); err != nil {
		return err
	}
	fmt.Printf("Unicode range helpers: %d Go and Lean cases agreed\n", len(expected))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
