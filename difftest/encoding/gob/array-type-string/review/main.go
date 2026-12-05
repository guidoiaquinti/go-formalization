package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	fixture := "difftest/encoding/gob/array-type-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewArrayCycle", fixture); err != nil {
		log.Fatal(err)
	}
	const want = "[2][3]reviewGobArrayOuter"
	for _, got := range check.LeanRows("godiff-gob-array-type-string", 1, strings.NewReader("3\n")) {
		if got != want {
			log.Fatalf("array cycle got %q, want %q", got, want)
		}
	}
}
