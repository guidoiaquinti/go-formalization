package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/valid/review/testdata/kind_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewGobValid", fixture); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0\n22 1\n22 0\n20 1\n18 1\n19 1\n21 1\n23 1\n2 0\n")
	want := []string{"false", "false", "true", "true", "true", "true", "true", "true", "true"}
	for i, got := range check.LeanRows("godiff-gob-valid", len(want), input) {
		if got != want[i] {
			log.Fatalf("control %d: Lean valid = %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("9 independent gob.valid controls passed in Go and Lean")
}
