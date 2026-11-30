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

type fixture struct {
	Wall, Ext        uint64
	Mode, West, East int
	Fields           [7]int
	Delta            [3]int
	Want             string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-date-contract-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Wall, " ", c.Ext, " ", c.Mode, " ", c.West, " ", c.East)
			for _, v := range c.Fields {
				fmt.Fprint(&input, " ", v)
			}
			for _, v := range c.Delta {
				fmt.Fprint(&input, " ", v)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-date-contract", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	const unixSeconds = 62135596800
	var fixed []fixture
	limits := []int{math.MinInt, -3601, -61, -1, 0, 1, 12, 31, 60, 3601, 999999999, 1000000000, math.MaxInt}
	for i, second := range []int64{math.MinInt64, -86400, -3601, -1, 0, 1, 3599, 3600, 86400, 946684800, 1609459200, math.MaxInt64} {
		for j, edge := range limits {
			for mode := range 3 {
				for _, offset := range []int{-3600, 0, 3600} {
					fields := [7]int{1970, 1, 1, 0, 0, edge, limits[(i+j)%len(limits)]}
					if j%2 == 0 {
						fields[i%7] = edge
					}
					fixed = append(fixed, fixture{Wall: uint64(i * 1000), Ext: uint64(second) + unixSeconds, Mode: mode,
						West: offset, East: -offset, Fields: fields, Delta: [3]int{edge, limits[(j+1)%len(limits)], j}})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		cases := make([]fixture, 20000)
		for i := range cases {
			var fields [7]int
			for j := range fields {
				fields[j] = int(rng.Uint64())
			}
			if i%2 == 0 {
				fields = [7]int{1970, 1, 1, 0, 0, rng.Intn(14401) - 7200, rng.Intn(2000000000) - 1000000000}
			}
			cases[i] = fixture{Wall: rng.Uint64(), Ext: rng.Uint64(), Mode: i % 3, West: rng.Intn(14401) - 7200,
				East: rng.Intn(14401) - 7200, Fields: fields, Delta: [3]int{rng.Intn(241) - 120, rng.Intn(241) - 120, rng.Intn(601) - 300}}
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_DATE_CONTRACT", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDateContract", "difftest/time/date-contract/testdata/export_test.go",
		"difftest/time/date-contract/testdata/date_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
