package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/list/list-movement/review/testdata/movement_test.go"
	if err := check.TestInPackage("container/list", "TestGoLeanListMovementReview", fixture); err != nil {
		log.Fatal(err)
	}
}
