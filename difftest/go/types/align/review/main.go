package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/go/types/align/review/testdata/align_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesAlignReview", file); err != nil {
		log.Fatal(err)
	}
}
