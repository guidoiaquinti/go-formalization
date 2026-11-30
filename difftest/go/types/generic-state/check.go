package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, X, Y, Z int
	Want          string
}

func main() {
	f, err := os.CreateTemp("", "golean-generic-state-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var wants []string
	add := func(mode, x, y, z int, want bool) {
		text := strconv.FormatBool(want)
		must(enc.Encode(fixture{mode, x, y, z, text}))
		wants = append(wants, text)
		fmt.Fprintln(&input, mode, x, y, z)
	}
	for alias := range 6 {
		for named := range 6 {
			for count := range 4 {
				add(0, alias, named, count, alias == 2 || alias == 5 || named == 3 && count > 0)
			}
		}
	}
	add(0, 6, 0, 0, false)
	for typ := range 4 {
		for bound := range 8 {
			for named := range 2 {
				add(1, typ, bound, named, typ >= 2 && bound == 5)
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-generic-state", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d Lean %q want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean generic metadata receipts\n", len(wants))
	must(os.Setenv("GOLEAN_GENERIC_STATE", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanGenericState", "difftest/go/types/generic-state/testdata/state_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
