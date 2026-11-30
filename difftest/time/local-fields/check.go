package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const internalUnix = 62135596800

type fixture struct {
	Wall, Ext        uint64
	Mode, West, East int
	Want             string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-local-fields-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintln(&input, strconv.IntSize, c.Wall, c.Ext, c.Mode, c.West, c.East)
		}
		for i, got := range check.LeanRows("godiff-time-local-fields", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	boundaries := []int64{math.MinInt64, -86401, -86400, -86399, -3601, -1, 0, 1, 3661, 86399, 86400,
		86401, 951782400, 951868800, 1582934400, 1609459200, math.MaxInt64}
	offsets := []int{math.MinInt, -86401, -3601, -1, 0, 1, 3661, 86401, math.MaxInt}
	var fixed []fixture
	for i, sec := range boundaries {
		for mode := range 6 {
			for j, offset := range offsets {
				for _, wall := range []uint64{0, 999999999, 1 << 63, 1<<63 | (1<<33-1)<<30} {
					fixed = append(fixed, fixture{Wall: wall, Ext: uint64(sec) + internalUnix, Mode: mode, West: offset,
						East: offsets[(i+j+3)%len(offsets)]})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			wall, ext := rng.Uint64(), rng.Uint64()
			if i%3 == 0 {
				wall &= 1<<30 - 1
				ext = uint64(rng.Int63n(2*86401)-86401) + internalUnix
			}
			cases[i] = fixture{Wall: wall, Ext: ext, Mode: i % 6, West: int(rng.Uint64()), East: int(rng.Uint64())}
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_LOCAL_FIELDS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLocalFields", "difftest/time/local-fields/testdata/export_test.go",
		"difftest/time/local-fields/testdata/fields_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
