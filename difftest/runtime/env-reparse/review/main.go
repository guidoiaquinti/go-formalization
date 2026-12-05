package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/env-reparse/"
	if err := check.TestInPackage("runtime", "TestGoLeanEnvReview",
		dir+"testdata/export_test.go", dir+"review/testdata/env_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
