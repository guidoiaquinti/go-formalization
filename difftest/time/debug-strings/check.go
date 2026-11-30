package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const epoch = 62135596800

type fixture struct {
	Wall, Ext    uint64
	Mode, Offset int
	Name         []byte
	Want         string
}

func main() {
	f, err := os.CreateTemp("", "golean-debug-time-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", r.Wall, " ", r.Ext, " ", r.Mode, " ", r.Offset)
			for _, b := range r.Name {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-time-debug-strings", len(rows), &input) {
			row := rows[i]
			row.Want = want
			must(enc.Encode(row))
		}
		fmt.Printf("debug time %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, sec := range []int64{-62167219200, -1, 0, 951782400, 253402300799} {
		for mode := range 4 {
			for _, off := range []int{-3599, -61, -59, 0, 59, 61, 3599} {
				for _, name := range []string{"", "UTC", "a\xff\x00\""} {
					fixed = append(fixed, fixture{Wall: 10000000, Ext: uint64(sec + epoch), Mode: mode, Offset: off, Name: []byte(name)})
					for _, mono := range []int64{math.MinInt64, -1000000000, -1, 0, 1, math.MaxInt64} {
						fixed = append(fixed, fixture{Wall: 1<<63 | 1<<30 | 1, Ext: uint64(mono), Mode: mode, Offset: off, Name: []byte(name)})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			nano := uint64(rng.Intn(1000000000))
			r := fixture{Wall: nano, Ext: uint64(rng.Int63n(400000000000) - 160000000000 + epoch), Mode: rng.Intn(4), Offset: rng.Intn(172803) - 86401, Name: make([]byte, rng.Intn(12))}
			rng.Read(r.Name)
			if i%2 != 0 {
				r.Wall = 1<<63 | uint64(rng.Int63n(1<<33))<<30 | nano
				r.Ext = rng.Uint64()
			}
			rows[i] = r
		}
		compare(fmt.Sprint(seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_DEBUG_STRINGS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDebugStrings", "difftest/time/debug-strings/testdata/export_test.go", "difftest/time/debug-strings/testdata/debug_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
