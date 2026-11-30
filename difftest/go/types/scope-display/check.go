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
	var rows []fixture
	for mask := range 128 {
		for q := range 9 {
			for visible := range 2 {
				rows = append(rows, fixture{Mode: 0, A: mask, B: q, C: visible})
			}
		}
	}
	for entries := range 8 {
		for children := range 4 {
			for _, depth := range []int{-1, 0, 1, 2} {
				for recurse := range 2 {
					rows = append(rows, fixture{Mode: 1, A: entries, B: children, C: depth, D: recurse})
				}
			}
		}
	}
	f, err := os.CreateTemp("", "golean-types-scope-display-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, row := range rows {
		fmt.Fprint(&wire, row.Mode, " ", row.A, " ", row.B, " ", row.C)
		if row.Mode == 1 {
			fmt.Fprint(&wire, " ", row.D)
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-scope-display", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPES_SCOPE_DISPLAY", f.Name()))
	must(os.Unsetenv("GOLEAN_TYPES_SCOPE_DISPLAY_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanScopeDisplay", "difftest/go/types/scope-display/testdata/display_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
