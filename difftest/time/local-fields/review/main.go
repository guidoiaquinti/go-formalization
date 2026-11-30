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
const marchEpoch = 9223372028741760000

type fixture struct {
	Wall, Ext        uint64
	Mode, West, East int
	Want             string
}

func row(sec int64, mode, west, east int, zone string, offset int, fields string) fixture {
	absolute := uint64(sec) + uint64(offset) + marchEpoch
	return fixture{Ext: uint64(sec + unixInternal), Mode: mode, West: west, East: east,
		Want: fmt.Sprintf("%d|%s,%d,%d|%s", absolute, zone, offset, absolute, fields)}
}

func main() {
	cases := []fixture{
		row(-1, 0, 999, 888, "UTC", 0, "1969,12,31|1969|12|31|3|365|23,59,59|23|59|59"),
		row(-1, 4, -3660, 3661, "before", -3660, "1969,12,31|1969|12|31|3|365|22,58,59|22|58|59"),
		row(0, 4, -3660, 3661, "after", 3661, "1970,1,1|1970|1|1|4|1|1,1,1|1|1|1"),
		row(0, 5, -3660, -1, "after", -1, "1969,12,31|1969|12|31|3|365|23,59,59|23|59|59"),
		row(951782399, 3, -123, 1, "after", 1, "2000,2,29|2000|2|29|2|60|0,0,0|0|0|0"),
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-review-local-fields-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	for _, c := range cases {
		fmt.Fprintln(&input, strconv.IntSize, c.Wall, c.Ext, c.Mode, c.West, c.East)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_LOCAL_FIELDS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLocalFields", "difftest/time/local-fields/testdata/export_test.go",
		"difftest/time/local-fields/testdata/fields_test.go"))
	mismatches := [12]int{}
	for i, got := range check.LeanRows("godiff-time-local-fields", len(cases), &input) {
		c := cases[i]
		if got != c.Want {
			log.Fatalf("case %d: got %q, want %q", i, got, c.Want)
		}
		parts := strings.Split(got, "|")
		mutants := []string{fmt.Sprint(c.Ext - unixInternal + marchEpoch), "UTC,0,0",
			"1970,1,1", "1970", "1", "1", "0", "1", "0,0,0", "0", "0", "0"}
		for j, mutant := range mutants {
			if parts[j] != mutant {
				mismatches[j]++
			}
		}
	}
	if want := [12]int{4, 5, 4, 4, 4, 4, 5, 4, 4, 4, 4, 4}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
