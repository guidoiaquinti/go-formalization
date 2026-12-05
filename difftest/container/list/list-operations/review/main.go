package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/list/list-operations/review/testdata/operations_test.go"
	if err := check.TestInPackage("container/list", "TestGoLeanListOperationsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
