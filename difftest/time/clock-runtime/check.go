package main

import (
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
	Advance, Duration, Delta int64
	Wall, Ext                uint64
	Mode                     int
	Want                     string
}

func main() {
	f, err := os.CreateTemp("", "golean-clock-runtime-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	nano := int64(946684800000000000)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			nano += c.Advance
			fmt.Fprintln(&input, nano, c.Wall, c.Ext, c.Duration, c.Delta, c.Mode)
		}
		for i, want := range check.LeanRows("godiff-time-clock-runtime", len(rows), &input) {
			r := rows[i]
			r.Want = want
			must(enc.Encode(r))
		}
		fmt.Printf("clock runtime %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	edges := []int64{math.MinInt64, -1000000001, -1, 0, 1, 1000000001, math.MaxInt64}
	for i, d := range edges {
		for j, delta := range edges {
			for mode := range 3 {
				for _, wall := range []uint64{0, 999999999, 1 << 63, 1<<63 | (1<<33-1)<<30 | 999999999} {
					fixed = append(fixed, fixture{Advance: int64(i + j), Duration: d, Delta: delta, Wall: wall, Ext: uint64(edges[(i+j)%len(edges)]), Mode: mode})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				wall := uint64(rng.Intn(1000000000))
				ext := uint64(63082281600 + rng.Int63n(63113852) - 31556926)
				if i%2 == 0 {
					wall |= 1<<63 | uint64(rng.Int63n(1<<33))<<30
					ext = rng.Uint64()
				}
				if i%7 == 0 {
					ext = rng.Uint64()
				}
				rows[i] = fixture{Advance: int64(rng.Intn(8)), Duration: int64(rng.Uint64()), Delta: int64(rng.Uint64()),
					Wall: wall, Ext: ext, Mode: rng.Intn(3)}
			}
			compare(fmt.Sprintf("%d/%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_CLOCK_RUNTIME", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanClockRuntime", "difftest/time/clock-runtime/testdata/export_test.go",
		"difftest/time/clock-runtime/testdata/clock_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
