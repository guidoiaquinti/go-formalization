package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/subster-term/review/testdata/subster_term_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanSubsterTermReview", fixture); err != nil {
		log.Fatal(err)
	}
	const input = "17 0 4 4\n17 1 4 4\n17 0 4 9\n17 1 4 9\n-1 0 4 9\n17 1 -1 9\n"
	want := []string{"kept:false:4", "kept:true:4", "new:false:9", "new:true:9", "nil pointer panic", "nil typ"}
	for i, got := range check.LeanRows("godiff-go-types-subster-term", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("Lean term row %d = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Printf("Go and Lean passed %d term identity and panic controls.\n", len(want))
}
