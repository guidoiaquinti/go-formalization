package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/encoding/gob/struct-type-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewStructTypeString", fixture); err != nil {
		log.Fatal(err)
	}
	rows := strings.NewReader("0 2 1 1 1 2 3\n0 1 0 0 0 0 0\n-1\n")
	want := []string{
		":Root = struct { First Child = struct { Z int; }; 節 Child; }",
		":Root = struct { First Root; }",
		":<nil>",
	}
	for i, got := range check.LeanRows("godiff-gob-struct-type-string", len(want), rows) {
		if got != want[i] {
			log.Fatalf("struct display control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Go and Lean passed independent struct display controls")
}
