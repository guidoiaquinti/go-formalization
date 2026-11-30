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
	Rule, Spec   []byte
	Year, Offset int
	Fields       [5]int
	Last, Sec    int64
	Want         string
}

func main() {
	cases := []fixture{
		{[]byte("J60,tail"), []byte("EST5EDT"), 2020, 0, [5]int{0, 60}, 0, 1583650799,
			"0,60,0,0,7200:44,116,97,105,108|5184000|69,83,84:-18000,1577836800,1583650800,false"},
		{[]byte("M2.5.6/-1"), []byte("EST5EDT"), 2020, 0, [5]int{2, 6, 5, 2, -3600}, 0, 1583650800,
			"2,6,5,2,-3600:|5094000|69,68,84:-14400,1583650800,1604210400,true"},
		{[]byte("365/0"), []byte("UTC0,ignored"), 1900, 3600, [5]int{1, 365}, -123, 1,
			"1,365,0,0,0:|31532400|85,84,67:0,-123,9223372036854775807,false"},
		{[]byte("M2.6.1"), []byte("AEST-10AEDT,M10.1.0,M4.1.0"), 1900, 0, [5]int{0, 60}, 0, 1577836800,
			"bad|5097600|65,69,68,84:39600,1577836800,1586012400,true"},
	}
	var input bytes.Buffer
	f, err := os.CreateTemp("", "golean-review-tz-rules-*")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	for _, c := range cases {
		fmt.Fprint(&input, strconv.IntSize, " ", c.Year)
		for _, v := range c.Fields {
			fmt.Fprint(&input, " ", v)
		}
		fmt.Fprint(&input, " ", c.Offset, " ", c.Last, " ", c.Sec, " ", len(c.Rule))
		for _, raw := range [][]byte{c.Rule, c.Spec} {
			for _, v := range raw {
				fmt.Fprint(&input, " ", v)
			}
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_TZ_RULES", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanTZRules", "difftest/time/tz-rules/testdata/export_test.go",
		"difftest/time/tz-rules/testdata/zone_test.go"))
	mutants := [][3]string{
		{"0,60,0,0,0:44,116,97,105,108", "5097600", "69,68,84:-14400,1583650800,1604210400,true"},
		{"2,6,5,2,3600:", "5698800", "69,83,84:-18000,1577836800,1583650800,false"},
		{"1,365,0,0,0:", "31536000", "85,84,67:0,0,9223372036854775807,false"},
		{"2,1,6,2,7200:", "5184000", "65,69,83,84:36000,1577836800,1586012400,false"},
	}
	var mismatches [3]int
	for i, got := range check.LeanRows("godiff-time-tz-rules", len(cases), &input) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		for j, field := range strings.Split(got, "|") {
			if field != mutants[i][j] {
				mismatches[j]++
			}
		}
	}
	if want := [3]int{3, 4, 4}; mismatches != want {
		log.Fatalf("mutation mismatches %v, want %v", mismatches, want)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %v\n", len(cases), mismatches)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
