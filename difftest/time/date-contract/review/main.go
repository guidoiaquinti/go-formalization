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

type fixture struct {
	Wall, Ext        uint64
	Mode, West, East int
	Fields           [7]int
	Delta            [3]int
	Want             string
}

func main() {
	cases := []fixture{
		{Ext: unixInternal + 1609459200, Fields: [7]int{2021, 1, 1}, Want: "panic|0,63745056000,0|2020,53"},
		{Ext: unixInternal + 1580428800, Mode: 1, Fields: [7]int{2020, 3, 1, 0, 0, 0, -1}, Delta: [3]int{0, 1, 0},
			Want: "999999999,63718617599,0|0,63718704000,0|2020,5"},
		{Ext: unixInternal, Mode: 2, West: -3600, East: 3660, Fields: [7]int{1970, 1, 1, 0, 30},
			Want: "0,62135602200,3|0,62135596800,3|1970,1"},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-date-contract-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Wall, " ", c.Ext, " ", c.Mode, " ", c.West, " ", c.East)
		for _, v := range c.Fields {
			fmt.Fprint(&input, " ", v)
		}
		for _, v := range c.Delta {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_DATE_CONTRACT", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDateContract", "difftest/time/date-contract/testdata/export_test.go",
		"difftest/time/date-contract/testdata/date_test.go"))
	var mismatches [3]int
	for i, got := range check.LeanRows("godiff-time-date-contract", len(cases), &input) {
		if got != cases[i].Want {
			log.Fatalf("case %d: got %q, want %q", i, got, cases[i].Want)
		}
		fields := strings.Split(got, "|")
		mutants := [3]string{"0,62135594940,3", fmt.Sprintf("0,%d,0", cases[i].Ext), "2021,1"}
		for j, mutant := range mutants {
			if mutant != fields[j] {
				mismatches[j]++
			}
		}
	}
	if want := [3]int{3, 2, 3}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
