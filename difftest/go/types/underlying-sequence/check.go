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
	ID, StopFirst, StopSecond, Refresh int
	Want                               string
}

func main() {
	var rows []fixture
	for id := 1; id <= 23; id++ {
		for first := range 5 {
			for second := range 5 {
				rows = append(rows, fixture{ID: id, StopFirst: first, StopSecond: second})
				if id == 18 {
					rows = append(rows, fixture{ID: id, StopFirst: first, StopSecond: second, Refresh: 1})
				}
			}
		}
	}
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprintln(&wire, r.ID, r.StopFirst, r.StopSecond, r.Refresh)
	}
	f, err := os.CreateTemp("", "golean-underlying-sequence-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-underlying-sequence", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Unsetenv("GOLEAN_UNDERLYING_SEQUENCE_COUNT"))
	must(os.Setenv("GOLEAN_UNDERLYING_SEQUENCE", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanUnderlyingSequence", "difftest/go/types/underlying-sequence/testdata/under_test.go"))
	fmt.Printf("%d direct underlying-sequence rows\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
