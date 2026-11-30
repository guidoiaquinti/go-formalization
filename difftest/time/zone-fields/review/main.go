package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const unixInternal = 62135596800
const legacyEpoch = 9223372028715321600

type fixture struct {
	Wall, Ext, Absolute uint64
	Mode, West, East    int
	Full                bool
	Want                string
}

func main() {
	cases := []fixture{
		{Ext: unixInternal, Absolute: legacyEpoch, Mode: 0, Want: "UTC,0|false|0,0,0:0,0,0|9223372028715321600|0,0,0|1970,1,1,0"},
		{Ext: unixInternal - 1, Absolute: legacyEpoch - 1, Mode: 4, West: -3600, East: 3661, Full: true,
			Want: "before,-3600|false|0,62135510400,3:0,62135596800,3|9223372028715317999|23,59,59|1969,12,31,364"},
		{Ext: unixInternal, Absolute: legacyEpoch + 951782400, Mode: 4, West: -3600, East: 3661,
			Want: "after,3661|true|0,62135596800,3:0,0,0|9223372028715325261|0,0,0|2000,2,29,59"},
		{Ext: unixInternal, Absolute: legacyEpoch + 951782400, Mode: 5, West: -3600, East: 3661, Full: true,
			Want: "after,3661|true|0,62135596800,3:0,62135683200,3|9223372028715325261|0,0,0|2000,2,29,59"},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-review-zone-fields-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	for _, c := range cases {
		full := 0
		if c.Full {
			full = 1
		}
		fmt.Fprintln(&input, strconv.IntSize, c.Wall, c.Ext, c.Mode, c.West, c.East, c.Absolute, full)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_FIELDS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneFields", "difftest/time/zone-fields/testdata/export_test.go",
		"difftest/time/zone-fields/testdata/zone_test.go"))
	mismatches := [6]int{}
	for i, got := range check.LeanRows("godiff-time-zone-fields", len(cases), &input) {
		if got != cases[i].Want {
			log.Fatalf("case %d: got %q, want %q", i, got, cases[i].Want)
		}
		parts := strings.Split(got, "|")
		abs, err := strconv.ParseUint(parts[3], 10, 64)
		must(err)
		mutants := [6]string{"UTC,0", "false", "0,0,0:0,0,0", fmt.Sprint(abs + 26438400), "0,0,0", "1970,1,1,1"}
		for j, mutant := range mutants {
			if parts[j] != mutant {
				mismatches[j]++
			}
		}
	}
	if want := [6]int{3, 2, 3, 4, 1, 4}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
