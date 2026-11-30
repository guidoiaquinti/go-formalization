package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	A, B       string
	ANeg, BNeg int
	Want       string
}

func main() {
	rows := []fixture{
		{"0", "15", 1, 1, "0:0:1:1|15|0:1"},
		{"7", "0", 1, 1, "7:1:1:1|7|7:1"},
		{"42", "30", 1, 1, "7:1:5:0|1260|1260:1"},
		{"0", "0", 1, 0, "0:0:1:0|1|0:1"},
		{"91", "35", 0, 0, "13:0:5:0|3185|3185:0"},
	}
	f, err := os.CreateTemp("", "golean-review-rat-internals-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprintln(&input, r.A, r.ANeg, r.B, r.BNeg)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RAT_INTERNALS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanRatInternals", "difftest/math/big/rat-internals/testdata/rat_test.go"))
	var counts [3]int
	for i, got := range check.LeanRows("godiff-math-big-rat-internals", len(rows), &input) {
		fields, want := strings.Split(got, "|"), strings.Split(rows[i].Want, "|")
		if len(fields) != len(counts) {
			log.Fatalf("row %d got %d fields", i+1, len(fields))
		}
		for j, field := range fields {
			if field != want[j] {
				counts[j]++
				fmt.Printf("row %d field %d: got %s, want %s\n", i+1, j+1, field, want[j])
			}
		}
	}
	fmt.Printf("%d literal rational internal fixtures, mismatches %v\n", len(rows), counts)
	if counts != [3]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
