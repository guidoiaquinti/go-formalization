package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
	"github.com/guidoiaquinti/go-formalization/difftest/internal/deflatefixture"
)

type fixture struct {
	Prior, Failure, Width, Offset, Sticky int
	Bits                                  uint32
	Pending                               []byte
	Lengths                               []int
	Want                                  string
}

func makeHeader(used []int, nlit, ndist, mode int) []byte {
	p := new(deflatefixture.BitStream)
	deflatefixture.AppendHeader(p, used, nlit, ndist, mode)
	return p.Data
}

func codes(nlit, ndist, style int) []int {
	lens := make([]int, nlit+ndist)
	switch style {
	case 0:
		lens[256] = 1
	case 1:
		lens[65], lens[256] = 1, 1
	case 2:
		lens[65], lens[128], lens[175], lens[256] = 2, 2, 2, 2
	default:
		lens[252], lens[253], lens[254], lens[255], lens[256] = 3, 3, 3, 3, 1
	}
	lens[nlit] = 1
	if ndist > 1 && style%2 == 1 {
		lens[nlit+1] = 1
	}
	return lens
}

func preload(input []byte, width, mode int) fixture {
	var value uint32
	for i, v := range input[:width/8] {
		value |= uint32(v) << (8 * i)
	}
	return fixture{Width: width, Bits: value, Prior: mode % 2, Failure: 1 + (mode/2)%2, Offset: 17, Sticky: 4 * (mode % 2), Pending: input[width/8:]}
}

func main() {
	var cases []fixture
	for _, nlit := range []int{257, 258, 280, 286} {
		for _, ndist := range []int{1, 2, 19, 30} {
			for style := range 4 {
				for form := range 3 {
					lens := codes(nlit, ndist, style)
					encoded := makeHeader(lens, nlit, ndist, form)
					for _, width := range []int{0, 8, 16, 24} {
						for mode := range 4 {
							c := preload(encoded, width, mode)
							c.Lengths = lens
							cases = append(cases, c)
							for _, end := range []int{width / 8, min(len(encoded), width/8+1), len(encoded) - 1} {
								if end >= width/8 {
									cases = append(cases, preload(encoded[:end], width, mode))
								}
							}
						}
					}
				}
			}
		}
	}
	for nlit := 286; nlit <= 288; nlit++ {
		for ndist := 30; ndist <= 32; ndist++ {
			for _, width := range []int{0, 8, 16} {
				p := new(deflatefixture.BitStream)
				p.Put(nlit-257, 5)
				p.Put(ndist-1, 5)
				p.Put(0, 4)
				cases = append(cases, preload(p.Data, width, 0))
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			if i%37 == 0 {
				nlit, ndist := 257+random.Intn(30), 1+random.Intn(30)
				lens := codes(nlit, ndist, random.Intn(4))
				encoded := makeHeader(lens, nlit, ndist, 1+random.Intn(2))
				c := preload(encoded, 8*random.Intn(4), random.Intn(4))
				c.Lengths = lens
				cases = append(cases, c)
				continue
			}
			data := make([]byte, random.Intn(37))
			_, err := random.Read(data)
			must(err)
			width := random.Intn(24)
			cases = append(cases, fixture{Prior: random.Intn(2), Failure: 1 + random.Intn(2), Width: width, Offset: random.Intn(20),
				Sticky: 4 * random.Intn(2), Bits: random.Uint32() & uint32(1<<width-1), Pending: data})
		}
	}
	file, err := os.CreateTemp("", "golean-huffman-header")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 700 {
		block := cases[start:min(start+700, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d %d %d %d", c.Prior, c.Failure, c.Bits, c.Width, c.Offset, c.Sticky)
			for _, n := range c.Pending {
				fmt.Fprintf(&input, " %d", n)
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-flate-huffman-header", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_FLATE_HUFFMAN_HEADER", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanHuffmanHeader",
		"difftest/compress/flate/huffman-header/testdata/huffman_header_test.go",
		"difftest/compress/flate/huffman-decoding/testdata/huffman_decoding_test.go"))
	fmt.Printf("%d Huffman header cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
