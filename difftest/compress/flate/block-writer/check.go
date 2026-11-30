package main

import (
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
	Op, Prior, Pattern, Size, Seed, Flags, Penalty, Sink int
	Want                                                 string
}

func main() {
	cases := []fixture{
		// The previous literal-only table cannot encode this block's match length.
		{Op: 3, Prior: 1, Pattern: 0, Size: 8, Seed: 68, Flags: 12, Penalty: 5, Sink: 2},
	}
	for op := range 5 {
		for prior := range 3 {
			for pattern := range 4 {
				sizes := []int{0, 1, 3, 4, 9, 63, 248, 249, 250, 251, 1024, 1025}
				if op == 4 {
					sizes = append(sizes, 64, 65, 127, 128)
				}
				for _, n := range sizes {
					for _, flags := range []int{0, 1, 2, 4, 5, 6, 8, 9, 10, 13, 16, 20, 30} {
						if (op == 1 || op == 3 || op == 4) && n == 0 && flags&3 == 0 {
							continue
						}
						cases = append(cases, fixture{Op: op, Prior: prior, Pattern: pattern, Size: n,
							Seed: 65 + (n+flags)%5, Flags: flags, Penalty: (flags + op) % 5, Sink: (flags + n) % 4})
					}
				}
			}
		}
	}
	for _, n := range []int{8191, 8192, 8193, 30000, 65535, 65536} {
		for _, pattern := range []int{0, 1, 3} {
			if n == 65536 && pattern == 0 {
				continue // a single symbol would overflow the pinned 16-bit histogram
			}
			for _, sink := range []int{0, 1, 3, 4} {
				cases = append(cases, fixture{Op: 2, Pattern: pattern, Size: n, Seed: 101, Flags: 5, Penalty: 4, Sink: sink})
			}
		}
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Op: i % 3, Prior: r.Intn(3), Pattern: r.Intn(4), Size: r.Intn(54), Seed: r.Intn(1024),
				Flags: r.Intn(32), Penalty: r.Intn(6), Sink: r.Intn(5)}
			if c.Op == 1 && c.Size == 0 {
				c.Flags |= 2
			}
			if c.Op == 2 && i%29 == 0 {
				c.Size = r.Intn(3300)
			}
			cases = append(cases, c)
		}
		for range 20_000 {
			cases = append(cases, fixture{Op: 3, Prior: r.Intn(3), Pattern: r.Intn(4),
				Size: r.Intn(54), Seed: r.Intn(1024), Flags: r.Intn(32), Penalty: r.Intn(6), Sink: r.Intn(5)})
		}
		for range 20_000 {
			cases = append(cases, fixture{Op: 4, Prior: r.Intn(3), Pattern: r.Intn(4),
				Size: r.Intn(100), Seed: r.Intn(1024), Flags: r.Intn(32), Penalty: r.Intn(6), Sink: r.Intn(5)})
		}
	}
	var input bytes.Buffer
	fused := 0
	if runtime.GOARCH == "arm64" {
		fused = 1
	}
	for _, c := range cases {
		fmt.Fprintln(&input, c.Op, c.Prior, c.Pattern, c.Size, c.Seed, c.Flags, c.Penalty, c.Sink, fused)
	}
	for i, row := range check.LeanRows("godiff-flate-block-writer", len(cases), &input) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "flate-block-writer-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_FLATE_BLOCK_WRITER", f.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanBlockWriter",
		"difftest/compress/flate/block-writer/testdata/block_writer_test.go"))
	fmt.Printf("%d flate block writer observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
