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
	Value, Other                 uint64
	PointerPresent, SlicePresent bool
	Capacity                     int
	Bytes                        []byte
	Want                         string
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-interface-boxing-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Value, " ", c.Other, " ", bit(c.PointerPresent), " ", bit(c.SlicePresent), " ", c.Capacity)
			for _, b := range c.Bytes {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-interface-boxing", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	var boundaries []fixture
	values := []uint64{0, 1, 254, 255, 256, 257, 65535, 65536, 65536 + 255, 65536 + 256, math.MaxUint32, 1 << 32, 1<<32 + 255, 1<<32 + 256, 1 << 63, math.MaxUint64}
	for _, v := range values {
		for _, ptr := range []bool{false, true} {
			for _, c := range []fixture{{}, {SlicePresent: true}, {SlicePresent: true, Capacity: 5}, {SlicePresent: true, Capacity: 8, Bytes: []byte{0, 1, 0xff, 0x80}}} {
				c.Value, c.Other, c.PointerPresent = v, ^v, ptr
				boundaries = append(boundaries, c)
			}
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				value := rng.Uint64()
				if i%3 == 0 {
					value = uint64(rng.Intn(512))
				} else if i%3 == 1 {
					value = (value &^ 0xffff) | uint64(rng.Intn(512))
				}
				c := fixture{Value: value, Other: rng.Uint64(), PointerPresent: rng.Intn(2) == 0, SlicePresent: rng.Intn(5) != 0}
				if c.SlicePresent {
					c.Bytes = make([]byte, rng.Intn(20))
					rng.Read(c.Bytes)
					c.Capacity = len(c.Bytes) + rng.Intn(8)
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_INTERFACE_BOXING", f.Name()))
	must(os.Unsetenv("GOLEAN_RUNTIME_INTERFACE_BOXING_COUNT"))
	const dir = "difftest/runtime/interface-boxing/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanInterfaceBoxing", dir+"export_test.go", dir+"boxing_test.go"))
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
