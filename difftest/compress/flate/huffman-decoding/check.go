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
	Fixed                                bool
	Mode, Failure, Width, Offset, Sticky int
	Bits                                 uint32
	Lengths, Pending                     []int
	Want                                 string
}

func chain(depth int) []int {
	var lens []int
	for d := 1; d < depth; d++ {
		lens = append(lens, d)
	}
	return append(lens, depth, depth)
}

func main() {
	var lengths [][]int
	lengths = append(lengths, nil, []int{0}, []int{0, 0, 0}, []int{0, 1, 0}, []int{1, 1}, []int{1, 1, 1}, []int{2, 2}, []int{15})
	for depth := 1; depth <= 15; depth++ {
		lengths = append(lengths, chain(depth))
	}
	fixedCodes := make([]int, 288)
	for i := range fixedCodes {
		switch {
		case i < 144:
			fixedCodes[i] = 8
		case i < 256:
			fixedCodes[i] = 9
		case i < 280:
			fixedCodes[i] = 7
		default:
			fixedCodes[i] = 8
		}
	}
	lengths = append(lengths, fixedCodes)
	cases := []fixture{{Fixed: true}}
	for _, lens := range lengths {
		for mode := range 3 {
			for _, width := range []int{0, 1, 7, 8, 9, 14, 15, 21, 31} {
				for failure := 1; failure <= 2; failure++ {
					for _, pending := range [][]int{nil, {0}, {255}, {255, 127}} {
						cases = append(cases, fixture{Mode: mode, Width: width, Offset: 17, Failure: failure,
							Lengths: lens, Pending: pending, Bits: uint32(1<<width - 1), Sticky: 4 * (mode % 2)})
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			var lens []int
			switch i % 4 {
			case 0:
				lens = []int{1, 1}
				for splits := random.Intn(26); splits > 0; splits-- {
					j := random.Intn(len(lens))
					if lens[j] < 15 {
						lens[j]++
						lens = append(lens, lens[j])
					}
				}
				for range random.Intn(5) {
					lens = append(lens, 0)
				}
				random.Shuffle(len(lens), func(a, b int) { lens[a], lens[b] = lens[b], lens[a] })
			case 1:
				lens = chain(1 + random.Intn(15))
				random.Shuffle(len(lens), func(a, b int) { lens[a], lens[b] = lens[b], lens[a] })
			case 2:
				lens = make([]int, random.Intn(25))
				for j := range lens {
					lens[j] = random.Intn(16)
				}
			default:
				lens = lengths[random.Intn(len(lengths)-1)]
			}
			width := random.Intn(26)
			c := fixture{Mode: random.Intn(3), Width: width, Offset: random.Intn(91), Failure: 1 + random.Intn(2),
				Bits: random.Uint32() & uint32(1<<width-1), Lengths: lens, Sticky: 4 * (i % 2)}
			for range random.Intn(5) {
				c.Pending = append(c.Pending, random.Intn(256))
			}
			cases = append(cases, c)
		}
	}
	file, err := os.CreateTemp("", "golean-huffman-decoder")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 1000 {
		block := cases[start:min(start+1000, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			if c.Fixed {
				input.WriteString("0\n")
				continue
			}
			fmt.Fprintf(&input, "1 %d %d %d %d %d %d %d", c.Mode, c.Failure, c.Bits, c.Width, c.Offset, c.Sticky, len(c.Lengths))
			for _, list := range [][]int{c.Lengths, c.Pending} {
				for _, n := range list {
					fmt.Fprintf(&input, " %d", n)
				}
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-flate-huffman-decoding", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HUFFMAN_DECODING", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanHuffmanDecoding",
		"difftest/compress/flate/huffman-decoding/testdata/huffman_decoding_test.go"))
	fmt.Printf("%d Huffman decoding fixtures agree, including %d other boundaries and seeds 17, 2718, 65537\n", len(cases), fixed-1)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
