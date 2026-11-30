package main

import (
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
	Frequencies [19]uint16
	Codes       [19]uint32
	Want        string
}

func expected(c fixture) string {
	// Positions in the DEFLATE code-length alphabet, indexed by symbol.
	positions := [19]int{3, 17, 15, 13, 11, 9, 7, 5, 4, 6, 8, 10, 12, 14, 16, 18, 0, 1, 2}
	total := 0
	num := 4
	for symbol, frequency := range c.Frequencies {
		if frequency != 0 {
			num = max(num, positions[symbol]+1)
		}
		total += int(frequency) * int(c.Codes[symbol]%256)
	}
	extra := 2*int(c.Frequencies[16]) + 3*int(c.Frequencies[17]) + 7*int(c.Frequencies[18])
	return fmt.Sprintf("%d %d %d", num, 17+3*num+total+extra, num)
}

func main() {
	cases := []fixture{{}}
	for index := range 19 {
		for _, frequency := range []uint16{1, 2, math.MaxUint16} {
			for _, length := range []uint32{0, 1, 7, 15, 255} {
				var c fixture
				c.Frequencies[index] = frequency
				c.Codes[index] = 0xf0000100 + length
				cases = append(cases, c)
			}
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			var c fixture
			for j := range c.Frequencies {
				if random.Intn(i%10+1) == 0 {
					c.Frequencies[j] = uint16(random.Uint32())
				}
				c.Codes[j] = random.Uint32()
			}
			cases = append(cases, c)
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		for i, n := range c.Frequencies {
			if i > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, n)
		}
		for _, code := range c.Codes {
			fmt.Fprint(&input, " ", code)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-flate-codegen-header")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-flate-codegen-header", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("row %d: Lean got %q, want %q for %+v", i, lean, c.Want, c)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_CODEGEN_HEADER", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanCodegenHeader",
		"difftest/compress/flate/codegen-header/testdata/codegen_header_test.go"))
	fmt.Printf("%d rows agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
