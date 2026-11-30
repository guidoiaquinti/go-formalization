package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/bits"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Bits, Bad            int
	Frequencies, Offsets []uint16
	Want                 string
}

func minDepth(freq []uint16) int {
	count := 0
	for _, n := range freq {
		if n != 0 {
			count++
		}
	}
	return max(1, bits.Len(uint(max(count-1, 0))))
}

func main() {
	var cases []fixture
	for _, size := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 19, 29, 30, 31, 32, 63, 64, 65, 126, 127, 128, 129, 255, 256, 257, 285, 286} {
		for _, mode := range []int{0, 1, 2, 3, 4, 5} {
			data := make([]uint16, size)
			for i := range data {
				switch mode {
				case 0:
					data[i] = 1
				case 1:
					data[i] = uint16(i%4 + 1)
				case 2:
					if i%3 != 0 {
						data[i] = uint16(1 << (i % 14))
					}
				case 3:
					data[i] = 65535 - uint16(i)
				case 4:
					if i%3 == 0 {
						data[i] = uint16(i + 1)
					}
				default:
					if i == 0 || i == size-1 {
						data[i] = 65535
					}
				}
			}
			minimum := minDepth(data)
			for _, width := range []int{minimum, min(minimum+1, 15), 15} {
				for bad := range 2 {
					offsetCount := min(size, 30)
					cases = append(cases, fixture{Bits: width, Bad: bad, Frequencies: data, Offsets: data[:offsetCount]})
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		makeFreq := func(n, kind int) []uint16 {
			result := make([]uint16, n)
			for i := range result {
				if random.Intn(5) == 0 {
					continue
				}
				if kind == 0 {
					result[i] = uint16(1 + random.Intn(8))
				} else {
					result[i] = uint16(random.Uint32())
				}
			}
			return result
		}
		for i := range 20_000 {
			n := random.Intn(28)
			if i%15 == 0 {
				n = random.Intn(287)
			}
			freq := makeFreq(n, i%2)
			minimum := minDepth(freq)
			width := minimum + random.Intn(16-minimum)
			bad := 0
			if i%101 == 0 {
				bad = 1
			}
			cases = append(cases, fixture{Bits: width, Bad: bad, Frequencies: freq, Offsets: makeFreq(random.Intn(31), i%2)})
		}
	}
	file, err := os.CreateTemp("", "golean-flate-huffman-generation")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for start := 0; start < len(cases); start += 1000 {
		block := cases[start:min(start+1000, len(cases))]
		var input bytes.Buffer
		for _, c := range block {
			fmt.Fprintf(&input, "%d %d %d", c.Bits, c.Bad, len(c.Frequencies))
			for _, list := range [][]uint16{c.Frequencies, c.Offsets} {
				for _, n := range list {
					fmt.Fprintf(&input, " %d", n)
				}
			}
			input.WriteByte('\n')
		}
		for i, lean := range check.LeanRows("godiff-flate-huffman-generation", len(block), &input) {
			c := block[i]
			c.Want = lean
			must(encoder.Encode(c))
		}
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_HUFFMAN_GENERATION", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanHuffmanGeneration",
		"difftest/compress/flate/huffman-generation/testdata/huffman_generation_test.go"))
	fmt.Printf("%d Huffman generation cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
