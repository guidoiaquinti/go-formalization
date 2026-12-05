package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/gob-encoder-type-safe-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewGobEncoderSafeString", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("-8 -1 0 120 0 255\n-8 2 1 120 0 255\n-8 1 2 120 0 255\n-8 0 1 120 0 255\n")
	want := []string{"nil 120 0 255", "21 120 0 255", "12 120 0 255", "01 120 0 255"}
	for i, got := range check.LeanRows("godiff-gob-gob-encoder-type-safe-string", len(want), input) {
		if got != want[i] {
			log.Fatalf("Gob encoder safe display control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent encoder name and seen-map controls")
}
