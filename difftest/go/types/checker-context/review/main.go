package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/checker-context/review/testdata/context_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanReviewCheckerContext", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "-1\n0 0 1 0 1 0\n2 2 0 1 1 0\n4 0 0 1 0 1\n3 1 0 0 1 0\n"
	wants := []string{"panic", "3,4,3,4", "0,0,0,0", "2,3,2,3", "1,1,3,1"}
	for i, got := range check.LeanRows("godiff-go-types-checker-context", len(wants), strings.NewReader(input)) {
		if got != wants[i] {
			log.Fatalf("checker context row %d: got %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go passed context identity and state controls; Lean passed five fixed witnesses")
}
