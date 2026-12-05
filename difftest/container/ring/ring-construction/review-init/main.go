package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/container/ring/ring-construction/review-init/testdata/init_test.go"
	if err := check.TestInPackage("container/ring", "TestGoLeanRingInitReview", fixture); err != nil {
		log.Fatal(err)
	}
}
