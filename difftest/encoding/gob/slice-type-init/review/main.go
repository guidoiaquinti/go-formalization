package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/slice-type-init/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewSliceInit", fixture); err != nil {
		log.Fatal(err)
	}
	const rows = "2 0 191 6 0 0\n2 0 193 6 1 0\n2 193 194 193 0 192\n"
	want := []string{"191 192 2;Ω;", "193 193 1;Ω;", "193 192 0;Ω;"}
	for i, got := range check.LeanRows("godiff-gob-slice-type-init", len(want), strings.NewReader(rows)) {
		if got != want[i] {
			log.Fatalf("slice init control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed slice registration order and self-reference controls")
}
