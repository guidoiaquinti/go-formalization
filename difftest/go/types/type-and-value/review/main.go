package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct{ Mode, TypeCase, Want int }

func main() {
	cases := []fixture{
		{1, 2, 1}, {2, 2, 4}, {3, 2, 2}, {4, 2, 8}, {5, 2, 104},
		{6, 2, 200}, {7, 0, 8}, {7, 1, 8}, {7, 2, 24}, {8, 2, 0},
		{9, 2, 136}, {10, 2, 8},
	}
	f, err := os.CreateTemp("", "review-type-and-value-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		canonical := 0
		if c.TypeCase == 2 {
			canonical = 1
		}
		fmt.Fprintln(&input, c.Mode, canonical)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_REVIEW_TYPE_AND_VALUE", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanReviewTypeAndValue", "difftest/go/types/type-and-value/review/testdata/review_test.go"))
	rows := check.LeanRows("godiff-go-types-type-and-value", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != strconv.Itoa(cases[i].Want) {
			log.Fatalf("row %d got %q, want %d", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct{ row, wrong int }{
		{0, 0}, {1, 12}, {2, 0}, {5, 232}, {7, 24}, {8, 8}, {9, 16}, {10, 8}, {11, 136},
	} {
		if rows[m.row] == strconv.Itoa(m.wrong) {
			log.Fatalf("row %d accepted %d", m.row, m.wrong)
		}
	}
	log.Print("12 independent operand metadata fixtures passed with Go and Lean, rejecting nine wrong observations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
