package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/archive/tar/sparse-invert/review/testdata/review_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanReviewSparseInvert", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("12 1 0 3 5 8 4\n12 3 5\n")
	want := []string{"2 0 3 12 0", "2 0 3 8 4"}
	for i, got := range check.LeanRows("godiff-tar-sparse-invert", len(want), input) {
		if got != want[i] {
			log.Fatalf("sparse inversion control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent sparse inversion controls")
}
