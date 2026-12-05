package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/btoi/review/testdata/btoi_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanBtoiReview", fixture); err != nil {
		log.Fatal(err)
	}
	want := []string{"1", "0", "1", "1", "0"}
	for i, got := range check.LeanRows("godiff-go-types-btoi", len(want), strings.NewReader("1\n0\n1\n1\n0\n")) {
		if got != want[i] {
			log.Fatalf("Lean row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed the mixed Boolean trace.")
}
