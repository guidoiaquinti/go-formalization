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
	Op, Mask, Query, Mode int
	Want                  string
}

func main() {
	var rows []fixture
	for op := range 2 {
		for mask := range 128 {
			for query := range 5 {
				for mode := range 2 {
					rows = append(rows, fixture{Op: op, Mask: mask, Query: query, Mode: mode})
				}
			}
		}
	}
	for query := range 7 {
		for mode := range 3 {
			rows = append(rows, fixture{Op: 2, Query: query, Mode: mode})
		}
	}
	for _, mask := range []int{0, 1, 17, 2, 3, 127} {
		for query := range 8 {
			for mode := range 2 {
				rows = append(rows, fixture{Op: 3, Mask: mask, Query: query, Mode: mode})
			}
		}
	}
	f, err := os.CreateTemp("", "golean-package-format-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprintln(&wire, r.Op, r.Mask, r.Query, r.Mode)
	}
	for i, got := range check.LeanRows("godiff-go-types-package-format", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_PACKAGE_FORMAT", f.Name()))
	must(os.Unsetenv("GOLEAN_PACKAGE_FORMAT_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanPackageFormat", "difftest/go/types/package-format/testdata/format_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
