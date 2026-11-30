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
	Start, Max, End, Raw uint64
	Want                 string
}

func main() {
	f, err := os.CreateTemp("", "golean-packed-page-summary-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Start, c.Max, c.End, c.Raw)
		}
		for i, got := range check.LeanRows("godiff-runtime-packed-page-summary", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	const full = uint64(1 << 21)
	values := []uint64{0, 1, full - 1, full, full + 1, math.MaxUint64}
	words := []uint64{0, 1, 1 << 21, 1 << 42, 1<<63 - 1, 1 << 63, 1<<63 + 1, math.MaxUint64}
	var boundaries []fixture
	for _, a := range values {
		for _, m := range values {
			for _, e := range values {
				for _, raw := range words {
					boundaries = append(boundaries, fixture{Start: a, Max: m, End: e, Raw: raw})
				}
			}
		}
	}
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				a, m, e, raw := rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()
				switch i % 3 {
				case 0:
					a, m, e = a%full, m%full, e%full
				case 1:
					m = full
				}
				rows[i] = fixture{Start: a, Max: m, End: e, Raw: raw}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_PACKED_PAGE_SUMMARY", f.Name()))
	const dir = "difftest/runtime/packed-page-summary/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPackedPageSummary", dir+"export_test.go", dir+"packing_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
