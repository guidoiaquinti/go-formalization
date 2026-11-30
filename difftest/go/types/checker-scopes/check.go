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
	for parent := range 3 {
		for children := range 3 {
			if parent != 1 && children != 0 {
				continue
			}
			for record := range 2 {
				for node := range 3 {
					rows = append(rows, fixture{Mode: 0, A: parent, B: children, C: record, D: node})
				}
			}
		}
	}
	for _, current := range []int{-1, 0, 1, 2} {
		rows = append(rows, fixture{Mode: 1, A: current})
	}
	for node := range 2 {
		for scope := range 2 {
			for record := range 2 {
				rows = append(rows, fixture{Mode: 2, A: node, B: scope, C: record})
			}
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
	f, err := os.CreateTemp("", "golean-checker-scopes-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, c := range rows {
		fmt.Fprint(&wire, c.Mode, " ", c.A)
		switch c.Mode {
		case 0, 3:
			fmt.Fprint(&wire, " ", c.B, " ", c.C, " ", c.D)
		case 2:
			fmt.Fprint(&wire, " ", c.B, " ", c.C)
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-scopes", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_CHECKER_SCOPES", f.Name()))
	must(os.Unsetenv("GOLEAN_CHECKER_SCOPES_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanCheckerScopes", "difftest/go/types/checker-scopes/testdata/scopes_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
