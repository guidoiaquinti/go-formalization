package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/nanoseconds-format/"
	if err := check.TestInPackage("runtime", "TestGoLeanNanosecondsFormatReview",
		dir+"testdata/export_test.go", dir+"review/testdata/nanoseconds_format_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
