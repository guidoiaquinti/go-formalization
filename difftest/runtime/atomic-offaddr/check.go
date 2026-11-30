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
	Raw, Delta, Expected, Offset uint64
	Want                         string
}

func main() {
	f, err := os.CreateTemp("", "golean-atomic-offaddr-*.gob")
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
			fmt.Fprintln(&input, offset, c.Raw, c.Delta, c.Expected)
		}
		for i, got := range check.LeanRows("godiff-runtime-atomic-offaddr", len(rows), &input) {
			rows[i].Offset = offset
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	values := []uint64{0, 1, 2, 1<<48 - 1, math.MaxInt64, 1 << 63, 1<<63 + 1, math.MaxUint64}
	var boundaries []fixture
	for _, raw := range values {
		for _, delta := range values {
			for _, expect := range values {
				boundaries = append(boundaries, fixture{Raw: raw, Delta: delta, Expected: expect})
			}
		}
	}
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				raw, delta, expect := rng.Uint64(), rng.Uint64(), rng.Uint64()
				switch i % 4 {
				case 0:
					raw, delta = raw&(1<<48-1), delta&(1<<48-1)
				case 1:
					raw = -(raw & (1<<48 - 1))
					delta &= 1<<48 - 1
				}
				if i%2 == 0 {
					expect = -raw
				}
				rows[i] = fixture{Raw: raw, Delta: delta, Expected: expect}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_ATOMIC_OFFADDR", f.Name()))
	const dir = "difftest/runtime/atomic-offaddr/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAtomicOffAddr", dir+"export_test.go", dir+"atomic_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
