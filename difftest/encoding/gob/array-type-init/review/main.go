package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/array-type-init/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewArrayTypeInit", fixture); err != nil {
		log.Fatal(err)
	}
	// The first allocated ID is symbolic here. The native fixture checks
	// that it equals the actual pre-initialization registry size.
	input := strings.NewReader("2 0 42 0 0 1 0 19\n2 42 43 42 19 0 2 4\n")
	want := []string{"42 42 19 1;Ω;", "42 2 4 0;Ω;"}
	for i, got := range check.LeanRows("godiff-gob-array-type-init", len(want), input) {
		if got != want[i] {
			log.Fatalf("array init control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent array initialization controls")
}
