package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Bits                                                    uint64
	NBits, NBytes, OldSink, Error, Previous, Wrote, Penalty int
	Literals, Offsets, Count, EOF, NewSink                  int
	Codes                                                   [19]uint32
	Stream                                                  []int
	Want                                                    string
}

func main() {
	var cases []fixture
	for _, nbits := range []int{0, 1, 31, 32, 44, 45, 47} {
		for _, queued := range []int{0, 234, 240, 245} {
			for _, eof := range []int{0, 1} {
				for _, count := range []int{4, 5, 18, 19} {
					for _, status := range []int{0, 2} {
						c := fixture{NBits: nbits, NBytes: queued, Bits: 1<<nbits - 1, Error: status, Previous: 17, Wrote: 1,
							Penalty: 23, Literals: 286, Offsets: 30, Count: count, EOF: eof, OldSink: queued % 3, NewSink: 2}
						for i := range c.Codes {
							c.Codes[i] = uint32(i%8)<<8 | 3
						}
						for range 32 {
							c.Stream = append(c.Stream, 16, 3, 17, 7, 18, 127, 15, 0, 0, 0)
						}
						cases = append(cases, c)
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			nbits := random.Intn(48)
			c := fixture{NBits: nbits, NBytes: random.Intn(246), Bits: random.Uint64() & (1<<nbits - 1),
				Previous: random.Intn(300), Wrote: random.Intn(2), Penalty: random.Intn(50), Literals: 257 + random.Intn(30),
				Offsets: 1 + random.Intn(30), Count: 4 + random.Intn(16), EOF: random.Intn(2), OldSink: random.Intn(3), NewSink: random.Intn(3)}
			if i%11 == 0 {
				c.Error = 2
			}
			for j := range c.Codes {
				width := random.Intn(8)
				c.Codes[j] = uint32(random.Intn(1<<width))<<8 | uint32(width)
			}
			for range random.Intn(36) {
				symbol := random.Intn(19)
				extra := 0
				if symbol >= 16 {
					extra = random.Intn(1 << []int{2, 3, 7}[symbol-16])
				}
				c.Stream = append(c.Stream, symbol, extra)
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d",
			c.Bits, c.NBits, c.NBytes, c.OldSink, c.Error, c.Previous, c.Wrote, c.Penalty, c.Literals, c.Offsets, c.Count, c.EOF, c.NewSink)
		for _, value := range c.Codes {
			fmt.Fprintf(&input, " %d", value)
		}
		for _, value := range c.Stream {
			fmt.Fprintf(&input, " %d", value)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-flate-dynamic-header")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-flate-dynamic-header", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_DYNAMIC_HEADER", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanDynamicHeader",
		"difftest/compress/flate/dynamic-header/testdata/dynamic_header_test.go"))
	fmt.Printf("%d dynamic header cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
