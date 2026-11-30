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
	X, Y int
	Want string
}

func main() {
	var rows []fixture
	for x := range 37 {
		for y := range 37 {
			rows = append(rows, fixture{X: x, Y: y})
		}
	}
	var wire bytes.Buffer
	for _, f := range rows {
		fmt.Fprintln(&wire, f.X, f.Y)
	}
	f, err := os.CreateTemp("", "golean-default-numeric-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-default-numeric", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Unsetenv("GOLEAN_DEFAULT_NUMERIC_COUNT"))
	must(os.Setenv("GOLEAN_DEFAULT_NUMERIC", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanDefaultNumeric", "difftest/go/types/default-numeric/testdata/default_test.go"))
	fmt.Printf("%d default-numeric projections\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
