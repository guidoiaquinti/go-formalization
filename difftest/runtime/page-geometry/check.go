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
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Address, Index, Offset uint64
	Want                   string
}

func main() {
	f, err := os.CreateTemp("", "golean-page-geometry-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var offset uint64
	if runtime.GOARCH == "amd64" {
		offset = 0xffff800000000000
	}
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, offset, c.Address, c.Index)
		}
		for i, got := range check.LeanRows("godiff-runtime-page-geometry", len(rows), &input) {
			rows[i].Offset = offset
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	addresses := []uint64{0, 1, 8191, 8192, 8193, 1<<22 - 1, 1 << 22, 1<<22 + 1, 1<<26 - 1, 1 << 26, 1<<26 + 1, 1<<48 - 1, 1 << 48, math.MaxUint64}
	indices := []uint64{0, 1, 8191, 8192, 8193, 1<<22 - 1, 1<<26 - 1, 1<<38 - 1, 1 << 38, 1<<42 - 1, 1 << 42, math.MaxUint64}
	var boundaries []fixture
	if offset != 0 {
		addresses[10], addresses[11], addresses[12] = offset-1, offset, offset+1
	}
	for _, p := range addresses {
		for _, i := range indices {
			boundaries = append(boundaries, fixture{Address: p, Index: i})
		}
	}
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				p, idx := rng.Uint64(), rng.Uint64()
				if i%2 == 0 {
					p &= 1<<48 - 1
					idx &= 1<<26 - 1
				}
				rows[i] = fixture{Address: p, Index: idx}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_PAGE_GEOMETRY", f.Name()))
	const dir = "difftest/runtime/page-geometry/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPageGeometry", dir+"export_test.go", dir+"geometry_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
