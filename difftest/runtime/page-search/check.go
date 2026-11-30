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
	Need, Start uint
	Words       [8]uint64
	Want        string
}

func main() {
	f, err := os.CreateTemp("", "golean-page-search-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Need, " ", c.Start)
			for _, word := range c.Words {
				fmt.Fprint(&input, " ", word)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-page-search", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	patterns := [][8]uint64{
		{},
		{math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64},
		{1, 0x8000000000000000, 0x5555555555555555, 0xaaaaaaaaaaaaaaaa, 0, 7, math.MaxUint64 - 1, math.MaxUint64},
		{0x7fffffffffffffff, 0, 0, 0xfffffffffffffffe, math.MaxUint64, 0, 0, 0},
	}
	var boundaries []fixture
	for _, pattern := range patterns {
		for _, start := range []uint{0, 1, 63, 64, 65, 447, 448, 511, 512, 513} {
			for _, need := range []uint{1, 2, 63, 64, 65, 127, 128, 129, 511, 512, 513, math.MaxUint} {
				boundaries = append(boundaries, fixture{Need: need, Start: start, Words: pattern})
			}
		}
	}
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 8 {
			rows := make([]fixture, 2500)
			for i := range rows {
				c := fixture{Need: uint(1 + rng.Intn(520)), Start: uint(rng.Intn(520))}
				for j := range c.Words {
					switch i % 4 {
					case 0:
						c.Words[j] = rng.Uint64()
					case 1:
						if rng.Intn(3) == 0 {
							c.Words[j] = math.MaxUint64
						} else if rng.Intn(3) == 0 {
							c.Words[j] = rng.Uint64()
						}
					case 2:
						c.Words[j] = uint64(1) << rng.Intn(64)
					case 3:
						c.Words[j] = rng.Uint64() | rng.Uint64() | rng.Uint64()
					}
				}
				rows[i] = c
			}
			batch(rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_PAGE_SEARCH", f.Name()))
	const dir = "difftest/runtime/page-search/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPageSearch", dir+"export_test.go", dir+"search_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
