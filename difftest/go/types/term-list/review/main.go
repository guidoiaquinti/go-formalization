package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Candidate, Probe, Spare int
	Left, Right             []int
	Want                    string
}

func receipt(text string, empty, all bool, normal, joined, backing, intersection string,
	equal, includes, superset, subset bool) string {
	return fmt.Sprintf("%s|%t|%t|%s|%s|%s|%s|%t|%t|%t|%t",
		text, empty, all, normal, joined, backing, intersection, equal, includes, superset, subset)
}
func main() {
	rows := []struct {
		row
		reject string
	}{
		{row{Want: receipt("∅", true, false, "", "", "", "", true, false, false, true)}, receipt("∅", true, false, "", "", "", "", true, false, true, true)},
		{row{Left: []int{0, 0}, Right: []int{3}, Spare: 2, Want: receipt("∅ | ∅", true, false, "", "3", "0,0,3,7", "", false, false, true, true)}, receipt("∅", true, false, "", "3", "0,0,7,7", "", false, false, false, true)},
		{row{Left: []int{2}, Want: receipt("𝓤", false, true, "2", "2", "2", "", false, true, true, false)}, receipt("𝓤", false, true, "8", "8", "2", "", false, true, true, false)},
		{row{Left: []int{2, 4}, Right: []int{3}, Candidate: 1, Probe: 6, Want: receipt("𝓤 | ~int", false, true, "8", "8", "2,4", "3", false, true, true, false)}, receipt("𝓤 | ~int", false, true, "2", "2", "2,4", "3", false, true, true, false)},
		{row{Left: []int{6, 5, 4}, Right: []int{3, 5}, Candidate: 2, Probe: 3, Spare: 1, Want: receipt("p.A | string | ~int", false, false, "4,5", "4,5", "6,5,4,7", "5,3", false, true, true, false)}, receipt("p.A | string | ~int", false, false, "5,4", "5,4", "6,5,4,3", "3,5", false, true, true, false)},
		{row{Left: []int{3, 7}, Right: []int{7}, Probe: 7, Spare: 1, Want: receipt("int | int", false, false, "3", "3", "3,7,7", "3", true, true, true, true)}, receipt("int", false, false, "7", "7", "3,7,7", "7", true, true, true, true)},
		{row{Left: []int{3, 5}, Right: []int{5, 3}, Candidate: 2, Probe: 4, Spare: 1, Want: receipt("int | string", false, false, "3,5", "3,5", "3,5,7", "3,5", true, false, false, true)}, receipt("int | string", false, false, "3,5", "3,5", "3,5,7", "5,3", false, false, true, true)},
		{row{Left: []int{3}, Right: []int{5}, Candidate: 1, Spare: 2, Want: receipt("int", false, false, "3", "3,5", "3,5,7", "", false, false, true, false)}, receipt("int", false, false, "3", "3,5", "3,7,7", "", false, false, true, false)},
	}
	f, err := os.CreateTemp("", "golean-term-list-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprint(&input, r.Candidate, " ", r.Probe, " ", r.Spare, " ", len(r.Left))
		for _, xs := range [][]int{r.Left, r.Right} {
			for _, id := range xs {
				fmt.Fprint(&input, " ", id)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TERM_LIST", f.Name()))
	must(os.Setenv("GOLEAN_TERM_LIST_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanTermList", "difftest/go/types/term-list/testdata/list_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-term-list", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal term list controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
