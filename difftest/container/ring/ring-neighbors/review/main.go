package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/ring/ring-neighbors/review/testdata/neighbors_test.go"
	if err := check.TestInPackage("container/ring", "TestGoLeanRingNeighborsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
