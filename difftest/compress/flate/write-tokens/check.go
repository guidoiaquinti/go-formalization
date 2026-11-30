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
	Bits                             uint64
	NBits, NBytes, Error, Sink, Salt int
	Tokens                           []uint32
	Want                             string
}

func match(length, offset int) uint32 {
	code := 0
	for base := 1; base <= offset; base *= 2 {
		code += 2
	}
	if offset < 4 {
		code = offset
	} else {
		code -= 2
		part := 1 << (code/2 - 1)
		code += (offset / part) % 2
	}
	return 1<<30 | uint32(length)<<22 | uint32(code)<<16 | uint32(offset)
}

func main() {
	var cases []fixture
	for index := range 256 {
		for _, offset := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 127, 128, 255, 256, 16384, 24576, 32767} {
			cases = append(cases, fixture{Bits: 255, NBits: 8, NBytes: 240, Salt: index % 15, Tokens: []uint32{uint32(index), match(index, offset), 256}})
		}
	}
	for _, length := range []int{0, 1, 2, 41, 128, 655, 900} {
		for _, nbits := range []int{0, 47} {
			for _, queued := range []int{0, 240, 245} {
				for sink := range 3 {
					for _, initialError := range []int{0, 2} {
						for eob := range 2 {
							var words []uint32
							for i := range length {
								words = append(words, match(i%256, 32767-i))
							}
							if eob != 0 {
								words = append(words, 256)
							}
							cases = append(cases, fixture{Bits: 1<<nbits - 1, NBits: nbits, NBytes: queued, Error: initialError, Sink: sink, Salt: queued % 19, Tokens: words})
						}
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
			c := fixture{Bits: random.Uint64() & (1<<nbits - 1), NBits: nbits, NBytes: random.Intn(246), Sink: random.Intn(3), Salt: random.Intn(50)}
			if i%23 == 0 {
				c.Error = 2
			}
			for range random.Intn(25) {
				if random.Intn(3) == 0 {
					c.Tokens = append(c.Tokens, uint32(random.Intn(256)))
				} else {
					c.Tokens = append(c.Tokens, match(random.Intn(256), random.Intn(32768)))
				}
			}
			if i%2 == 0 {
				c.Tokens = append(c.Tokens, 256)
			}
			cases = append(cases, c)
		}
	}
	file, err := os.CreateTemp("", "golean-flate-token-writer")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 2000 {
		block := cases[start:min(start+2000, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d", c.Bits, c.NBits, c.NBytes, c.Error, c.Sink, c.Salt)
			for _, word := range c.Tokens {
				fmt.Fprintf(&input, " %d", word)
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-flate-token-writer", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_TOKEN_WRITER", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanTokenWriter",
		"difftest/compress/flate/write-tokens/testdata/token_writer_test.go",
		"difftest/compress/flate/dynamic-header/testdata/dynamic_header_test.go"))
	fmt.Printf("%d token writer cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
