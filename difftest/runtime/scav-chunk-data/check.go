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
	Mode                                                int
	Raw                                                 uint64
	InUse, Last, Gen, Flags, Current, Force, More, Less uint64
	Want                                                string
}

func main() {
	f, e := os.CreateTemp("", "golean-scav-chunk-data-*.gob")
	must(e)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	batch := func(rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			if c.Mode != 0 {
				fmt.Fprintln(&input, c.Mode)
				continue
			}
			fmt.Fprintln(&input, 0, c.Raw, c.InUse, c.Last, c.Gen, c.Flags, c.Current, c.Force, c.More, c.Less)
		}
		for i, got := range check.LeanRows("godiff-runtime-scav-chunk-data", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	rows := []fixture{{Mode: 1}, {Mode: 2}}
	counts := []uint64{0, 1, 495, 496, 497, 511, 512}
	for _, a := range counts {
		for _, b := range counts {
			for _, flags := range []uint64{0, 1, 6, 63, 255} {
				for force := range uint64(2) {
					for gen := range uint64(3) {
						c := fixture{Raw: math.MaxUint64 - flags, InUse: a, Last: b, Flags: flags, Gen: gen, Current: gen, Force: force, More: 512 - a, Less: a}
						if gen == 1 {
							c.Current = 2
						}
						if gen == 2 {
							c.Gen = math.MaxUint32
							c.Current = 0
							c.More, c.Less = 0, 0
						}
						rows = append(rows, c)
					}
				}
			}
		}
	}
	batch(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				a := uint64(rng.Intn(513))
				c := fixture{Raw: rng.Uint64(), InUse: a, Last: uint64(rng.Intn(513)), Gen: uint64(rng.Uint32()), Current: uint64(rng.Uint32()), Flags: uint64(rng.Intn(256)), Force: uint64(rng.Intn(2)), More: uint64(rng.Intn(int(513 - a))), Less: uint64(rng.Intn(int(a + 1)))}
				if i%2 == 0 {
					c.Current = c.Gen
				}
				rows[i] = c
			}
			batch(rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SCAV_CHUNK_DATA", f.Name()))
	const dir = "difftest/runtime/scav-chunk-data/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanScavChunkData", dir+"export_test.go", dir+"chunk_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
