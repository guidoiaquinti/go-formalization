package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/array-ptr-deref/review/testdata/array_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanArrayPtrDerefReview", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "31 1 7\n19 0 0\n23 0 0\n29 1 0\n41 1 0\n"
	want := []string{"7", "19", "23", "29", "41"}
	for i, got := range check.LeanRows("godiff-go-types-array-ptr-deref", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean identity row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed five array-pointer identity controls.")
}
