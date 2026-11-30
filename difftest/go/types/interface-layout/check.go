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
	Mode, A, B, C int
	Want          string
}

func main() {
	var rows []fixture
	for checker := range 2 {
		for cleaners := range 5 {
			if checker == 0 && cleaners != 0 {
				continue
			}
			rows = append(rows, fixture{Mode: 0, A: checker, B: cleaners})
		}
	}
	for variant := range 12 {
		for complete := range 2 {
			for cached := range 2 {
				if variant < 2 && (complete != 0 || cached != 0) {
					continue
				}
				rows = append(rows, fixture{Mode: 1, A: variant, B: complete, C: cached})
			}
		}
	}
	f, err := os.CreateTemp("", "golean-interface-layout-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, r := range rows {
		fmt.Fprint(&wire, r.Mode, " ", r.A, " ", r.B)
		if r.Mode == 1 {
			fmt.Fprint(&wire, " ", r.C)
		}
		fmt.Fprintln(&wire)
	}
	for i, got := range check.LeanRows("godiff-go-types-interface-layout", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INTERFACE_LAYOUT", f.Name()))
	must(os.Unsetenv("GOLEAN_INTERFACE_LAYOUT_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceLayout", "difftest/go/types/interface-layout/testdata/layout_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
