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
	Op, Kind, Receiver, Package, Qualifier, Name, Initial int
	Want                                                  string
}

func main() {
	var rows []fixture
	for kind := range 3 {
		receivers := 1
		if kind == 1 {
			receivers = 7
		}
		for recv := range receivers {
			for pkg := range 3 {
				for name := range 3 {
					rows = append(rows, fixture{Op: 1, Kind: kind, Receiver: recv, Package: pkg, Name: name})
					for mode := range 4 {
						for initial := range 3 {
							rows = append(rows, fixture{Kind: kind, Receiver: recv, Package: pkg, Qualifier: mode, Name: name, Initial: initial})
						}
					}
				}
			}
		}
	}
	var wire bytes.Buffer
	for _, f := range rows {
		fmt.Fprintln(&wire, f.Op, f.Kind, f.Receiver, f.Package, f.Qualifier, f.Name, f.Initial)
	}
	f, err := os.CreateTemp("", "golean-function-name-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-function-name", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FUNCTION_NAME", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanFunctionName", "difftest/go/types/function-name/testdata/name_test.go"))
	fmt.Printf("%d function-name projections\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
