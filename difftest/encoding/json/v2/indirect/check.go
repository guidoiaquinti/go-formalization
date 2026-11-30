package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Mode, Present, Forced, Alloc int
	Path                         []int
	Want                         string
}

func main() {
	f, err := os.CreateTemp("", "golean-jsonv2-indirect-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	var wire strings.Builder
	var rows []row
	for mode := range 7 {
		for leaf := range 2 {
			for forced := range 2 {
				for alloc := range 2 {
					for _, path := range [][]int{nil, {0}, {1}, {0, 0}, {0, 1}} {
						rows = append(rows, row{Mode: mode, Present: leaf, Forced: forced, Alloc: alloc, Path: path})
						fmt.Fprint(&wire, mode, " ", leaf, " ", forced, " ", alloc)
						for _, i := range path {
							fmt.Fprint(&wire, " ", i)
						}
						fmt.Fprintln(&wire)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsonv2-indirect", len(rows), strings.NewReader(wire.String())) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_INDIRECT", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanIndirect", "difftest/encoding/json/v2/indirect/testdata/indirect_test.go"))
	fmt.Println("280 exhaustive addressable value cases")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
