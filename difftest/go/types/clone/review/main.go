package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/clone/review/testdata/clone_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanCloneReview", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "1 13 77 5 31\n1 -9 77 5 31\n2\n0\n"
	want := []string{"separate:13,77,5,31", "separate:-9,77,5,31", "zero-sized:", "nil pointer panic"}
	for i, got := range check.LeanRows("godiff-go-types-clone", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean clone row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed clone storage and shallow-copy controls.")
}
