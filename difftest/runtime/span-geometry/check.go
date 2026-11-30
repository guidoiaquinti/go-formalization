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
	Base, Element, Multiplier, Pointer, Raw, Flag uint64
	Want                                          string
}

func main() {
	f, err := os.CreateTemp("", "golean-span-geometry-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Base, c.Element, c.Multiplier, c.Pointer, c.Raw, c.Flag)
		}
		for i, got := range check.LeanRows("godiff-runtime-span-geometry", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	var boundaries []fixture
	for raw := range uint64(256) {
		for flag := range uint64(2) {
			boundaries = append(boundaries, fixture{Base: 8192, Element: 24, Multiplier: (1<<32-1)/24 + 1, Pointer: 8192 + 31, Raw: raw, Flag: flag})
		}
	}
	for _, base := range []uint64{0, 8192, math.MaxUint64 - 7, math.MaxUint64} {
		for _, element := range []uint64{0, 8, 24, 32768, math.MaxUint64} {
			for _, multiplier := range []uint64{0, 1, 1 << 29, math.MaxUint32} {
				for _, pointer := range []uint64{0, 1, 8192, 8193, math.MaxUint64} {
					boundaries = append(boundaries, fixture{Base: base, Element: element, Multiplier: multiplier, Pointer: pointer})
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
				base, element, multiplier, pointer := rng.Uint64(), rng.Uint64(), uint64(rng.Uint32()), rng.Uint64()
				if i%2 == 0 {
					element = uint64(8 * (1 + rng.Intn(4096)))
					multiplier = (1<<32-1)/element + 1
					pointer = base + uint64(rng.Intn(65536))
				}
				rows[i] = fixture{Base: base, Element: element, Multiplier: multiplier, Pointer: pointer, Raw: uint64(rng.Intn(256)), Flag: uint64(rng.Intn(2))}
			}
			batch(rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_SPAN_GEOMETRY", f.Name()))
	const dir = "difftest/runtime/span-geometry/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSpanGeometry", dir+"export_test.go", dir+"geometry_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
