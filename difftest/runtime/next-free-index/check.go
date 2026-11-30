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
	First, Limit uint16
	Cache        uint64
	Bytes        [128]uint8
	Want         string
}

func main() {
	var boundary []fixture
	var occupied, scattered [128]uint8
	for i := range occupied {
		occupied[i], scattered[i] = 0xff, 0xff
	}
	scattered[8], scattered[64], scattered[127] = 0x7f, 0xf7, 0x7f
	for _, first := range []uint16{0, 1, 31, 62, 63, 64, 65, 126, 127, 128, 960, 1023, 1024} {
		for _, limit := range []uint16{first, min(first+1, 1024), min(first+65, 1024), 1024} {
			for _, cache := range []uint64{0, 1, 8, 1 << 63, math.MaxUint64} {
				for _, source := range [][128]uint8{{}, occupied, scattered} {
					boundary = append(boundary, fixture{First: first, Limit: limit, Cache: cache, Bytes: source})
				}
			}
		}
	}
	boundary = append(boundary, fixture{First: 5, Limit: 3})

	f, err := os.CreateTemp("", "golean-next-free-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	const samples, batchSize = 60000, 2500
	must(enc.Encode(len(boundary) + samples))
	run := func(rows []fixture) {
		var input bytes.Buffer
		for _, row := range rows {
			fmt.Fprint(&input, row.First, " ", row.Limit, " ", row.Cache)
			for _, b := range row.Bytes {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-next-free-index", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	run(boundary)
	seeds := [...]int64{17, 2718, 65537}
	for _, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		for range samples / (len(seeds) * batchSize) {
			rows := make([]fixture, batchSize)
			for i := range rows {
				r := &rows[i]
				r.Limit = uint16(rng.Intn(1025))
				r.First = uint16(rng.Intn(int(r.Limit) + 1))
				r.Cache = rng.Uint64() << rng.Intn(65)
				for j := range r.Bytes {
					r.Bytes[j] = uint8(rng.Intn(256))
				}
			}
			run(rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_NEXT_FREE_ROWS", f.Name()))
	must(os.Unsetenv("GOLEAN_NEXT_FREE_FATAL_CHILD"))
	const dir = "difftest/runtime/next-free-index/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanNextFreeIndex", dir+"export_test.go", dir+"index_test.go"))
	fmt.Printf("%d boundary and %d seeded next-free-index fixtures, including one fatal subprocess\n", len(boundary), samples)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
