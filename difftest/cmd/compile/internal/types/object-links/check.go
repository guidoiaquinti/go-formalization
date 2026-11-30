package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Object, Underlying, Symbol, Position int
	Want                                 string
}

func main() {
	f, err := os.CreateTemp("", "golean-compiler-type-links-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	var want []string
	for obj := range 3 {
		for underlying := range 4 {
			for sym := range 3 {
				for pos := range 3 {
					expected := fmt.Sprintf("%d/%d/%d:1/%d:1", obj, underlying, sym, pos)
					if obj == 0 {
						expected = fmt.Sprintf("0/%d/0:0/0:0", underlying)
					}
					must(enc.Encode(fixture{obj, underlying, sym, pos, expected}))
					fmt.Fprintln(&input, obj, underlying, sym, pos)
					want = append(want, expected)
				}
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-compiler-type-object-links", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("row %d gave %q, want %q", i, got, want[i])
		}
	}
	must(os.Setenv("GOLEAN_TYPE_OBJECT_LINKS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanTypeLinks", "difftest/cmd/compile/internal/types/object-links/testdata/links_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
