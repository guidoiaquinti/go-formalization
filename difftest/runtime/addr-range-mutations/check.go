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
	Op                        int
	Base, Limit, X, Y, Offset uint64
	Want                      string
}

func main() {
	f, err := os.CreateTemp("", "golean-addr-range-mutations-*.gob")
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
			fmt.Fprintln(&input, c.Op, offset, c.Base, c.Limit, c.X, c.Y)
		}
		for i, got := range check.LeanRows("godiff-runtime-addr-range-mutations", len(rows), &input) {
			rows[i].Offset = offset
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	boundaries := []fixture{{Base: 3, Limit: 18, X: 4, Y: 17}}
	for _, span := range [][2]uint64{{7, 7}, {7, 8}, {3, 18}, {0, 64}} {
		for _, x := range []uint64{0, 1, span[0], span[1], span[1] + 1, 64} {
			for _, align := range []uint64{1, 2, 8, 64, 128} {
				boundaries = append(boundaries,
					fixture{Op: 1, Base: span[0], Limit: span[1], X: x, Y: align},
					fixture{Op: 2, Base: span[0], Limit: span[1], X: x, Y: align})
			}
			boundaries = append(boundaries, fixture{Op: 3, Base: span[0], Limit: span[1], X: x})
		}
		for _, other := range [][2]uint64{{0, 0}, {0, 100}, {1, 7}, {3, 18}, {7, 8}, {18, 100}} {
			if span[0] < other[0] && other[1] < span[1] {
				continue
			}
			boundaries = append(boundaries, fixture{Base: span[0], Limit: span[1], X: other[0], Y: other[1]})
		}
	}
	fmt.Printf("%d boundary fixtures\n", len(boundaries))
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				op := i % 4
				base := uint64(rng.Int63n(1 << 44))
				limit := base + uint64(rng.Intn(1024))
				x, y := uint64(rng.Intn(2048)), uint64(1)<<uint(rng.Intn(8))
				if op == 0 {
					x, y = base-uint64(rng.Intn(1024)), base+uint64(rng.Intn(2048))
					if x > base {
						x = 0
					}
					if i%8 == 0 {
						x, y = y, y+uint64(rng.Intn(1024))
						if y < limit {
							y = limit
						}
					}
				} else if op == 3 {
					x += base
				}
				rows[i] = fixture{Op: op, Base: base, Limit: limit, X: x, Y: y}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_ADDR_RANGE_MUTATIONS", f.Name()))
	const dir = "difftest/runtime/addr-range-mutations/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAddrRangeMutations", dir+"export_test.go", dir+"range_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
