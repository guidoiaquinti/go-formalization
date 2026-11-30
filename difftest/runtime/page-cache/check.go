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
	Base, Free, Scavenged, Pages uint64
	Want                         string
}

func main() {
	f, err := os.CreateTemp("", "golean-page-cache-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Base, c.Free, c.Scavenged, c.Pages)
		}
		for i, got := range check.LeanRows("godiff-runtime-page-cache", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	words := []uint64{0, 1, 6, 1 << 63, math.MaxUint64, 0x5555555555555555}
	var boundaries []fixture
	for _, base := range []uint64{0, 8192, math.MaxUint64 - 8191, math.MaxUint64} {
		for _, free := range words {
			for _, scavenged := range words {
				for _, pages := range []uint64{0, 1, 2, 3, 63, 64, 65, 128, math.MaxUint64} {
					boundaries = append(boundaries, fixture{Base: base, Free: free, Scavenged: scavenged, Pages: pages})
				}
			}
		}
	}
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				base, free, scavenged := rng.Uint64(), rng.Uint64(), rng.Uint64()
				pages := uint64(rng.Intn(65) + 1)
				switch i % 4 {
				case 0:
					free, pages = math.MaxUint64, uint64(rng.Intn(150))
				case 1:
					free |= free << 1
				case 2:
					pages = 1
				}
				rows[i] = fixture{Base: base, Free: free, Scavenged: scavenged, Pages: pages}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_PAGE_CACHE", f.Name()))
	const dir = "difftest/runtime/page-cache/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPageCache", dir+"export_test.go", dir+"cache_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
