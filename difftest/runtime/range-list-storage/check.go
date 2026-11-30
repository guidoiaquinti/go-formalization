package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode               int
	Offset, Lo, Hi     uint64
	SourceCap, DestCap int
	Ranges             [][2]uint64
	Want               string
}

func main() {
	f, err := os.CreateTemp("", "golean-range-storage-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	var offset uint64
	if runtime.GOARCH == "amd64" {
		offset = 0xffff800000000000
	}
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			if r.Mode != 0 {
				fmt.Fprintln(&input, 0)
				continue
			}
			fmt.Fprint(&input, offset, " ", r.SourceCap, " ", r.DestCap, " ", r.Lo, " ", r.Hi)
			for _, span := range r.Ranges {
				fmt.Fprint(&input, " ", span[0], " ", span[1])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-range-list-storage", len(rows), &input) {
			rows[i].Offset = offset
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	fixed := []fixture{{Mode: 1}, {SourceCap: 1, Lo: 1, Hi: 1}}
	var long [][2]uint64
	for i := range uint64(16) {
		long = append(long, [2]uint64{8*i + 2, 8*i + 6})
	}
	for _, rs := range [][][2]uint64{nil, long[:1], long[:2], long[:8], long[:9], long} {
		for _, which := range [][2]uint64{{0, 1}, {0, 2}, {6, 7}, {6, 10}, {7, 9}, {128, 144}} {
			for _, spare := range []int{0, 1, 16} {
				for _, dst := range []int{0, 1, 3, 16, 32} {
					fixed = append(fixed, fixture{Lo: which[0], Hi: which[1], SourceCap: max(1, len(rs)+spare), DestCap: dst, Ranges: rs})
				}
			}
		}
	}
	batch(fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				r := fixture{DestCap: rng.Intn(36)}
				n := rng.Intn(25)
				for j := range n {
					r.Ranges = append(r.Ranges, [2]uint64{8*uint64(j) + 2, 8*uint64(j) + 6})
				}
				r.SourceCap = max(1, n+rng.Intn(4))
				next := uint64(rng.Intn(n + 1))
				start, limit := 8*next, 8*next+2
				if next > 0 {
					start -= 2
				}
				r.Lo = start + uint64(rng.Intn(int(limit-start)))
				r.Hi = r.Lo + 1 + uint64(rng.Intn(int(limit-r.Lo)))
				rows[i] = r
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RANGE_LIST_STORAGE", f.Name()))
	const dir = "difftest/runtime/range-list-storage/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanRangeListStorage", dir+"export_test.go", dir+"storage_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
