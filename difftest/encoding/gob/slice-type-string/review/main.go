package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/slice-type-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewSliceRevisit", fixture); err != nil {
		log.Fatal(err)
	}
	const row = "4\n"
	const want = "[][][]gobSliceDisplayFirst"
	if got := check.LeanRows("godiff-gob-slice-type-string", 1, strings.NewReader(row))[0]; got != want {
		log.Fatalf("slice cycle control got %q, want %q", got, want)
	}
	fmt.Println("Go and Lean passed nonadjacent slice revisit controls")
}
