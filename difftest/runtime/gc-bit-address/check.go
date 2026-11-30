package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Index, Which, Free, Scan uint16
	Bytes                    [16]uint8
	Want                     string
}

func main() {
	f, err := os.CreateTemp("", "golean-gc-bit-address-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	encoder := gob.NewEncoder(writer)
	run := func(rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&input, r.Index, " ", r.Which, " ", r.Free, " ", r.Scan)
			for _, b := range r.Bytes {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-gc-bit-address", len(rows), &input) {
			rows[i].Want = got
			must(encoder.Encode(rows[i]))
		}
	}
	patterns := [][16]uint8{
		{},
		{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		{0, 1, 2, 4, 8, 16, 32, 64, 128, 255, 127, 63, 31, 15, 7, 3},
		{0x55, 0xaa, 0x55, 0xaa, 0x55, 0xaa, 0x55, 0xaa, 0x55, 0xaa, 0x55, 0xaa, 0x55, 0xaa, 0x55, 0xaa},
	}
	var boundary []fixture
	for index := range uint16(128) {
		for which := range uint16(9) {
			for _, pattern := range patterns {
				boundary = append(boundary, fixture{Index: index, Which: which, Free: index + which%2, Scan: index + (which+1)%2, Bytes: pattern})
			}
		}
	}
	run(boundary)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				r := &rows[i]
				r.Index = uint16(rng.Intn(128))
				r.Which = uint16(rng.Intn(9))
				r.Free = uint16(rng.Intn(129))
				r.Scan = uint16(rng.Intn(129))
				for j := range r.Bytes {
					r.Bytes[j] = uint8(rng.Intn(256))
				}
			}
			run(rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_GC_BIT_ADDRESS", f.Name()))
	const dir = "difftest/runtime/gc-bit-address/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanGCBitAddress", dir+"export_test.go", dir+"bits_test.go"))
	fmt.Println("4608 boundary and 60000 seeded GC bitmap fixtures")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
