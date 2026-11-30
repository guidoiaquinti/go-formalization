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
	Mode, Kind, Width int
	Length, Capacity  int64
	From, To          int
	Want              string
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-slice-allocation-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			switch c.Mode {
			case 0:
				fmt.Fprintln(&input, 0, c.Width, c.Length, c.Capacity)
			case 1:
				fmt.Fprintln(&input, 1, c.Width, c.Length, c.Capacity)
			case 2:
				fmt.Fprintln(&input, 2, c.Width, c.Length, c.Capacity, c.From, c.To)
			case 3, 4:
				fmt.Fprintln(&input, c.Mode)
			}
		}
		for i, got := range check.LeanRows("godiff-runtime-slice-allocation", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	boundaries := []fixture{{Mode: 3}, {Mode: 4}}
	for kind, width := range []int{0, 1, 8, 8} {
		for _, pair := range [][2]int64{{0, 0}, {0, 1}, {1, 2}, {1, 1}, {2, 1}, {-1, 0}, {0, -1}, {-1, -1}, {0, 1<<48 + 1}, {1<<48 + 1, 0}, {math.MaxInt64, math.MaxInt64}, {0, math.MinInt64}, {math.MinInt64, 0}} {
			boundaries = append(boundaries, fixture{Kind: kind, Width: width, Length: pair[0], Capacity: pair[1]})
		}
		for _, pair := range [][2]int64{{0, 0}, {0, 1}, {1, 0}, {1, 1}, {2, 1}, {1, 2}, {-1, 1}, {math.MaxInt64, 1}, {1<<48 + 1, 2}} {
			boundaries = append(boundaries, fixture{Mode: 1, Kind: kind, Width: width, Length: pair[0], Capacity: pair[1]})
		}
	}
	for _, width := range []int{0, 1, 2, 4} {
		for _, lengths := range [][2]int64{{0, 0}, {0, 1}, {1, 0}, {1, 1}, {2, 3}, {3, 2}, {4, 4}} {
			for _, offsets := range [][2]int{{0, 0}, {0, 1}, {1, 0}, {0, 16}, {16, 0}} {
				boundaries = append(boundaries, fixture{Mode: 2, Width: width, Length: lengths[0], Capacity: lengths[1], From: offsets[0], To: offsets[1]})
			}
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 12 {
			rows := make([]fixture, 5001)
			for i := range rows {
				mode := i % 3
				kind := rng.Intn(4)
				c := fixture{Mode: mode, Kind: kind, Width: []int{0, 1, 8, 8}[kind], Length: int64(rng.Intn(38) - 3), Capacity: int64(rng.Intn(35))}
				if mode == 2 {
					c.Width = []int{0, 1, 2, 4}[rng.Intn(4)]
					c.Length = int64(rng.Intn(5))
					c.Capacity = int64(rng.Intn(5))
					c.From, c.To = rng.Intn(17), rng.Intn(17)
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SLICE_ALLOCATION", f.Name()))
	must(os.Unsetenv("GOLEAN_RUNTIME_SLICE_ALLOCATION_COUNT"))
	const dir = "difftest/runtime/slice-allocation/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSliceAllocation", dir+"export_test.go", dir+"allocation_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
