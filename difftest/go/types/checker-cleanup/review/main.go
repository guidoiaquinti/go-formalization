package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/checker-cleanup/review/testdata/review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewCheckerCleanup", fixture); err != nil {
		log.Fatal(err)
	}
	const rows = "6 2 0 1 2 2 3 1 4 1 5 0 0 0\n0 0\n"
	want := []string{"nil:0,1,2,3,4,5", "nil:"}
	for i, got := range check.LeanRows("godiff-go-types-checker-cleanup", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("cleanup control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed cleaner FIFO and nil queue controls")
}
