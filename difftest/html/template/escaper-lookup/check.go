package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for _, member := range []string{"nil-namespace", "empty-namespace", "0", "1"} {
		for direct := range 2 {
			for fallback := range 2 {
				fmt.Fprintln(&wire, len(expected)/4, direct, fallback)
				result := member
				if len(expected)/4 >= 2 {
					switch {
					case direct == 1:
						result = "text"
					case fallback == 1:
						result = "derived"
					default:
						result = "missing"
					}
				}
				expected = append(expected, member+" "+result)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-html-template-escaper-lookup", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, expected[i])
		}
	}
	if err := check.TestInPackage("html/template", "TestGoLeanEscaperLookup", "difftest/html/template/escaper-lookup/testdata/lookup_test.go"); err != nil {
		log.Fatal(err)
	}
}
