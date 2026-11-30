package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Candidate, Probe, Spare int
	Left, Right             []int
	Want                    string
}

func main() {
	short := [][]int{nil}
	for x := range 8 {
		short = append(short, []int{x})
		for y := range 8 {
			short = append(short, []int{x, y})
		}
	}
	var rows []row
	for i, left := range short {
		for j, right := range short {
			for candidate := range 3 {
				for _, spare := range []int{0, len(right) + 1} {
					rows = append(rows, row{Candidate: candidate, Probe: (i + j + candidate) % 8, Spare: spare, Left: left, Right: right})
				}
			}
		}
	}
	long := [][]int{{6, 5, 4}, {3, 6, 7, 4}, {0, 0, 0}, {5, 6, 1, 4}, {0, 2, 0}, {2, 1, 2}}
	for _, left := range long {
		for _, right := range long {
			for probe := range 8 {
				rows = append(rows, row{Probe: probe, Spare: len(right) - 1, Left: left, Right: right})
			}
		}
	}
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&wire, r.Candidate, " ", r.Probe, " ", r.Spare, " ", len(r.Left))
		for _, list := range [][]int{r.Left, r.Right} {
			for _, id := range list {
				fmt.Fprint(&wire, " ", id)
			}
		}
		fmt.Fprintln(&wire)
	}
	f, err := os.CreateTemp("", "golean-term-list-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-term-list", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TERM_LIST", f.Name()))
	must(os.Unsetenv("GOLEAN_TERM_LIST_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanTermList", "difftest/go/types/term-list/testdata/list_test.go"))
	fmt.Printf("%d direct term-list rows\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
