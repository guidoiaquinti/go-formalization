package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/slice-type-safe-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewSliceSeen", fixture); err != nil {
		log.Fatal(err)
	}
	rows := strings.NewReader("0 1 2 1 1\n1 0 0 2 1\n")
	want := []string{
		"[]gobSafeSliceInner;2211;gobSafeSliceOuter;2211",
		"[][]gobSafeSliceCycle;2221;gobSafeSliceCycleOuter;2221",
	}
	for i, got := range check.LeanRows("godiff-gob-slice-type-safe-string", len(want), rows) {
		if got != want[i] {
			log.Fatalf("slice seen control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent slice seen-map controls")
}
