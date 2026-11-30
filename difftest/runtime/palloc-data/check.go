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
	Index, Count uint
	Scavenged    [8]uint64
	Words        [8]uint64
	Want         string
}

func main() {
	f, err := os.CreateTemp("", "golean-palloc-data-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Index, " ", c.Count)
			for _, word := range c.Words {
				fmt.Fprint(&input, " ", word)
			}
			for _, word := range c.Scavenged {
				fmt.Fprint(&input, " ", word)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-palloc-data", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	patterns := [][8]uint64{
		{},
		{math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64, math.MaxUint64},
		{1, 0x8000000000000000, 0x5555555555555555, 0xaaaaaaaaaaaaaaaa, 0, 7, math.MaxUint64 - 1, math.MaxUint64},
	}
	var boundaries []fixture
	for _, pattern := range patterns {
		for _, index := range []uint{0, 1, 62, 63, 64, 65, 127, 128, 447, 448, 510, 511} {
			for _, count := range []uint{1, 2, 63, 64, 65, 512 - index} {
				if index+count > 512 {
					continue
				}
				for _, scavenged := range patterns {
					boundaries = append(boundaries, fixture{Index: index, Count: count, Scavenged: scavenged, Words: pattern})
				}
			}
		}
	}
	fmt.Printf("%d boundary bitmap fixtures\n", len(boundaries))
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 8 {
			rows := make([]fixture, 2500)
			for i := range rows {
				idx := rng.Intn(512)
				c := fixture{Index: uint(idx), Count: uint(1 + rng.Intn(512-idx))}
				for j := range c.Words {
					c.Words[j], c.Scavenged[j] = rng.Uint64(), rng.Uint64()
				}
				rows[i] = c
			}
			batch(rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_PALLOC_DATA", f.Name()))
	const dir = "difftest/runtime/palloc-data/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPallocData", dir+"export_test.go", dir+"data_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
