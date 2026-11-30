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

type fixture struct {
	Fields [15]int
	Sec    int64
	Want   string
}

func main() {
	profile := [15]int{2, 3, 0, 0, 1, 100, 200, 300, 4, 2, 2, 0, 1, 2, 0}
	cases := []fixture{
		{Fields: [15]int{12: -1}, Want: "1|85,84,67|false|0|85,84,67:0,-9223372036854775808,9223372036854775807,false|none"},
		{profile, -3601, "2|120,255|true|1|65:200,-9223372036854775808,-3600,false|200"},
		{profile, -3600, "2|120,255|true|1|65:200,-3600,3600,false|200"},
		{profile, 3600, "2|120,255|true|1|85,84,67:0,3600,9223372036854775807,false|200"},
		{profile, 5000, "2|120,255|true|1|85,84,67:0,3600,9223372036854775807,false|100"},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-review-location-lookup-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize)
		for _, v := range c.Fields {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprintf(&input, " %d\n", c.Sec)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_LOCATION_LOOKUP", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLocationLookup", "difftest/time/location-lookup/testdata/export_test.go",
		"difftest/time/location-lookup/testdata/lookup_test.go"))
	var mismatches [6]int
	for i, got := range check.LeanRows("godiff-time-location-lookup", len(cases), &input) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		mutants := [6]string{"1", "85,84,67", "false", "0", "65:100,3600,9223372036854775807,false", "100"}
		for j, field := range strings.Split(got, "|") {
			if field != mutants[j] {
				mismatches[j]++
			}
		}
	}
	if want := [6]int{4, 4, 4, 4, 5, 4}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
