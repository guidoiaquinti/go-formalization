package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, A, B, C, D int
	Want             string
}

func main() {
	rows := []fixture{{Mode: 4}, {Mode: 4, A: 1}}
	for mode := range 2 {
		for current := range 3 {
			for initialized := range 2 {
				for other := range 3 {
					if initialized == 0 && (current != 0 || other != 0) {
						continue
					}
					for incoming := range 3 {
						rows = append(rows, fixture{Mode: mode, A: current, B: initialized, C: other, D: incoming})
					}
				}
			}
		}
	}
	for callback := range 5 {
		for _, parent := range []int{0, 2} {
			rows = append(rows, fixture{Mode: 2, A: callback, B: parent})
		}
	}
	for _, child := range []int{-1, 0, 5, 10} {
		for _, parent := range []int{-1, 0, 5, 10} {
			for _, grand := range []int{-1, 0, 5, 10} {
				for _, pos := range []int{0, 1, 4, 5, 9, 10, 11} {
					rows = append(rows, fixture{Mode: 3, A: child, B: parent, C: grand, D: pos})
				}
			}
		}
	}
	var input bytes.Buffer
	for _, c := range rows {
		fmt.Fprint(&input, c.Mode, " ", c.A, " ", c.B)
		if c.Mode != 2 {
			fmt.Fprint(&input, " ", c.C, " ", c.D)
		}
		fmt.Fprintln(&input)
	}
	f, err := os.CreateTemp("", "golean-types-scope-lookup-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for i, got := range check.LeanRows("godiff-go-types-scope-lookup", len(rows), &input) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPES_SCOPE_LOOKUP", f.Name()))
	must(os.Unsetenv("GOLEAN_TYPES_SCOPE_LOOKUP_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanScopeLookup", "difftest/go/types/scope-lookup/testdata/scope_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
