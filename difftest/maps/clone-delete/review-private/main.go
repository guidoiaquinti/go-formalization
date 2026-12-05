package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/maps/clone-delete/review-private/testdata/clone_test.go"
	if err := check.TestInPackage("maps", "TestGoLeanReviewPrivateClone", fixture); err != nil {
		log.Fatal(err)
	}
}
