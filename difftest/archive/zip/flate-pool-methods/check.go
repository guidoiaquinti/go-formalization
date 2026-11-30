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
	Writer, Live                     int
	ReadCount, ReadError, CloseError int
	Data                             []byte
}

type receipt struct {
	Fixture                           fixture
	Count, OperationError, CloseError int
	CloseCalled, Retained, Remaining  bool
}

func main() {
	rows := make([]fixture, 0, 60064)
	for writer := range 2 {
		for live := range 2 {
			for n := range 4 {
				for err := range 2 {
					for close := range 2 {
						rows = append(rows, fixture{writer, live, n, err, close, make([]byte, n)})
					}
				}
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := 0; i < 20000; i++ {
			data := make([]byte, rng.Intn(41))
			rng.Read(data)
			rows = append(rows, fixture{rng.Intn(2), rng.Intn(2), rng.Intn(len(data) + 1), rng.Intn(2), rng.Intn(2), data})
		}
	}
	fixtures, err := os.CreateTemp("", "zip-pool-input-*.gob")
	must(err)
	defer os.Remove(fixtures.Name())
	results, err := os.CreateTemp("", "zip-pool-output-*.gob")
	must(err)
	defer os.Remove(results.Name())
	encoder := gob.NewEncoder(fixtures)
	for _, row := range rows {
		must(encoder.Encode(row))
	}
	must(fixtures.Close())
	must(os.Setenv("GOLEAN_ZIP_FLATE_POOL_IN", fixtures.Name()))
	must(os.Setenv("GOLEAN_ZIP_FLATE_POOL_OUT", results.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanFlatePoolMethods", "difftest/archive/zip/flate-pool-methods/testdata/pool_test.go"))
	decoder := gob.NewDecoder(results)
	for start := 0; start < len(rows); start += 5000 {
		size := min(5000, len(rows)-start)
		var input bytes.Buffer
		expected := make([]string, size)
		for i := range size {
			var r receipt
			must(decoder.Decode(&r))
			f := r.Fixture
			count, opError := f.ReadCount, 2*f.ReadError
			if f.Writer != 0 {
				count, opError = len(f.Data), 0
			}
			fmt.Fprintln(&input, f.Writer, f.Live, count, opError, 2*f.CloseError)
			expected[i] = fmt.Sprintf("%d:%d:%t:%d:%t:%t", r.Count, r.OperationError, r.Retained, r.CloseError, r.Remaining, r.CloseCalled)
		}
		for i, got := range check.LeanRows("godiff-zip-flate-pool-methods", size, &input) {
			if got != expected[i] {
				log.Fatalf("row %d: Lean %q, Go %q", start+i, got, expected[i])
			}
		}
	}
	fmt.Printf("matched %d flate pool method fixtures\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
