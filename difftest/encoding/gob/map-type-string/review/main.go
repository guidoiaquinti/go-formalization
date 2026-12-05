package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/map-type-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewMapTypeString", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 1 1 2 3\n0 3 1 2 0\n")
	want := []string{"map[map[int]string]Child", "map[string]map[int]Root"}
	for i, got := range check.LeanRows("godiff-gob-map-type-string", len(want), input) {
		if got != want[i] {
			log.Fatalf("map display control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent map display controls")
}
