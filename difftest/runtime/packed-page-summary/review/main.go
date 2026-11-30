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

type fixture struct {
	Start, Max, End, Raw uint64
	Want                 [7]uint64
}

func main() {
	const full = uint64(2097152)
	const sentinel = uint64(9223372036854775808)
	cases := []fixture{
		{3, 11, 23, 101155092824067, [7]uint64{101155092824067, 3, 11, 23, 3, 11, 23}},
		{2097155, 2097163, 2097175, 9223372036854775807, [7]uint64{101155092824067, 2097151, 2097151, 2097151, 2097151, 2097151, 2097151}},
		{full, 2097151, full, 1, [7]uint64{4398044413952, 1, 0, 0, 1, 0, 0}},
		{0, full, 0, 2097152, [7]uint64{sentinel, 0, 1, 0, 0, 1, 0}},
		{5, full, 7, 4398046511104, [7]uint64{sentinel, 0, 0, 1, 0, 0, 1}},
		{0, 0, 2097151, sentinel + 101155092824067, [7]uint64{9223367638808264704, full, full, full, full, full, full}},
		{0, 0, 0, sentinel, [7]uint64{0, full, full, full, full, full, full}},
	}
	f, err := os.CreateTemp("", "golean-packed-summary-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.Start, c.Max, c.End, c.Raw)
		must(enc.Encode(c))
	}
	must(f.Close())
	rejected := 0
	for i, got := range check.LeanRows("godiff-runtime-packed-page-summary", len(cases), strings.NewReader(input.String())) {
		cells := strings.Fields(got)
		if len(cells) != 7 {
			log.Fatalf("row %d: invalid observations %q", i, got)
		}
		c := cases[i]
		for j, want := range c.Want {
			if cells[j] != strconv.FormatUint(want, 10) {
				log.Fatalf("row %d field %d: Lean %s, literal %d", i, j, cells[j], want)
			}
			// Flip a bit in each observation independently.
			if cells[j] == strconv.FormatUint(want^1, 10) {
				log.Fatalf("row %d field %d: altered observation survived", i, j)
			}
			rejected++
		}
	}
	must(os.Setenv("GOLEAN_RUNTIME_PACKED_PAGE_SUMMARY_REVIEW", f.Name()))
	const dir = "difftest/runtime/packed-page-summary/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPackedPageSummaryReview", dir+"export_test.go", dir+"packing_review_test.go"))
	fmt.Printf("passed %d packed summary literals and rejected %d altered field observations\n", len(cases), rejected)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
