package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	fixture := "difftest/encoding/gob/array-type-safe-string/review/testdata/review_test.go"
	if err := check.TestInPackage("encoding/gob", "TestGoLeanReviewArraySeen", fixture); err != nil {
		log.Fatal(err)
	}
	const want = "[3][2]reviewGobSeenOuter;2212;reviewGobSeenOuter;2212"
	for _, got := range check.LeanRows("godiff-gob-array-type-safe-string", 1, strings.NewReader("3 1 0 1 2\n")) {
		if got != want {
			log.Fatalf("array seen map got %q, want %q", got, want)
		}
	}
}
