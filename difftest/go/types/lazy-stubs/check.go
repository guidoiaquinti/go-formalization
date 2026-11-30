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
	Op, Shape, Aux int
	Want           string
}

func main() {
	var rows []fixture
	for op := range 15 {
		for shape := range 5 {
			for aux := range 3 {
				rows = append(rows, fixture{Op: op, Shape: shape, Aux: aux})
			}
		}
	}
	var wire bytes.Buffer
	for _, f := range rows {
		fmt.Fprintln(&wire, f.Op, f.Shape, f.Aux)
	}
	f, err := os.CreateTemp("", "golean-lazy-stubs-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-lazy-stubs", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Unsetenv("GOLEAN_LAZY_STUBS_COUNT"))
	must(os.Setenv("GOLEAN_LAZY_STUBS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanLazyStubs", "difftest/go/types/lazy-stubs/testdata/stubs_test.go"))
	fmt.Printf("%d lazy-stubs projections\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
