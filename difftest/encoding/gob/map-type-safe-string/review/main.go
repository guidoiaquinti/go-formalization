package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/map-type-safe-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewMapTypeSafeString", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 1 1 2 3 1 1 2 1\n0 1 1 2 3 -1\n")
	want := []string{"map[map[int]string]Child;2221;Root;2221", "panic"}
	for i, got := range check.LeanRows("godiff-gob-map-type-safe-string", len(want), input) {
		if got != want[i] {
			log.Fatalf("map seen control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent map seen controls")
}
