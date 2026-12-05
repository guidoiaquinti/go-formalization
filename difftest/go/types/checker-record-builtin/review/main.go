package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/types", "TestGoLeanRecordBuiltinReview",
		"difftest/go/types/checker-record-builtin/review/testdata/record_builtin_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
