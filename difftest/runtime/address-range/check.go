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
	X, Y, Z, Offset uint64
	Want            string
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-address-range-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var offset uint64
	if runtime.GOARCH == "amd64" {
		offset = 0xffff800000000000
	} else if runtime.GOARCH != "arm64" || runtime.GOOS == "ios" {
		log.Fatal("address range check requires a pinned arm64 or amd64 profile")
	}
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, offset, c.X, c.Y, c.Z)
		}
		for i, got := range check.LeanRows("godiff-runtime-address-range", len(rows), &input) {
			rows[i].Offset = offset
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	var boundaries []fixture
	values := []uint64{0, 1, 2, 1<<48 - 1, 1 << 48, 1 << 63, math.MaxUint64 - 1, math.MaxUint64}
	if offset != 0 {
		values = []uint64{0, 1, offset - 1, offset, offset + 1, 1 << 63, math.MaxUint64 - 1, math.MaxUint64}
	}
	for _, x := range values {
		for _, y := range values {
			for _, z := range values {
				boundaries = append(boundaries, fixture{X: x, Y: y, Z: z})
			}
		}
	}
	batch(boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				x, y, z := rng.Uint64(), rng.Uint64(), rng.Uint64()
				switch i % 4 {
				case 0:
					y = x
				case 1:
					z = x
				case 2:
					z = y
				}
				rows[i] = fixture{X: x, Y: y, Z: z}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_ADDRESS_RANGE", f.Name()))
	const dir = "difftest/runtime/address-range/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanAddressRange", dir+"export_test.go", dir+"address_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
