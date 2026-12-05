package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/map-type-init/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewMapTypeInit", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("2 0 42 0 0 1 0 0 0\n2 42 44 42 0 0 6 0 43\n")
	want := []string{"42 42 0 1;Ω;", "42 6 43 0;Ω;"}
	for i, got := range check.LeanRows("godiff-gob-map-type-init", len(want), input) {
		if got != want[i] {
			log.Fatalf("map init control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent map initialization controls")
}
