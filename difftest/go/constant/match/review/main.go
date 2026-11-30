package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B  int
	X, Y  int64
	Lower bool
	Want  string
}

func main() {
	cases := []fixture{
		{2, 3, 1, 17, false, "2:0:0/3:1:0|-"},
		{3, 2, 19, 0, false, "3:0:0/2:1:0|-"},
		{8, 0, 9, 1, false, "0:1:0/0:1:0|-"},
		{1, 7, 1, 7, true, "1:0:0/1:0:0|1:0:0/1:0:0"},
		{4, 6, math.MinInt64, -5, true, "6:0:1/6:1:0|6:0:1/6:1:0"},
		{7, 6, 17, -5, false, "7:0:0/7:1:1|-"},
		{7, 8, -17, 23, true, "8:0:1/8:1:0|8:0:1/8:1:0"},
		{5, 5, 17, 17, false, "5:0:0/5:1:0|-"},
	}
	f, err := os.CreateTemp("", "golean-review-constant-match-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		lower := 0
		if c.Lower {
			lower = 1
		}
		fmt.Fprintln(&input, c.A, c.B, lower)
		must(enc.Encode(c))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_MATCH", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanConstantMatch", "difftest/go/constant/match/testdata/match_test.go"))
	var wrongMatch, wrongLower int
	for i, got := range check.LeanRows("godiff-go-constant-match", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want {
			log.Fatalf("fixture %d: got %q, want %q", i, got, cases[i].Want)
		}
		c := cases[i]
		fields := strings.Split(got, "|")
		unchanged := fmt.Sprintf("%d:0:0/%d:1:0", c.A, c.B)
		if fields[0] != unchanged {
			wrongMatch++
		}
		if c.Lower {
			duplicated := fmt.Sprintf("%d:0:0/%d:0:0", c.A, c.A)
			if fields[1] != duplicated {
				wrongLower++
			}
		}
	}
	if wrongMatch != 5 || wrongLower != 2 {
		log.Fatalf("mutation mismatches %d,%d, want 5,2", wrongMatch, wrongLower)
	}
	fmt.Printf("%d independent pinned Go and Lean fixtures, mutation mismatches %d,%d\n", len(cases), wrongMatch, wrongLower)
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
