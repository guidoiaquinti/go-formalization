package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/list/list-initialization/review/testdata/initialization_test.go"
	if err := check.TestInPackage("container/list", "TestGoLeanListInitializationReview", fixture); err != nil {
		log.Fatal(err)
	}
}
