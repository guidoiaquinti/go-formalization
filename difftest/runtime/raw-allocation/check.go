package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Size             int
	Scratch, Header  bool
	ByteCap, RuneCap int
	Want             string
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-raw-allocation-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			row := &rows[i]
			// For zero old length/capacity the pinned growslice uses the same
			// noscan roundupsize as the raw allocation helpers.
			row.ByteCap = cap(slices.Grow([]byte(nil), row.Size))
			row.RuneCap = cap(slices.Grow([]rune(nil), row.Size))
			fmt.Fprintln(&input, row.Size, bit(row.Scratch), row.ByteCap, row.RuneCap, bit(row.Header))
		}
		for i, got := range check.LeanRows("godiff-runtime-raw-allocation", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	var boundaries []fixture
	for _, size := range []int{0, 1, 2, 7, 8, 9, 15, 16, 17, 30, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256, 257, 1023, 1024, 1025, 8191, 8192, 8193, 32767, 32768, 32769} {
		for _, scratch := range []bool{false, true} {
			if size == 0 && scratch {
				continue
			}
			for _, header := range []bool{false, true} {
				boundaries = append(boundaries, fixture{Size: size, Scratch: scratch, Header: header})
			}
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				size := rng.Intn(4097)
				if i%4 == 0 {
					size = rng.Intn(40)
				}
				rows[i] = fixture{Size: size, Scratch: size != 0 && rng.Intn(2) == 0, Header: rng.Intn(2) == 0}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_RAW_ALLOCATION", f.Name()))
	must(os.Unsetenv("GOLEAN_RUNTIME_RAW_ALLOCATION_COUNT"))
	const dir = "difftest/runtime/raw-allocation/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanRawAllocation", dir+"export_test.go", dir+"allocation_test.go"))
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
