package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/list/list-ends/review/testdata/ends_test.go"
	if err := check.TestInPackage("container/list", "TestGoLeanListEndsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
