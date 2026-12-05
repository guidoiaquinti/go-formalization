package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/list/list-insertion/review/testdata/insertion_test.go"
	if err := check.TestInPackage("container/list", "TestGoLeanListInsertionReview", fixture); err != nil {
		log.Fatal(err)
	}
}
