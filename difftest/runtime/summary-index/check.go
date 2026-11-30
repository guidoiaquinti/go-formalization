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
	Level          int
	Lo, Hi, Offset uint64
	Want           string
}

func main() {
	f, err := os.CreateTemp("", "golean-summary-index-*.gob")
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
			fmt.Fprintln(&input, offset, c.Level, c.Lo, c.Hi)
		}
		for i, got := range check.LeanRows("godiff-runtime-summary-index", len(rows), &input) {
			rows[i].Offset = offset
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	values := []uint64{0, 1, 7, 8, 9, 1<<14 - 1, 1 << 14, 1<<14 + 1, 1<<48 - 1, 1 << 48, 1 << 63, math.MaxUint64}
	if offset != 0 {
		values[8], values[9], values[10] = offset-1, offset, offset+1
	}
	shifts := []uint{34, 31, 28, 25, 22}
	boundaries := []fixture{{Level: -1}, {Level: 5}}
	for level := range len(shifts) {
		cases := append([]uint64(nil), values...)
		edge := offset + (uint64(1) << shifts[level])
		cases = append(cases, edge-1, edge, edge+1)
		for _, lo := range cases {
			for _, hi := range cases {
				boundaries = append(boundaries, fixture{Level: level, Lo: lo, Hi: hi})
			}
		}
	}
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				level := rng.Intn(5)
				lo, hi := rng.Uint64(), rng.Uint64()
				switch i % 3 {
				case 0:
					lo &= 1<<48 - 1
					hi &= 1<<48 - 1
					lo, hi = min(lo, hi), max(lo, hi)
				case 1:
					lo %= 1 << 26
					hi %= 1 << 26
				}
				rows[i] = fixture{Level: level, Lo: lo, Hi: hi}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SUMMARY_INDEX", f.Name()))
	const dir = "difftest/runtime/summary-index/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSummaryIndex", dir+"export_test.go", dir+"summary_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
