package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("io", "TestGoLeanReviewPipeState",
		"difftest/io/pipe/review/testdata/review_export_test.go",
		"difftest/io/pipe/review/testdata/review_test.go"); err != nil {
		log.Fatal(err)
	}
}
