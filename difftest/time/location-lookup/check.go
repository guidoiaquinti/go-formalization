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
	Fields [15]int
	Sec    int64
	Want   string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-location-lookup-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize)
			for _, v := range c.Fields {
				fmt.Fprint(&input, " ", v)
			}
			fmt.Fprintf(&input, " %d\n", c.Sec)
		}
		for i, got := range check.LeanRows("godiff-time-location-lookup", len(rows), &input) {
			c := rows[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(rows))
	}
	var fixed []fixture
	for mode := range 3 {
		for bits := range 8 {
			for ext := range 4 {
				for cache := -1; cache < 3; cache++ {
					for _, sec := range []int64{math.MinInt64, -3601, -3600, -3599, -1, 0, 3599, 3600, 3601, 1710068400, 1730628000, math.MaxInt64} {
						fixed = append(fixed, fixture{Fields: [15]int{mode, 3, 0, 0, 3, -3600, 3600, 1, bits, 2, bits % 3, (bits + 1) % 3, cache, ext, bits % 4}, Sec: sec})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			total, tx, cache, first, second := rng.Intn(4), 0, -1, 0, 0
			if total > 0 {
				tx = rng.Intn(3)
				cache = rng.Intn(total+1) - 1
				first, second = rng.Intn(total), rng.Intn(total)
			}
			rows[i] = fixture{Fields: [15]int{rng.Intn(3), total, rng.Intn(4), rng.Intn(4), rng.Intn(4),
				rng.Intn(172801) - 86400, rng.Intn(172801) - 86400, rng.Intn(172801) - 86400, rng.Intn(8), tx, first, second, cache, rng.Intn(4), rng.Intn(4)},
				Sec: int64(rng.Uint64())}
			if i%2 == 0 {
				rows[i].Sec = int64(rng.Intn(14401) - 7200)
			}
		}
		compare(fmt.Sprint("seed ", seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_LOCATION_LOOKUP", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLocationLookup", "difftest/time/location-lookup/testdata/export_test.go",
		"difftest/time/location-lookup/testdata/lookup_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
