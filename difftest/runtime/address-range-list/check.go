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
	Offset, Query, Count uint64
	Ranges               [][2]uint64
	Want                 string
}

func main() {
	f, err := os.CreateTemp("", "golean-address-range-list-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	var offset uint64
	if runtime.GOARCH == "amd64" {
		offset = 0xffff800000000000
	}
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&input, offset, " ", r.Query, " ", r.Count)
			for _, span := range r.Ranges {
				fmt.Fprint(&input, " ", span[0], " ", span[1])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-address-range-list", len(rows), &input) {
			rows[i].Offset = offset
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	var long [][2]uint64
	for i := range uint64(24) {
		long = append(long, [2]uint64{4*i + 1, 4*i + 3})
	}
	var fixed []fixture
	for _, rs := range [][][2]uint64{nil, {{1, 4}}, {{1, 3}, {4, 6}}, long[:8], long[:9], long} {
		for _, query := range []uint64{0, 1, 2, 3, 4, 5, 6, 7, 16, 31, 32, 33, 34, 95, 96, math.MaxUint32} {
			for _, count := range []uint64{0, 1, 2, 3, 4, math.MaxUint64} {
				fixed = append(fixed, fixture{Query: query, Count: count, Ranges: rs})
			}
		}
	}
	batch(fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				next := uint64(rng.Intn(16))
				r := fixture{Count: uint64(rng.Intn(50))}
				for range rng.Intn(25) {
					limit := next + 1 + uint64(rng.Intn(31))
					r.Ranges = append(r.Ranges, [2]uint64{next, limit})
					next = limit + 1 + uint64(rng.Intn(31))
				}
				r.Query = uint64(rng.Intn(int(next + 32)))
				if len(r.Ranges) > 0 && i%3 != 2 {
					r.Query = r.Ranges[rng.Intn(len(r.Ranges))][i%3]
				}
				rows[i] = r
			}
			batch(rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ADDRESS_RANGE_LIST", f.Name()))
	const dir = "difftest/runtime/address-range-list/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAddressRangeList", dir+"export_test.go", dir+"range_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
