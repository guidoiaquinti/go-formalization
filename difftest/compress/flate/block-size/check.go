package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct {
	Symbol int
	Count  uint16
	Code   uint32
}

type fixture struct {
	Extra   int
	Entries []entry
	Want    string
}

func expected(c fixture) string {
	position := [19]int{3, 17, 15, 13, 11, 9, 7, 5, 4, 6, 8, 10, 12, 14, 16, 18, 0, 1, 2}
	repeat := [19]int{16: 2, 17: 3, 18: 7}
	fixed, dynamic, extras, header, codegens := 3, 0, 0, 17, 4
	for _, e := range c.Entries {
		weight := int(e.Count)
		length := int(e.Code % 256)
		switch {
		case e.Symbol < 286:
			dynamic += weight * length
			switch {
			case e.Symbol < 144:
				fixed += weight * 8
			case e.Symbol < 256:
				fixed += weight * 9
			case e.Symbol < 280:
				fixed += weight * 7
			default:
				fixed += weight * 8
			}
			if 265 <= e.Symbol && e.Symbol < 285 {
				extras += weight * ((e.Symbol - 261) / 4)
			}
		case e.Symbol < 316:
			dynamic += weight * length
			fixed += weight * 5
			extras += weight * max(0, (e.Symbol-286)/2-1)
		default:
			code := e.Symbol - 316
			if weight != 0 {
				codegens = max(codegens, position[code]+1)
			}
			header += weight * (length + repeat[code])
		}
	}
	return fmt.Sprintf("%d %d %d %d %d", dynamic, dynamic+header+3*codegens+c.Extra, codegens, extras, fixed+c.Extra)
}

func main() {
	var cases []fixture
	for _, extra := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		cases = append(cases, fixture{Extra: extra})
	}
	for symbol := range 335 {
		for _, count := range []uint16{1, math.MaxUint16} {
			for _, length := range []uint32{0, 1, 9, 255} {
				cases = append(cases, fixture{Extra: math.MaxInt,
					Entries: []entry{{symbol, count, 0xff014000 + length}}})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			c := fixture{Extra: int(random.Uint64())}
			var seen [335]bool
			for range random.Intn(9) {
				symbol := random.Intn(len(seen))
				if !seen[symbol] {
					c.Entries = append(c.Entries, entry{symbol, uint16(random.Uint32()), random.Uint32()})
					seen[symbol] = true
				}
			}
			cases = append(cases, c)
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Extra)
		for _, e := range c.Entries {
			fmt.Fprint(&input, " ", e.Symbol, " ", e.Count, " ", e.Code)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-flate-block-size")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-flate-block-size", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_BLOCK_SIZE", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanBlockSize",
		"difftest/compress/flate/block-size/testdata/block_size_test.go"))
	fmt.Printf("%d block-size cases agree, including %d boundaries at %d bits and seeds 17, 2718, 65537\n", len(cases), fixed, strconv.IntSize)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
