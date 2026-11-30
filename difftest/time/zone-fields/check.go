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
	Wall, Ext, Absolute uint64
	Mode, West, East    int
	Full                bool
	Want                string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-zone-fields-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	compare := func(label string, cases []fixture) {
		var input bytes.Buffer
		for _, c := range cases {
			full := 0
			if c.Full {
				full = 1
			}
			fmt.Fprintln(&input, strconv.IntSize, c.Wall, c.Ext, c.Mode, c.West, c.East, c.Absolute, full)
		}
		for i, got := range check.LeanRows("godiff-time-zone-fields", len(cases), &input) {
			c := cases[i]
			c.Want = got
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean rows recorded\n", label, len(cases))
	}
	const epoch uint64 = 9223372028715321600
	const unixSeconds = 62135596800
	absolute := []uint64{0, 1, epoch - 1, epoch, epoch + 1, epoch + 86399, epoch + 86400,
		math.MaxUint64 - 26438401, math.MaxUint64 - 26438400, math.MaxUint64 - 26438399, math.MaxUint64}
	var fixed []fixture
	for _, sec := range []int64{-86401, -86400, -86399, -1, 0, 1, 86399, 86400, 86401, math.MinInt64, math.MaxInt64} {
		for mode := range 6 {
			for j, abs := range absolute {
				for _, full := range []bool{false, true} {
					fixed = append(fixed, fixture{Wall: 0, Ext: uint64(sec) + unixSeconds, Absolute: abs, Mode: mode,
						West: -(j + 1) * 3600, East: (j + 1) * 3600, Full: full})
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
			if i%2 == 0 {
				wall = 0
				ext = uint64(rng.Int63n(172803)-86401) + unixSeconds
			}
			cases[i] = fixture{Wall: wall, Ext: ext, Absolute: rng.Uint64(), Mode: i % 6, West: int(rng.Uint64()),
				East: int(rng.Uint64()), Full: i%2 == 0}
		}
		compare(fmt.Sprint("seed ", seed), cases)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_FIELDS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneFields", "difftest/time/zone-fields/testdata/export_test.go",
		"difftest/time/zone-fields/testdata/zone_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
