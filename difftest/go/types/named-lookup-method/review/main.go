package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/named-lookup-method/review/testdata/selector_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewNamedLookupMethod", fixture); err != nil {
		log.Fatal(err)
	}
	const methodNames = " 1 97 1 65 1 75 3 226 132 170\n"
	input := strings.NewReader(
		"120 120 0 11 1 97" + methodNames +
			"120 121 0 11 1 97" + methodNames +
			"120 121 0 11 1 65" + methodNames +
			"120 121 1 11 1 97" + methodNames +
			"120 121 1 11 1 107" + methodNames +
			"120 121 0 11 3 226 132 170" + methodNames +
			"120 121 1 11 1 95" + methodNames)
	want := []string{"0:11", "miss", "1:12", "0:11", "2:13", "3:14", "miss"}
	for i, got := range check.LeanRows("godiff-go-types-named-lookup-method", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean lookup = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("7 independent Named.lookupMethod controls passed in Go and Lean")
}
