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
	BeforeM, BeforeU, M, U, Order int
	Want                          string
}

func main() {
	f, err := os.CreateTemp("", "golean-jsonv2-typed-options-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	var rows []row
	var wire strings.Builder
	for beforeM := -1; beforeM < 4; beforeM++ {
		for beforeU := -1; beforeU < 4; beforeU++ {
			for m := range 4 {
				for u := range 4 {
					for order := range 2 {
						rows = append(rows, row{BeforeM: beforeM, BeforeU: beforeU, M: m, U: u, Order: order})
						fmt.Fprintln(&wire, beforeM, beforeU, m, u, order)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsonv2-typed-options", len(rows), strings.NewReader(wire.String())) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_TYPED_OPTIONS", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanTypedOptions", "difftest/encoding/json/v2/typed-options/testdata/options_test.go"))
	fmt.Println("800 exhaustive typed option combinations")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
