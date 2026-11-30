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
	Op, Kind, Full, Cached, Checker, Index, Stop int
	Want                                         string
}

func main() {
	var rows []fixture
	for op := range 9 {
		for kind := range 7 {
			for full := range 2 {
				for cached := range 2 {
					for checker := range 2 {
						r := fixture{Op: op, Kind: kind, Full: full, Cached: cached, Checker: checker}
						switch op {
						case 4:
							for _, i := range []int{-1, 0, 1, 2, 3, 99} {
								r.Index = i
								rows = append(rows, r)
							}
						case 5:
							for stop := range 4 {
								r.Stop = stop
								rows = append(rows, r)
							}
						default:
							rows = append(rows, r)
						}
					}
				}
			}
		}
	}
	f, err := os.CreateTemp("", "golean-interface-methods-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprintln(&wire, r.Op, r.Kind, r.Full, r.Cached, r.Checker, r.Index, r.Stop)
	}
	for i, got := range check.LeanRows("godiff-go-types-interface-methods", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INTERFACE_METHODS", f.Name()))
	must(os.Unsetenv("GOLEAN_INTERFACE_METHODS_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceMethods", "difftest/go/types/interface-methods/testdata/interface_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
