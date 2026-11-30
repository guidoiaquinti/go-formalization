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
	Growth, NoScan      bool
	Size                uint64
	Requested, Capacity int64
	Want                string
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-slice-capacity-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			if c.Growth {
				fmt.Fprintln(&input, 1, c.Requested, c.Capacity)
			} else {
				scan := 0
				if c.NoScan {
					scan = 1
				}
				fmt.Fprintln(&input, 0, c.Size, scan)
			}
		}
		for i, got := range check.LeanRows("godiff-runtime-slice-capacity", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	for start := uint64(0); start < 32768; start += 4096 {
		rows := make([]fixture, 0, 8192)
		for n := start; n < start+4096; n++ {
			rows = append(rows, fixture{Size: n}, fixture{Size: n, NoScan: true})
		}
		compare(fmt.Sprintf("size classes at %d", start), rows)
	}
	var boundaries []fixture
	for _, n := range []uint64{32768, 32769, 40959, 40960, 40961, 1<<40 - 1, 1 << 40, 1<<40 + 1, math.MaxUint64 - 8191, math.MaxUint64 - 8190, math.MaxUint64 - 1, math.MaxUint64} {
		boundaries = append(boundaries, fixture{Size: n}, fixture{Size: n, NoScan: true})
	}
	for _, cap := range []int64{0, 1, 127, 128, 254, 255, 256, 257, 511, 512, 513, math.MaxInt64/2 - 1, math.MaxInt64 / 2, math.MaxInt64/2 + 1, math.MaxInt64 - 2, math.MaxInt64 - 1} {
		for _, n := range []int64{cap + 1, cap*2 - 1, cap * 2, cap*2 + 1, math.MaxInt64} {
			if n > cap {
				boundaries = append(boundaries, fixture{Growth: true, Requested: n, Capacity: cap})
			}
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 5 {
			rows := make([]fixture, 5000)
			for i := range rows {
				switch i % 4 {
				case 0:
					rows[i] = fixture{Size: rng.Uint64(), NoScan: rng.Intn(2) == 0}
				case 1:
					capacity := rng.Int63n(1 << 20)
					rows[i] = fixture{Growth: true, Capacity: capacity, Requested: capacity + 1 + rng.Int63n(capacity+1)}
				case 2:
					capacity := rng.Int63n(math.MaxInt64)
					rows[i] = fixture{Growth: true, Capacity: capacity, Requested: capacity + 1 + rng.Int63n(math.MaxInt64-capacity)}
				case 3:
					capacity := rng.Int63n(1 << 20)
					rows[i] = fixture{Growth: true, Capacity: capacity, Requested: capacity + 1 + rng.Int63n(math.MaxInt64-capacity)}
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SLICE_CAPACITY", f.Name()))
	must(os.Unsetenv("GOLEAN_RUNTIME_SLICE_CAPACITY_COUNT"))
	const dir = "difftest/runtime/slice-capacity/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSliceCapacity", dir+"export_test.go", dir+"capacity_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
