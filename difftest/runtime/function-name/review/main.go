package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/function-name/"
	if err := check.TestInPackage("runtime", "TestGoLeanRuntimeNameForPrintReview",
		dir+"testdata/export_test.go", dir+"review/testdata/function_name_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
