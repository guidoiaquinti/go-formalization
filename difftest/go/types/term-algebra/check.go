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
	X, Y, Candidate int
	Want            string
}

func main() {
	var rows []fixture
	for x := range 27 {
		for y := range 27 {
			for candidate := range 12 {
				rows = append(rows, fixture{X: x, Y: y, Candidate: candidate})
			}
		}
	}
	var wire bytes.Buffer
	for _, f := range rows {
		fmt.Fprintln(&wire, f.X, f.Y, f.Candidate)
	}
	f, err := os.CreateTemp("", "golean-term-algebra-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-term-algebra", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TERM_ALGEBRA", f.Name()))
	must(os.Unsetenv("GOLEAN_TERM_ALGEBRA_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanTermAlgebra", "difftest/go/types/term-algebra/testdata/algebra_test.go"))
	fmt.Printf("%d term-algebra projections\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
